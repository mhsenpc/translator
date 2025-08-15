package main

// SubtitleEntry represents a single subtitle entry with timing and text
type SubtitleEntry struct {
	Index     int
	StartTime string
	EndTime   string
	Text      string
}

// GeminiRequest represents the request structure for the Gemini API
type GeminiRequest struct {
	Contents []GeminiContent `json:"contents"`
}

// GeminiContent represents the content structure for Gemini API requests
type GeminiContent struct {
	Parts []GeminiPart `json:"parts"`
}

// GeminiPart represents a part of the content for Gemini API requests
type GeminiPart struct {
	Text string `json:"text"`
}

// GeminiResponse represents the response structure from the Gemini API
type GeminiResponse struct {
	Candidates []GeminiCandidate `json:"candidates"`
}

// GeminiCandidate represents a candidate response from the Gemini API
type GeminiCandidate struct {
	Content GeminiContent `json:"content"`
}
