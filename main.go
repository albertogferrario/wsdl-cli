package main

import (
	"fmt"
	"os"

	"github.com/albertogferrario/wsdl-cli/cmd"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists
	// Ignore error because .env file is optional
	_ = godotenv.Load()

	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
