package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type SubtitleEntry struct {
	Index     int
	StartTime string
	EndTime   string
	Text      string
}

type GeminiRequest struct {
	Contents []GeminiContent `json:"contents"`
}

type GeminiContent struct {
	Parts []GeminiPart `json:"parts"`
}

type GeminiPart struct {
	Text string `json:"text"`
}

type GeminiResponse struct {
	Candidates []GeminiCandidate `json:"candidates"`
}

type GeminiCandidate struct {
	Content GeminiContent `json:"content"`
}

func convertSubtitlesToJson(subtitles []SubtitleEntry) []byte {
	jsonArray := []map[string]string{}
	for _, subtitle := range subtitles {
		jsonArray = append(jsonArray, map[string]string{
			"index": strconv.Itoa(subtitle.Index),
			"text":  subtitle.Text,
		})
	}
	json, _ := json.Marshal(jsonArray)
	return json
}

func sendJsonToGemini(jsonData []byte) []byte {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		apiKey = "test-api-key" // fallback for testing
	}

	// Create the prompt for Gemini
	prompt := fmt.Sprintf(`Translate the following subtitle entries to Persian. Return the response in the same JSON format with translated text:

%s

Important: Keep the exact same structure and index values, only translate the text content.`, string(jsonData))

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
		return jsonData
	}

	// Make the HTTP request to Gemini API
	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:generateContent"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestJSON))
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return jsonData
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return jsonData
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("HTTP error: %s\n", resp.Status)
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Response body: %s\n", string(body))
		return jsonData
	}

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return jsonData
	}

	// Parse Gemini response
	var geminiResp GeminiResponse
	if err := json.Unmarshal(body, &geminiResp); err != nil {
		fmt.Printf("Error parsing Gemini response: %v\n", err)
		return jsonData
	}

	// Extract the translated text from Gemini response
	if len(geminiResp.Candidates) > 0 && len(geminiResp.Candidates[0].Content.Parts) > 0 {
		translatedText := geminiResp.Candidates[0].Content.Parts[0].Text

		// Try to extract JSON from the response text
		// Gemini might wrap the JSON in markdown or other formatting
		jsonStart := strings.Index(translatedText, "[")
		jsonEnd := strings.LastIndex(translatedText, "]")

		if jsonStart != -1 && jsonEnd != -1 && jsonEnd > jsonStart {
			extractedJSON := translatedText[jsonStart : jsonEnd+1]

			// Validate that the extracted JSON is valid
			var testData []map[string]string
			if json.Valid([]byte(extractedJSON)) && json.Unmarshal([]byte(extractedJSON), &testData) == nil {
				return []byte(extractedJSON)
			}
		}

		// If no valid JSON found, try to parse the response as-is
		fmt.Printf("Attempting to parse Gemini response as JSON: %s\n", translatedText)
		if json.Valid([]byte(translatedText)) {
			return []byte(translatedText)
		}

		// If still no valid JSON, return the original data
		fmt.Printf("No valid JSON found in Gemini response, using original data\n")
		return jsonData
	}

	return jsonData
}

func translateBatch(subtitles []SubtitleEntry, wg *sync.WaitGroup) []SubtitleEntry {
	if len(subtitles) == 0 {
		defer wg.Done() // Notify the WaitGroup once the function is done
		return []SubtitleEntry{}
	}

	jsonData := convertSubtitlesToJson(subtitles)
	translatedJson := sendJsonToGemini(jsonData)

	// Parse the translated JSON response
	var translatedData []map[string]string
	if err := json.Unmarshal(translatedJson, &translatedData); err != nil {
		fmt.Printf("Error parsing translated JSON: %v\n", err)
		defer wg.Done()
		return subtitles
	}

	// Update the subtitle texts with translations
	for _, translatedItem := range translatedData {
		if indexStr, exists := translatedItem["index"]; exists {
			if text, textExists := translatedItem["text"]; textExists {
				index, err := strconv.Atoi(indexStr)
				if err == nil {
					// Find and update the corresponding subtitle
					for i := range subtitles {
						if subtitles[i].Index == index {
							subtitles[i].Text = text
							break
						}
					}
				}
			}
		}
	}

	defer wg.Done() // Notify the WaitGroup once the function is done
	return subtitles
}

func parseSRT(filename string) ([]SubtitleEntry, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var subtitles []SubtitleEntry
	scanner := bufio.NewScanner(file)

	var currentEntry SubtitleEntry
	textCollector := []string{}
	lineCounter := 0

	// Define a regular expression to match timecode lines.
	timecodeRegex := regexp.MustCompile(`(\d{2}:\d{2}:\d{2},\d{3}) --> (\d{2}:\d{2}:\d{2},\d{3})`)

	for scanner.Scan() {
		line := scanner.Text()
		lineCounter++

		if line == "" {
			// Save the subtitle entry and reset the current entry
			if currentEntry.Index != 0 {
				currentEntry.Text = strings.Join(textCollector, "\n")
				subtitles = append(subtitles, currentEntry)
				currentEntry = SubtitleEntry{}
				textCollector = []string{}
			}
			continue
		}

		if currentEntry.Index == 0 {
			// Read index line
			fmt.Sscanf(line, "%d", &currentEntry.Index)
		} else if timecodeRegex.MatchString(line) {
			// Read timecode line
			matches := timecodeRegex.FindStringSubmatch(line)
			if len(matches) == 3 {
				currentEntry.StartTime = matches[1]
				currentEntry.EndTime = matches[2]
			}
		} else {
			// Collect subtitle text
			textCollector = append(textCollector, line)
		}
	}

	// Check for the last entry in case the file does not end with a newline
	if currentEntry.Index != 0 {
		currentEntry.Text = strings.Join(textCollector, "\n")
		subtitles = append(subtitles, currentEntry)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return subtitles, nil
}

func writeSRT(filename string, subtitles []SubtitleEntry) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for _, subtitle := range subtitles {
		// Write index
		_, err := writer.WriteString(fmt.Sprintf("%d\n", subtitle.Index))
		if err != nil {
			return err
		}

		// Write timecode
		_, err = writer.WriteString(fmt.Sprintf("%s --> %s\n", subtitle.StartTime, subtitle.EndTime))
		if err != nil {
			return err
		}

		// Write subtitle text
		_, err = writer.WriteString(fmt.Sprintf("%s\n", subtitle.Text))
		if err != nil {
			return err
		}

		// Write empty line between entries
		_, err = writer.WriteString("\n")
		if err != nil {
			return err
		}
	}

	return nil
}

func main() {
	// Set the API key from environment variable or use fallback
	if os.Getenv("GEMINI_API_KEY") == "" {
		os.Setenv("GEMINI_API_KEY", "test-api-key")
		fmt.Println("Using fallback API key: test-api-key")
	} else {
		fmt.Println("Using API key from environment variable")
	}

	filename := "EnBr.srt"
	subtitles, err := parseSRT(filename)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Found %d subtitle entries\n", len(subtitles))

	var wg sync.WaitGroup // Create a WaitGroup

	batchSize := 10
	for i := 0; i < len(subtitles); i += batchSize {
		end := i + batchSize
		if end > len(subtitles) {
			end = len(subtitles)
		}
		batch := subtitles[i:end]
		wg.Add(1)
		go translateBatch(batch, &wg)
	}

	wg.Wait() // Wait for all goroutines to finish

	fmt.Println("\nTranslated subtitles:")
	for _, subtitle := range subtitles {
		fmt.Printf("[%d] %s\n", subtitle.Index, subtitle.Text)
	}

	// write subtitles to a file in srt format
	outputFilename := "translated_subtitles.srt"
	err = writeSRT(outputFilename, subtitles)
	if err != nil {
		fmt.Printf("Error writing SRT file: %v\n", err)
	} else {
		fmt.Printf("Translated subtitles saved to: %s\n", outputFilename)
	}

	fmt.Println("Done")
}
