package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// ParseSRT reads and parses an SRT subtitle file
func ParseSRT(filename string) ([]SubtitleEntry, error) {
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

// WriteSRT writes subtitle entries to an SRT file
func WriteSRT(filename string, subtitles []SubtitleEntry) error {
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
