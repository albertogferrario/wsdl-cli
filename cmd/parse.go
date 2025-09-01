package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/albertogferrario/wsdl-cli/pkg/wsdl"
	"github.com/spf13/cobra"
)

var parseCmd = &cobra.Command{
	Use:   "parse [wsdl-url]",
	Short: "Parse a WSDL file and display service information",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var wsdlURL string
		if len(args) > 0 {
			wsdlURL = args[0]
		} else {
			wsdlURL = os.Getenv("WSDL_URL")
			if wsdlURL == "" {
				return fmt.Errorf("WSDL URL must be provided as argument or via WSDL_URL environment variable")
			}
		}

		// Trim any whitespace that might have been included
		wsdlURL = strings.TrimSpace(wsdlURL)

		// Basic URL validation
		if !strings.HasPrefix(wsdlURL, "http://") && !strings.HasPrefix(wsdlURL, "https://") {
			return fmt.Errorf("invalid URL: must start with http:// or https://\nProvided: %s", wsdlURL)
		}

		parser := wsdl.NewParser()
		service, err := parser.Parse(wsdlURL)
		if err != nil {
			return fmt.Errorf("failed to parse WSDL: %w", err)
		}

		fmt.Printf("Service: %s\n", service.Name)
		fmt.Printf("Target Namespace: %s\n", service.TargetNamespace)
		fmt.Printf("\nOperations:\n")

		for _, op := range service.Operations {
			fmt.Printf("  - %s\n", op.Name)
			fmt.Printf("    Input: %s\n", op.InputMessage)
			fmt.Printf("    Output: %s\n", op.OutputMessage)
			if op.SoapAction != "" {
				fmt.Printf("    SOAPAction: %s\n", op.SoapAction)
			}
		}

		return nil
	},
}
