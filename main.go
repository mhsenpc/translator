package main

import (
	"bufio"
	"encoding/json"
	"fmt"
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

func convertSubtitlesToJson(subtitles []SubtitleEntry) []byte {
	jsonArray := []map[string]string{}
	for _, subtitle := range subtitles {
		jsonArray = append(jsonArray, map[string]string{
			"i":    strconv.Itoa(subtitle.Index),
			"text": subtitle.Text,
		})
	}
	json, _ := json.Marshal(jsonArray)
	return json
}

func sendJsonToGemini(json []byte) []byte {
	// send json to gemini
	return json
}

func translateBatch(subtitles []SubtitleEntry, wg *sync.WaitGroup) []SubtitleEntry {
	if len(subtitles) == 0 {
		defer wg.Done() // Notify the WaitGroup once the function is done
		return []SubtitleEntry{}
	}

	json := convertSubtitlesToJson(subtitles)
	var translatedJson = sendJsonToGemini(json)
	// write json to a.txt
	os.WriteFile("a.txt", translatedJson, 0644)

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

func main() {
	filename := "subtitle.srt"
	subtitles, err := parseSRT(filename)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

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

	// loop through subtitles and print the text
	for _, subtitle := range subtitles {
		fmt.Println(subtitle.Text)
	}

	fmt.Println("Done")
}
