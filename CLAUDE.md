# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go test application (`claude-agent-test`) featuring a text analysis service that provides detailed statistics about text paragraphs. The service can analyze character counts, word counts, sentences, paragraphs, reading time estimates, and other metrics useful for text editors. The project uses Go 1.25 and serves as a testing ground for Claude Code capabilities.

## Common Commands

### Build and Run
- `go run main.go` - Run the text analysis demo
- `go run .` - Alternative way to run the demo
- `go build` - Build the executable
- `go build -o claude-agent-test` - Build with specific output name

### Testing
- `go test` - Run comprehensive test suite for text analysis service
- `go test -v` - Run tests with verbose output
- `go test ./...` - Run all tests in project and subdirectories

### Code Quality
- `go fmt` - Format Go source files
- `go vet` - Report likely mistakes in packages
- `go mod tidy` - Clean up go.mod and go.sum files

### Module Management
- `go mod init <module-name>` - Initialize new module
- `go mod download` - Download modules to local cache
- `go get <package>` - Add dependency to current module

## Architecture

The codebase structure:
- `main.go` - Entry point demonstrating the text analysis service
- `textanalysis.go` - Core text analysis service with `AnalyzeText()` function and `TextStats` struct
- `textanalysis_test.go` - Comprehensive test suite covering all functionality and edge cases
- `go.mod` - Go module definition specifying Go 1.25
- `.gitignore` - Standard Go gitignore excluding binaries and build artifacts

### Text Analysis Service

The `AnalyzeText(text string) TextStats` function provides:
- Character counts (with and without spaces)
- Word and sentence counting
- Paragraph and line counting
- Average words per sentence calculation
- Longest and shortest word identification
- Reading time estimation (based on 200 WPM)

Key helper functions:
- `countWords()` - Extracts and counts valid words (containing letters)
- `countSentences()` - Counts sentences by punctuation marks (only if words present)
- `countParagraphs()` - Counts paragraphs separated by double newlines
- `findLongestAndShortest()` - Identifies extremes in word lengths

This is a testing repository designed to experiment with Claude Code capabilities.