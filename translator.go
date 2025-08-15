package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// ConvertSubtitlesToNumberedFormat converts subtitle entries to a simple numbered format for API requests
func ConvertSubtitlesToNumberedFormat(subtitles []SubtitleEntry) string {
	var result strings.Builder
	for _, subtitle := range subtitles {
		result.WriteString(fmt.Sprintf("%d\n%s\n\n", subtitle.Index, subtitle.Text))
	}
	return result.String()
}

// SendNumberedFormatToGemini sends subtitle data in numbered format to Gemini API for translation
func SendNumberedFormatToGemini(numberedData string, config *Config) string {
	apiKey := config.APIKey

	// Create the prompt for Gemini
	prompt := fmt.Sprintf(`Translate the following subtitle entries to Persian. Return the response in the exact same numbered format:

%s

Important: Keep the exact same structure and index numbers, only translate the text content to Persian. Each subtitle should be on its own line after the index number.`, numberedData)

	// Prepare the request body
	requestBody := GeminiRequest{
		Contents: []GeminiContent{
			{
				Parts: []GeminiPart{
					{Text: prompt},
				},
			},
		},
	}

	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		fmt.Printf("Error marshaling request: %v\n", err)
		return numberedData
	}

	// Make the HTTP request to Gemini API
	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:generateContent"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestJSON))
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return numberedData
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return numberedData
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("HTTP error: %s\n", resp.Status)
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Response body: %s\n", string(body))
		return numberedData
	}

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return numberedData
	}

	// Parse Gemini response
	var geminiResp GeminiResponse
	if err := json.Unmarshal(body, &geminiResp); err != nil {
		fmt.Printf("Error parsing Gemini response: %v\n", err)
		return numberedData
	}

	// Extract the translated text from Gemini response
	if len(geminiResp.Candidates) > 0 && len(geminiResp.Candidates[0].Content.Parts) > 0 {
		translatedText := geminiResp.Candidates[0].Content.Parts[0].Text
		return translatedText
	}

	return numberedData
}

// TranslateBatch translates a batch of subtitles using Gemini API
func TranslateBatch(subtitles []SubtitleEntry, wg *sync.WaitGroup, config *Config) []SubtitleEntry {
	if len(subtitles) == 0 {
		defer wg.Done() // Notify the WaitGroup once the function is done
		return []SubtitleEntry{}
	}

	numberedData := ConvertSubtitlesToNumberedFormat(subtitles)
	translatedNumberedData := SendNumberedFormatToGemini(numberedData, config)

	// Parse the translated numbered data and update the subtitle texts
	lines := strings.Split(strings.TrimSpace(translatedNumberedData), "\n")

	// Create a map to store index -> translated text
	translationMap := make(map[int]string)

	for i := 0; i < len(lines)-1; i += 2 {
		if i+1 < len(lines) {
			indexStr := strings.TrimSpace(lines[i])
			text := strings.TrimSpace(lines[i+1])

			// Skip empty lines
			if indexStr == "" || text == "" {
				continue
			}

			index, err := strconv.Atoi(indexStr)
			if err == nil {
				translationMap[index] = text
			}
		}
	}

	// Update the subtitle texts with translations
	for i := range subtitles {
		if translatedText, exists := translationMap[subtitles[i].Index]; exists {
			subtitles[i].Text = translatedText
		}
	}

	defer wg.Done() // Notify the WaitGroup once the function is done
	return subtitles
}
