package utils

import (
	"fmt"
	"github.com/disintegration/imaging"
	xdraw "golang.org/x/image/draw"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

func BinarizeAndNegate(imagePath, outputDir string, threshold uint8) (string, error) {
	src, err := imaging.Open(imagePath)
	if err != nil {
		return "", fmt.Errorf("open image: %w", err)
	}

	gray := imaging.Grayscale(src)

	binarized := imaging.AdjustFunc(gray, func(c color.NRGBA) color.NRGBA {
		if c.R >= threshold {
			return color.NRGBA{R: 255, G: 255, B: 255, A: c.A}
		}
		return color.NRGBA{R: 0, G: 0, B: 0, A: c.A}
	})

	negated := imaging.Invert(binarized)

	filename := filepath.Base(imagePath)
	outputPath := filepath.Join(outputDir, filename)

	if err := imaging.Save(negated, outputPath); err != nil {
		return "", fmt.Errorf("save image: %w", err)
	}

	return outputPath, nil
}

func GridImages(dir string, x, y, cellW, cellH int) error {
	if x <= 0 || y <= 0 {
		return fmt.Errorf("x and y must be positive (got x=%d, y=%d)", x, y)
	}
	if (cellW > 0) != (cellH > 0) {
		return fmt.Errorf("cellW and cellH must both be 0 or both > 0 (got %d, %d)", cellW, cellH)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read dir: %w", err)
	}

	var pngs []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		// Skip outputs from a previous run so re-running is safe.
		if strings.HasPrefix(strings.ToLower(name), "grid_") {
			continue
		}
		if strings.EqualFold(filepath.Ext(name), ".png") {
			pngs = append(pngs, filepath.Join(dir, name))
		}
	}
	sort.Strings(pngs)

	if len(pngs) == 0 {
		return fmt.Errorf("no PNG files found in %s", dir)
	}

	// ---- Build batches ------------------------------------------------------
	perGrid := x * y
	type batch struct {
		idx   int
		files []string
	}
	var batches []batch
	for i, n := 0, 0; i < len(pngs); i += perGrid {
		end := i + perGrid
		if end > len(pngs) {
			end = len(pngs)
		}
		n++
		batches = append(batches, batch{idx: n, files: pngs[i:end]})
	}

	// ---- Shared encoder + global decode semaphore ---------------------------
	enc := &png.Encoder{
		CompressionLevel: png.BestSpeed,
		BufferPool:       &encBufPool{},
	}
	decodeSem := make(chan struct{}, runtime.NumCPU())

	// ---- Tier 1: batch worker pool ------------------------------------------
	workers := runtime.NumCPU()
	if workers > len(batches) {
		workers = len(batches)
	}

	jobs := make(chan batch)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	setErr := func(e error) {
		mu.Lock()
		if firstErr == nil {
			firstErr = e
		}
		mu.Unlock()
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if err := buildGrid(dir, b.idx, b.files, x, y, cellW, cellH, enc, decodeSem); err != nil {
					setErr(err)
				}
			}
		}()
	}
	for _, b := range batches {
		jobs <- b
	}
	close(jobs)
	wg.Wait()

	if firstErr != nil {
		return firstErr
	}

	// All grids written successfully — now safe to remove the originals.
	for _, p := range pngs {
		if err := os.Remove(p); err != nil {
			return fmt.Errorf("remove %s: %w", p, err)
		}
	}
	return nil
}

func buildGrid(
	dir string, idx int, files []string,
	x, y, cellW, cellH int,
	enc *png.Encoder, decodeSem chan struct{},
) error {
	imgs := make([]image.Image, len(files))

	var dwg sync.WaitGroup
	var dmu sync.Mutex
	var decErr error

	for j, p := range files {
		j, p := j, p
		dwg.Add(1)
		go func() {
			defer dwg.Done()
			decodeSem <- struct{}{}
			defer func() { <-decodeSem }()

			img, err := loadPNG(p)
			if err != nil {
				dmu.Lock()
				if decErr == nil {
					decErr = fmt.Errorf("load %s: %w", p, err)
				}
				dmu.Unlock()
				return
			}

			if cellW > 0 && cellH > 0 {
				img = fitWithin(img, cellW, cellH)
			}
			imgs[j] = img
		}()
	}
	dwg.Wait()
	if decErr != nil {
		return decErr
	}

	cw, ch := cellW, cellH
	if cw == 0 || ch == 0 {
		for _, img := range imgs {
			b := img.Bounds()
			if b.Dx() > cw {
				cw = b.Dx()
			}
			if b.Dy() > ch {
				ch = b.Dy()
			}
		}
	}

	grid := image.NewRGBA(image.Rect(0, 0, cw*x, ch*y))
	for j, img := range imgs {
		col := j % x
		row := j / x
		b := img.Bounds()
		ox := col*cw + (cw-b.Dx())/2
		oy := row*ch + (ch-b.Dy())/2
		dst := image.Rect(ox, oy, ox+b.Dx(), oy+b.Dy())
		draw.Draw(grid, dst, img, b.Min, draw.Src)
	}

	out := filepath.Join(dir, fmt.Sprintf("grid_%03d.png", idx))
	f, err := os.Create(out)
	if err != nil {
		return fmt.Errorf("create %s: %w", out, err)
	}
	defer f.Close()
	if err := enc.Encode(f, grid); err != nil {
		return fmt.Errorf("encode %s: %w", out, err)
	}
	return nil
}

func fitWithin(src image.Image, maxW, maxH int) image.Image {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= maxW && sh <= maxH {
		return src
	}
	scale := float64(maxW) / float64(sw)
	if s := float64(maxH) / float64(sh); s < scale {
		scale = s
	}
	newW := int(float64(sw) * scale)
	newH := int(float64(sh) * scale)
	if newW < 1 {
		newW = 1
	}
	if newH < 1 {
		newH = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, xdraw.Src, nil)
	return dst
}

func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

type encBufPool struct{ p sync.Pool }

func (b *encBufPool) Get() *png.EncoderBuffer {
	e, _ := b.p.Get().(*png.EncoderBuffer)
	return e
}
func (b *encBufPool) Put(e *png.EncoderBuffer) { b.p.Put(e) }
