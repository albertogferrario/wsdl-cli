# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

WSDL SOAP Service Tester - A CLI tool for testing WSDL SOAP services with interactive exploration, parsing, and testing capabilities.

## Build & Run Commands

```bash
# Build the application
go build -o wsdl-cli

# Run tests (no test files currently exist)
go test ./...

# Run the tool
./wsdl-cli [command]
```

## Architecture

### Command Structure
The application uses Cobra CLI framework with three main commands:
- **explore**: Interactive terminal UI for WSDL exploration (cmd/explore.go)
- **parse**: Display WSDL service information (cmd/parse.go)
- **test**: Test specific SOAP operations (cmd/test.go)

### Package Organization
- **pkg/wsdl**: WSDL parsing and type definitions
- **pkg/soap**: SOAP client implementation and request handling
- **pkg/builder**: Request template building from WSDL definitions
- **pkg/formatter**: XML formatting utilities

### Key Implementation Details

1. **Interactive Mode**: The explore command uses raw terminal mode (golang.org/x/term) for keyboard input handling
2. **Authentication**: Supports Basic Auth and WS-Security via environment variables or flags
3. **Environment Loading**: Uses godotenv for optional .env file support
4. **XML Processing**: Direct XML parsing without external SOAP libraries

### Known Issues

**Duplicate Command Registration**: The explore command is currently registered twice:
- In cmd/root.go:20
- In cmd/explore.go:485-487

This causes "explore" to appear twice in help output. Remove one of these registrations.

## Development Notes

- No automated testing framework is set up
- No linting or formatting configuration exists
- Simple go build process without Makefile
- Examples directory contains sample SOAP request XML files