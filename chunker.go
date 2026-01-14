package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func SplitAudio(input string, Fil string) ([]string, error) {
	_ , err := os.Stat(input)
	if err != nil {
		return nil,fmt.Errorf("inpit file not found: %v", err)
	}
	_ , err1 := exec.LookPath("ffmpeg")
	if err1 != nil {
		return nil, fmt.Errorf("ffmpeg not found")
	}
	_,err2 := exec.LookPath("ffprobe")
	if err2 != nil {
		return nil, fmt.Errorf("ffprobe not found")
	}
	err3 := os.MkdirAll(Fil, 0755)
	if err3 != nil {
		return nil, fmt.Errorf("failed to create directory: %v", err3)
	}

	cmd := exec.Command(
		"ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "csv=p=0",
		input,
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get audio duration: %v", err)
	}

	durationStr := strings.TrimSpace(string(output))
	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid duration value: %v", err)
	}

	const chunkLength = 5.0
	const step = 2.5

		var chunks []string
	index := 0

	for start := 0.0; start < duration; start += step {
		filename := fmt.Sprintf("chunk_%03d.wav", index)
		outputPath := filepath.Join(Fil, filename)

		ffmpegCmd := exec.Command(
			"ffmpeg",
			"-y",
			"-ss", fmt.Sprintf("%.2f", start),
			"-i", input,
			"-t", fmt.Sprintf("%.2f", chunkLength),
			outputPath,
		)

		if err := ffmpegCmd.Run(); err != nil {
			return nil, fmt.Errorf("ffmpeg failed at %.2f seconds: %v", start, err)
		}

		chunks = append(chunks, outputPath)
		index++
	}

	return chunks, nil
} 