package main

import (
	"fmt"
	"os"
)

const (
	// DefaultBatchSize is the default number of subtitles to process in each batch
	DefaultBatchSize = 100

	// DefaultInputFile is the default input SRT file name
	DefaultInputFile = "EnBr.srt"

	// DefaultOutputFile is the default output SRT file name
	DefaultOutputFile = "translated_subtitles.srt"

	// DefaultAPIKey is the fallback API key for testing
	DefaultAPIKey = "test-api-key"

	// GeminiAPIURL is the Gemini API endpoint
	GeminiAPIURL = "https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:generateContent"
)

// Config holds the application configuration
type Config struct {
	BatchSize  int
	InputFile  string
	OutputFile string
	APIKey     string
	TargetLang string
}

// LoadConfig loads configuration from environment variables and defaults
func LoadConfig() *Config {
	config := &Config{
		BatchSize:  DefaultBatchSize,
		InputFile:  DefaultInputFile,
		OutputFile: DefaultOutputFile,
		APIKey:     DefaultAPIKey,
		TargetLang: "Persian", // Default target language
	}

	// Override with environment variables if they exist
	if batchSize := os.Getenv("BATCH_SIZE"); batchSize != "" {
		if parsed, err := parseBatchSize(batchSize); err == nil {
			config.BatchSize = parsed
		}
	}

	if inputFile := os.Getenv("INPUT_FILE"); inputFile != "" {
		config.InputFile = inputFile
	}

	if outputFile := os.Getenv("OUTPUT_FILE"); outputFile != "" {
		config.OutputFile = outputFile
	}

	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		config.APIKey = apiKey
	}

	if targetLang := os.Getenv("TARGET_LANGUAGE"); targetLang != "" {
		config.TargetLang = targetLang
	}

	return config
}

// parseBatchSize parses the batch size from string to int
func parseBatchSize(s string) (int, error) {
	// This is a simple implementation - you could add more validation here
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}
