package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/albertogferrario/wsdl-cli/pkg/soap"
	"github.com/albertogferrario/wsdl-cli/pkg/wsdl"
	"github.com/spf13/cobra"
)

var (
	operation string
	endpoint  string
	headers   map[string]string
	bodyFile  string
	output    string
	authType  string
	username  string
	password  string
)

var testCmd = &cobra.Command{
	Use:   "test [wsdl-url]",
	Short: "Test a SOAP service operation",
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

		var op *wsdl.Operation
		for _, o := range service.Operations {
			if o.Name == operation {
				op = &o
				break
			}
		}

		if op == nil {
			return fmt.Errorf("operation %s not found", operation)
		}

		var body []byte
		if bodyFile != "" {
			body, err = os.ReadFile(bodyFile)
			if err != nil {
				return fmt.Errorf("failed to read body file: %w", err)
			}
		} else {
			body, err = io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("failed to read body from stdin: %w", err)
			}
		}

		client := soap.NewClient()

		targetEndpoint := endpoint
		if targetEndpoint == "" {
			targetEndpoint = service.Endpoint
		}

		// Check environment variables if credentials not provided via flags
		if username == "" {
			username = os.Getenv("WSDL_USERNAME")
		}
		if password == "" {
			password = os.Getenv("WSDL_PASSWORD")
		}
		if authType == "" {
			authType = os.Getenv("WSDL_AUTH_TYPE")
		}

		var auth *soap.AuthConfig
		if authType != "" && username != "" {
			auth = &soap.AuthConfig{
				Type:     authType,
				Username: username,
				Password: password,
			}
		}

		response, err := client.CallWithAuth(targetEndpoint, op.SoapAction, body, headers, auth)
		if err != nil {
			return fmt.Errorf("SOAP call failed: %w", err)
		}

		switch output {
		case "json":
			result := map[string]interface{}{
				"status":  response.StatusCode,
				"headers": response.Headers,
				"body":    string(response.Body),
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(result)
		default:
			fmt.Printf("Status: %d\n", response.StatusCode)
			fmt.Printf("Response:\n%s\n", response.Body)
		}

		return nil
	},
}

func init() {
	testCmd.Flags().StringVarP(&operation, "operation", "o", "", "SOAP operation to call (required)")
	testCmd.Flags().StringVarP(&endpoint, "endpoint", "e", "", "Override service endpoint URL")
	testCmd.Flags().StringToStringVarP(&headers, "header", "H", nil, "Additional HTTP headers")
	testCmd.Flags().StringVarP(&bodyFile, "body-file", "f", "", "File containing request body (default: stdin)")
	testCmd.Flags().StringVar(&output, "output", "text", "Output format (text|json)")
	testCmd.Flags().StringVar(&authType, "auth-type", "", "Authentication type (basic|wssecurity)")
	testCmd.Flags().StringVarP(&username, "username", "u", "", "Username for authentication")
	testCmd.Flags().StringVarP(&password, "password", "p", "", "Password for authentication")

	testCmd.MarkFlagRequired("operation")
}
