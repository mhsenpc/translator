package main

import (
	"fmt"
	"strings"
)

// ValidateSubtitleEntry validates a subtitle entry for correctness
func ValidateSubtitleEntry(entry SubtitleEntry) error {
	if entry.Index <= 0 {
		return fmt.Errorf("invalid subtitle index: %d", entry.Index)
	}

	if entry.StartTime == "" {
		return fmt.Errorf("missing start time for subtitle %d", entry.Index)
	}

	if entry.EndTime == "" {
		return fmt.Errorf("missing end time for subtitle %d", entry.Index)
	}

	if entry.Text == "" {
		return fmt.Errorf("missing text for subtitle %d", entry.Index)
	}

	return nil
}

// FormatDuration formats a time string for better readability
func FormatDuration(timeStr string) string {
	// This is a simple formatter - you could add more sophisticated formatting
	return strings.TrimSpace(timeStr)
}

// SanitizeText cleans up subtitle text by removing extra whitespace
func SanitizeText(text string) string {
	// Remove extra whitespace and normalize line endings
	lines := strings.Split(text, "\n")
	var cleanedLines []string

	for _, line := range lines {
		cleaned := strings.TrimSpace(line)
		if cleaned != "" {
			cleanedLines = append(cleanedLines, cleaned)
		}
	}

	return strings.Join(cleanedLines, "\n")
}

// CountWords counts the number of words in subtitle text
func CountWords(text string) int {
	words := strings.Fields(text)
	return len(words)
}

// GetSubtitleStats returns statistics about a subtitle entry
func GetSubtitleStats(entry SubtitleEntry) map[string]interface{} {
	return map[string]interface{}{
		"index":      entry.Index,
		"start_time": entry.StartTime,
		"end_time":   entry.EndTime,
		"text":       entry.Text,
		"word_count": CountWords(entry.Text),
		"char_count": len(entry.Text),
		"line_count": strings.Count(entry.Text, "\n") + 1,
	}
}
