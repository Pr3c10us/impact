package utils

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func ReplaceFrames(framePaths []string, videoPath, outputDir string) (string, error) {
	if len(framePaths) == 0 {
		return "", fmt.Errorf("no frame paths provided")
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}

	// Build a unique filename: <originalBase>-<timestamp>-<rand><ext>
	ext := filepath.Ext(videoPath)
	base := strings.TrimSuffix(filepath.Base(videoPath), ext)
	var randBuf [4]byte
	if _, err := rand.Read(randBuf[:]); err != nil {
		return "", fmt.Errorf("generate unique suffix: %w", err)
	}
	unique := fmt.Sprintf("%s-%d-%s%s",
		base, time.Now().UnixNano(), hex.EncodeToString(randBuf[:]), ext)
	outPath := filepath.Join(outputDir, unique)

	// Inputs: the video first, then each replacement image.
	args := []string{"-y", "-i", videoPath}
	for _, fp := range framePaths {
		args = append(args, "-i", fp)
	}

	// Build a chain of overlay filters, one per frame.
	var filters []string
	prev := "[0:v]"
	for i, fp := range framePaths {
		name := strings.TrimSuffix(filepath.Base(fp), filepath.Ext(fp))
		frameNum, err := strconv.Atoi(name)
		if err != nil {
			return "", fmt.Errorf("frame %q: filename must be a frame number like '39.png'", fp)
		}
		out := fmt.Sprintf("[v%d]", i+1)
		filters = append(filters,
			fmt.Sprintf("%s[%d:v]overlay=x=0:y=0:enable='eq(n,%d)'%s",
				prev, i+1, frameNum, out))
		prev = out
	}

	args = append(args,
		"-filter_complex", strings.Join(filters, ";"),
		"-map", prev,
		"-map", "0:a?",
		"-c:a", "copy",
		outPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		// Best-effort cleanup of a partial output file.
		os.Remove(outPath)
		return "", fmt.Errorf("ffmpeg failed: %w\n%s", err, out)
	}

	return outPath, nil
}

func ExtractFrames(videoPath, outputDir string, framesPerSecond int) error {
	if framesPerSecond <= 0 {
		framesPerSecond = 10
	}
	if _, err := os.Stat(videoPath); err != nil {
		return fmt.Errorf("video not found: %w", err)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	filter := fmt.Sprintf(
		`drawtext=text='%%{n}':x=20:y=20:fontcolor=white:fontsize=250:`+
			`box=1:boxcolor=black@0.6:boxborderw=10,fps=%d`,
		framesPerSecond,
	)

	pattern := filepath.Join(outputDir, "%06d.png")

	cmd := exec.Command("ffmpeg",
		"-y",
		"-i", videoPath,
		"-vf", filter,
		pattern,
	)

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg failed: %w\n%s", err, out)
	}
	return nil
}

func ExtractExactFrames(videoPath string, frames []int, outputDir string) error {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	for _, f := range frames {
		out := filepath.Join(outputDir, fmt.Sprintf("%d.png", f))
		cmd := exec.Command("ffmpeg",
			"-i", videoPath,
			"-vf", fmt.Sprintf("select=eq(n\\,%d)", f),
			"-vframes", "1",
			"-y",
			out,
		)
		if b, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("extract frame %d: %w\n%s", f, err, b)
		}

		info, err := os.Stat(out)
		if err != nil || info.Size() == 0 {
			_ = os.Remove(out)
			continue
		}
	}
	return nil
}
