# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a simple Go test application (`claude-agent-test`) consisting of a single main.go file that prints "Hello World". The project uses Go 1.25 and has a minimal structure for testing Claude Code capabilities.

## Common Commands

### Build and Run
- `go run main.go` - Compile and run the application directly
- `go build` - Build the executable
- `go build -o claude-agent-test` - Build with specific output name

### Testing
- `go test` - Run tests (no tests currently exist)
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

The codebase has a minimal structure:
- `main.go` - Entry point with a simple Hello World program
- `go.mod` - Go module definition specifying Go 1.25
- `.gitignore` - Standard Go gitignore excluding binaries and build artifacts
- Single package (`main`) with one function

This is a testing repository designed to experiment with Claude Code capabilities rather than a production application.