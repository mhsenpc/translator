# Subtitle Translator with Gemini AI

This Go application translates subtitle files (.srt) using Google's Gemini AI API.

## Features

- Parses SRT subtitle files
- Sends subtitle text to Gemini AI for translation
- Processes subtitles in batches for efficiency
- Supports concurrent translation processing
- Maintains subtitle timing and index information

## Setup

1. **Get a Gemini API Key**: 
   - Visit [Google AI Studio](https://makersuite.google.com/app/apikey)
   - Create a new API key

2. **Set Environment Variable**:
   ```bash
   export GEMINI_API_KEY="your-actual-api-key-here"
   ```
   
   Or create a `.env` file in the project root:
   ```
   GEMINI_API_KEY=your-actual-api-key-here
   ```

3. **Install Go** (if not already installed):
   ```bash
   # macOS
   brew install go
   
   # Linux
   sudo apt-get install golang-go
   ```

## Usage

1. **Place your subtitle file**:
   - Put your `.srt` file in the project directory
   - Default filename: `subtitle.srt`

2. **Run the application**:
   ```bash
   go run main.go
   ```

3. **View results**:
   - The application will display the original and translated subtitles
   - Each subtitle entry shows: `[index] translated_text`

## Configuration

- **Batch Size**: Currently set to 10 subtitles per batch
- **API Endpoint**: Uses Gemini Pro model (`gemini-pro`)
- **Language**: Translates to Persian (modify the prompt in `SendNumberedFormatToGemini` function to change target language)

## File Structure

- `main.go` - Main application code
- `subtitle.srt` - Input subtitle file (you need to provide this)
- `.env.example` - Example environment configuration

## Error Handling

The application includes comprehensive error handling:
- HTTP request failures
- JSON parsing errors
- API response validation
- Fallback to original text if translation fails

## Notes

- The application uses goroutines for concurrent processing
- API rate limits may apply depending on your Gemini API plan
- Large subtitle files are processed in batches to manage memory and API usage


