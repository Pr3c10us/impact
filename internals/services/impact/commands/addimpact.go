package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Pr3c10us/impact/internals/domains/ai"
	"github.com/Pr3c10us/impact/packages/prompts"
	"github.com/Pr3c10us/impact/packages/utils"
	"mime"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type AddImpact struct {
	aiImplementation ai.Interface
}

type Parameter struct {
	File string
}

func (service *AddImpact) Handle(p Parameter) (string, error) {
	defer os.Remove(p.File)

	framesDir, err := utils.GetDirectory("uploads")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(framesDir)

	err = utils.ExtractFrames(p.File, framesDir, 10)
	if err != nil {
		return "", err
	}

	err = utils.GridImages(framesDir, 5, 4, 480, 360)
	if err != nil {
		return "", err
	}

	grids, err := utils.GetFilesInDir(framesDir)
	if err != nil {
		return "", err
	}

	var filesToUpload []ai.File

	for _, grid := range grids {
		filename := filepath.Base(grid)
		ext := filepath.Ext(filename)

		filesToUpload = append(filesToUpload, ai.File{
			Path: grid, MIMEType: mime.TypeByExtension(ext),
		})
	}

	var uploadedFiles []ai.UploadedFile
	uploadedFiles, err = service.aiImplementation.UploadFiles(filesToUpload)
	if err != nil {
		return "", err
	}
	if len(uploadedFiles) < 1 {
		return "", errors.New("failed to process file: upload to gemini storage")
	}

	frames, err := utils.WithRetry(func() ([]int, error) {
		prompt := prompts.FramePrompt()
		var response *ai.Response
		response, err = service.aiImplementation.GenerateText(prompt, false, uploadedFiles)
		if err != nil {
			return nil, err
		}
		if response.Response == "" {
			return nil, fmt.Errorf("bad response")
		}
		fmt.Println(response.Dollars)
		var frames []int
		if err = json.Unmarshal([]byte(response.Response), &frames); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}

		return frames, nil
	}, 5, time.Duration(1000)*time.Millisecond)
	if err != nil {
		return "", err
	}

	frames = expandWithNeighbors(frames, 1, 2)

	impactFramesDir, err := utils.GetDirectory("uploads")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(impactFramesDir)

	err = utils.ExtractExactFrames(p.File, frames, impactFramesDir)
	if err != nil {
		return "", err
	}

	impactFrames, err := utils.GetFilesInDir(impactFramesDir)
	if err != nil {
		return "", err
	}

	bnImpactFramesDir, err := utils.GetDirectory("uploads")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(bnImpactFramesDir)

	var bnImpactFrames []string
	for _, impactFrame := range impactFrames {
		var bnFrame string
		bnFrame, err = utils.BinarizeAndNegate(impactFrame, bnImpactFramesDir, 128)
		if err != nil {
			continue
		}
		bnImpactFrames = append(bnImpactFrames, bnFrame)
	}

	editedDir, err := utils.GetDirectory("edited")
	if err != nil {
		return "", err
	}
	editedPath, err := utils.ReplaceFrames(bnImpactFrames, p.File, editedDir)

	return editedPath, err
}

func NewAddImpact(aiImplementation ai.Interface) *AddImpact {
	return &AddImpact{
		aiImplementation,
	}
}

func expandWithNeighbors(nums []int, prev, next int) []int {
	seen := make(map[int]struct{})

	for _, n := range nums {
		for i := n - prev; i <= n+next; i++ {
			seen[i] = struct{}{}
		}
	}

	result := make([]int, 0, len(seen))
	for k := range seen {
		result = append(result, k)
	}

	sort.Ints(result)
	return result
}
