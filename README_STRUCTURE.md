# Subtitle Translator - Refactored Structure

This document describes the new, more structured organization of the subtitle translator application.

## File Structure

The application has been refactored into multiple Go files for better organization and maintainability:

### Core Files

- **`main.go`** - Main application entry point and orchestration logic
- **`models.go`** - Data structures and types used throughout the application
- **`config.go`** - Configuration management and environment variable handling
- **`parser.go`** - SRT file parsing and writing functionality
- **`translator.go`** - Translation logic and Gemini API integration
- **`utils.go`** - Utility functions and helper methods

## Architecture Overview

```
main.go (Entry Point)
    ↓
config.go (Configuration)
    ↓
parser.go (File I/O) ←→ models.go (Data Structures)
    ↓
translator.go (API Integration)
    ↓
utils.go (Helper Functions)
```

## File Descriptions

### `main.go`
- **Purpose**: Application entry point and main orchestration logic
- **Responsibilities**: 
  - Load configuration
  - Coordinate between different components
  - Handle the main workflow
- **Dependencies**: All other modules

### `models.go`
- **Purpose**: Define all data structures and types
- **Contains**:
  - `SubtitleEntry` - Represents a single subtitle entry
  - `GeminiRequest` - API request structure
  - `GeminiResponse` - API response structure
  - Related supporting types

### `config.go`
- **Purpose**: Centralized configuration management
- **Features**:
  - Environment variable support
  - Default values
  - Configurable parameters (batch size, file names, API key, target language)
- **Environment Variables**:
  - `GEMINI_API_KEY` - API key for Gemini service
  - `BATCH_SIZE` - Number of subtitles to process in each batch
  - `INPUT_FILE` - Input SRT file name
  - `OUTPUT_FILE` - Output SRT file name
  - `TARGET_LANGUAGE` - Target language for translation

### `parser.go`
- **Purpose**: Handle SRT file operations
- **Functions**:
  - `ParseSRT()` - Read and parse SRT files
  - `WriteSRT()` - Write subtitle entries to SRT format
- **Features**: Robust parsing with error handling

### `translator.go`
- **Purpose**: Handle translation logic and API communication
- **Functions**:
  - `ConvertSubtitlesToNumberedFormat()` - Convert subtitles to numbered format
  - `SendNumberedFormatToGemini()` - Send data to Gemini API
  - `TranslateBatch()` - Process batches of subtitles
- **Features**: Batch processing, error handling, numbered format parsing

### `utils.go`
- **Purpose**: Provide utility functions and helper methods
- **Functions**:
  - `ValidateSubtitleEntry()` - Validate subtitle data
  - `SanitizeText()` - Clean up text content
  - `CountWords()` - Count words in text
  - `GetSubtitleStats()` - Get statistics about subtitle entries

## Benefits of the New Structure

1. **Separation of Concerns**: Each file has a specific responsibility
2. **Maintainability**: Easier to locate and modify specific functionality
3. **Testability**: Individual components can be tested in isolation
4. **Reusability**: Functions can be reused across different parts of the application
5. **Configuration**: Centralized configuration management
6. **Error Handling**: Consistent error handling patterns
7. **Documentation**: Better code organization makes it easier to understand

## Usage

The application can be run with the same command as before:

```bash
go run .
```

Or build and run:

```bash
go build -o subtitle_translator
./subtitle_translator
```

## Configuration

Set environment variables to customize behavior:

```bash
export GEMINI_API_KEY="your-api-key"
export BATCH_SIZE="20"
export INPUT_FILE="my_subtitles.srt"
export OUTPUT_FILE="translated.srt"
export TARGET_LANGUAGE="Spanish"
```

## Future Enhancements

This structure makes it easy to add new features:

- **New file formats**: Add new parsers in `parser.go`
- **Different translation services**: Extend `translator.go`
- **Additional utilities**: Add new functions to `utils.go`
- **Configuration options**: Extend `config.go`
- **New data types**: Add to `models.go`
