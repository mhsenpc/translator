package main

import (
	"fmt"
	"sync"
)

func main() {
	// Load configuration
	config := LoadConfig()

	fmt.Printf("Configuration loaded:\n")
	fmt.Printf("  Input file: %s\n", config.InputFile)
	fmt.Printf("  Output file: %s\n", config.OutputFile)
	fmt.Printf("  Batch size: %d\n", config.BatchSize)
	fmt.Printf("  Target language: %s\n", config.TargetLang)
	fmt.Printf("  Using API key: %s\n", config.APIKey)
	fmt.Println()

	subtitles, err := ParseSRT(config.InputFile)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Found %d subtitle entries\n", len(subtitles))

	var wg sync.WaitGroup // Create a WaitGroup

	for i := 0; i < len(subtitles); i += config.BatchSize {
		end := i + config.BatchSize
		if end > len(subtitles) {
			end = len(subtitles)
		}
		batch := subtitles[i:end]
		wg.Add(1)
		go TranslateBatch(batch, &wg, config)
	}

	wg.Wait() // Wait for all goroutines to finish

	fmt.Println("\nTranslated subtitles:")
	// for _, subtitle := range subtitles {
	// 	fmt.Printf("[%d] %s\n", subtitle.Index, subtitle.Text)
	// }

	// write subtitles to a file in srt format
	err = WriteSRT(config.OutputFile, subtitles)
	if err != nil {
		fmt.Printf("Error writing SRT file: %v\n", err)
	} else {
		fmt.Printf("Translated subtitles saved to: %s\n", config.OutputFile)
	}

	fmt.Println("Done")
}
