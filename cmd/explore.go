package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/albertogferrario/wsdl-cli/pkg/builder"
	"github.com/albertogferrario/wsdl-cli/pkg/formatter"
	"github.com/albertogferrario/wsdl-cli/pkg/report"
	"github.com/albertogferrario/wsdl-cli/pkg/soap"
	"github.com/albertogferrario/wsdl-cli/pkg/wsdl"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"
)

var exploreCmd = &cobra.Command{
	Use:   "explore [wsdl-url]",
	Short: "Interactive WSDL service exploration",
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

		explorer := &Explorer{
			scanner: bufio.NewScanner(os.Stdin),
		}
		return explorer.Run(wsdlURL)
	},
}

type Explorer struct {
	scanner *bufio.Scanner
	service *wsdl.Service
	client  *soap.Client
	auth    *soap.AuthConfig
	wsdlURL string
}

func (e *Explorer) Run(wsdlURL string) error {
	fmt.Println("🔍 WSDL Service Explorer")
	fmt.Println("========================")
	fmt.Printf("Loading WSDL from: %s\n", wsdlURL)

	parser := wsdl.NewParser()
	service, err := parser.Parse(wsdlURL)
	if err != nil {
		// Provide more helpful error messages
		if strings.Contains(err.Error(), "no such host") {
			return fmt.Errorf("failed to parse WSDL: unable to reach host. Please check the URL: %s\nError: %w", wsdlURL, err)
		} else if strings.Contains(err.Error(), "connection refused") {
			return fmt.Errorf("failed to parse WSDL: connection refused. Is the service running?\nURL: %s\nError: %w", wsdlURL, err)
		}
		return fmt.Errorf("failed to parse WSDL from %s: %w", wsdlURL, err)
	}

	e.service = service
	e.client = soap.NewClient()
	e.wsdlURL = wsdlURL

	fmt.Printf("\n✅ Service loaded: %s\n", service.Name)
	fmt.Printf("Namespace: %s\n", service.TargetNamespace)
	fmt.Printf("Endpoint: %s\n", service.Endpoint)

	e.setupAuth()

	for {
		if !e.showMainMenu() {
			break
		}
	}

	fmt.Println("\nGoodbye! 👋")
	return nil
}

func (e *Explorer) setupAuth() {
	username := os.Getenv("WSDL_USERNAME")
	password := os.Getenv("WSDL_PASSWORD")
	authType := os.Getenv("WSDL_AUTH_TYPE")

	if authType != "" && username != "" {
		e.auth = &soap.AuthConfig{
			Type:     authType,
			Username: username,
			Password: password,
		}
		fmt.Printf("\n🔒 Authentication configured: %s\n", authType)
	} else {
		fmt.Println("\n🔓 No authentication configured (proceeding without auth)")
	}
}

func (e *Explorer) showMainMenu() bool {
	fmt.Println("\n📋 Main Menu:")
	fmt.Println("1. List operations")
	fmt.Println("2. Explore operation")
	fmt.Println("3. Test operation")
	fmt.Println("4. Build request interactively")
	fmt.Println("5. Configure authentication")
	fmt.Println("6. Change endpoint")
	fmt.Println("7. Generate report")
	fmt.Println("8. Exit")
	fmt.Print("\nSelect option: ")

	choice, err := e.readSingleChar()
	if err != nil {
		return false
	}

	switch choice {
	case "1":
		e.listOperations()
	case "2":
		e.exploreOperation()
	case "3":
		e.testOperation()
	case "4":
		e.buildRequestInteractively()
	case "5":
		e.configureAuth()
	case "6":
		e.changeEndpoint()
	case "7":
		e.generateReport()
	case "8":
		return false
	default:
		fmt.Println("❌ Invalid option")
	}

	return true
}

func (e *Explorer) listOperations() {
	fmt.Printf("\n📑 Available operations (%d):\n", len(e.service.Operations))
	for i, op := range e.service.Operations {
		fmt.Printf("%d. %s\n", i+1, op.Name)
		if op.SoapAction != "" {
			fmt.Printf("   SOAPAction: %s\n", op.SoapAction)
		}
	}
}

func (e *Explorer) selectOperation() *wsdl.Operation {
	e.listOperations()

	// Use single char for up to 9 operations
	if len(e.service.Operations) <= 9 {
		fmt.Print("\nSelect operation (1-9, 0 to cancel): ")
		choice, err := e.readSingleChar()
		if err != nil {
			return nil
		}

		if choice == "0" {
			return nil
		}

		num, err := strconv.Atoi(choice)
		if err != nil || num < 1 || num > len(e.service.Operations) {
			fmt.Println("❌ Invalid selection")
			return nil
		}

		return &e.service.Operations[num-1]
	} else {
		// Use regular input for more than 9 operations
		fmt.Print("\nSelect operation number (0 to cancel): ")
		if !e.scanner.Scan() {
			return nil
		}

		input := strings.TrimSpace(e.scanner.Text())
		if input == "0" {
			return nil
		}

		num, err := strconv.Atoi(input)
		if err != nil || num < 1 || num > len(e.service.Operations) {
			fmt.Println("❌ Invalid selection")
			return nil
		}

		return &e.service.Operations[num-1]
	}
}

func (e *Explorer) exploreOperation() {
	op := e.selectOperation()
	if op == nil {
		return
	}

	fmt.Printf("\n🔎 Operation: %s\n", op.Name)
	fmt.Printf("Input Message: %s\n", op.InputMessage)
	fmt.Printf("Output Message: %s\n", op.OutputMessage)
	if op.SoapAction != "" {
		fmt.Printf("SOAPAction: %s\n", op.SoapAction)
	}

	// Show parameters if available
	if len(op.InputParameters) > 0 {
		fmt.Println("\n📋 Input Parameters:")
		for _, param := range op.InputParameters {
			fmt.Printf("  - %s (type: %s)\n", param.Name, param.Type)
		}
	} else if len(op.InputParts) > 0 {
		fmt.Println("\n📋 Input Message Parts:")
		for _, part := range op.InputParts {
			fmt.Printf("  - %s", part.Name)
			if part.Element != "" {
				fmt.Printf(" (element: %s)", part.Element)
			} else if part.Type != "" {
				fmt.Printf(" (type: %s)", part.Type)
			}
			fmt.Println()
		}
	}

	// Generate request template
	rb := builder.NewRequestBuilder()
	template := rb.BuildTemplate(op)

	fmt.Println("\n📝 Request template:")
	fmt.Println(template)
}

func (e *Explorer) testOperation() {
	op := e.selectOperation()
	if op == nil {
		return
	}

	fmt.Printf("\n🧪 Testing operation: %s\n", op.Name)
	fmt.Println("Enter request body (press Ctrl+D when done):")

	var bodyBuilder strings.Builder
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		bodyBuilder.WriteString(scanner.Text())
		bodyBuilder.WriteString("\n")
	}

	body := []byte(bodyBuilder.String())
	if len(body) == 0 {
		fmt.Println("❌ Empty request body")
		return
	}

	fmt.Println("\n📤 Sending request...")
	response, err := e.client.CallWithAuth(e.service.Endpoint, op.SoapAction, body, nil, e.auth)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Printf("\n📥 Response (Status: %d):\n", response.StatusCode)

	// Pretty print the response
	xmlFormatter := formatter.NewXMLFormatter()
	formatted, _ := xmlFormatter.Format(response.Body)
	fmt.Println(formatted)

	// Also extract just the body content
	bodyContent, _ := xmlFormatter.ExtractBody(response.Body)
	if bodyContent != string(response.Body) {
		fmt.Println("\n📦 Response Body Content:")
		formattedBody, _ := xmlFormatter.Format([]byte(bodyContent))
		fmt.Println(formattedBody)
	}
}

func (e *Explorer) configureAuth() {
	fmt.Println("\n🔐 Authentication Configuration (Optional)")
	fmt.Println("Current: ", func() string {
		if e.auth == nil {
			return "None"
		}
		return e.auth.Type
	}())
	fmt.Println("\n1. None (no authentication)")
	fmt.Println("2. Basic Authentication")
	fmt.Println("3. WS-Security")
	fmt.Println("0. Keep current")
	fmt.Print("Select authentication type: ")

	choice, err := e.readSingleChar()
	if err != nil {
		return
	}

	switch choice {
	case "0":
		fmt.Println("✅ Keeping current authentication settings")
		return
	case "1":
		e.auth = nil
		fmt.Println("✅ Authentication disabled")
	case "2", "3":
		authType := "basic"
		if choice == "3" {
			authType = "wssecurity"
		}

		fmt.Print("Username: ")
		if !e.scanner.Scan() {
			return
		}
		username := strings.TrimSpace(e.scanner.Text())

		fmt.Print("Password: ")
		if !e.scanner.Scan() {
			return
		}
		password := strings.TrimSpace(e.scanner.Text())

		e.auth = &soap.AuthConfig{
			Type:     authType,
			Username: username,
			Password: password,
		}
		fmt.Printf("✅ %s authentication configured\n", authType)
	default:
		fmt.Println("❌ Invalid option")
	}
}

func (e *Explorer) changeEndpoint() {
	fmt.Printf("\n🌐 Current endpoint: %s\n", e.service.Endpoint)
	fmt.Print("Enter new endpoint URL (or press Enter to keep current): ")

	if !e.scanner.Scan() {
		return
	}

	newEndpoint := strings.TrimSpace(e.scanner.Text())
	if newEndpoint != "" {
		e.service.Endpoint = newEndpoint
		fmt.Printf("✅ Endpoint changed to: %s\n", newEndpoint)
	}
}

func (e *Explorer) buildRequestInteractively() {
	op := e.selectOperation()
	if op == nil {
		return
	}

	fmt.Printf("\n🛠️  Building request for: %s\n", op.Name)

	values := make(map[string]string)
	rb := builder.NewRequestBuilder()

	// Use schema parameters if available, otherwise fall back to parts
	if len(op.InputParameters) > 0 {
		fmt.Println("\nPlease provide values for the following parameters:")
		for _, param := range op.InputParameters {
			fmt.Printf("%s (%s): ", param.Name, param.Type)

			if e.scanner.Scan() {
				value := strings.TrimSpace(e.scanner.Text())
				if value != "" {
					values[param.Name] = value
				}
			}
		}
	} else if len(op.InputParts) > 0 {
		fmt.Println("\nPlease provide values for the following parameters:")
		for _, part := range op.InputParts {
			partName := part.Name
			if part.Element != "" {
				partName = e.getLocalName(part.Element)
			}

			prompt := fmt.Sprintf("%s", partName)
			if part.Type != "" {
				prompt += fmt.Sprintf(" (%s)", e.getLocalName(part.Type))
			}
			fmt.Printf("%s: ", prompt)

			if e.scanner.Scan() {
				value := strings.TrimSpace(e.scanner.Text())
				if value != "" {
					values[partName] = value
				}
			}
		}
	}

	// Build request with provided values if we have any parameters
	if len(op.InputParameters) > 0 || len(op.InputParts) > 0 {
		request := rb.BuildInteractiveTemplate(op, values)
		fmt.Println("\n📄 Generated Request:")
		fmt.Println(request)

		fmt.Print("\nSend this request? (Y/n): ")
		if e.scanner.Scan() {
			answer := strings.ToLower(strings.TrimSpace(e.scanner.Text()))
			// Default to yes if just Enter is pressed
			if answer == "" || answer == "y" || answer == "yes" {
				e.sendRequest(op, []byte(request))
			}
		}
	} else {
		fmt.Println("ℹ️  No input parameters found for this operation.")
		fmt.Println("You may need to provide a custom request body.")
	}
}

func (e *Explorer) sendRequest(op *wsdl.Operation, body []byte) {
	fmt.Println("\n📤 Sending request...")
	response, err := e.client.CallWithAuth(e.service.Endpoint, op.SoapAction, body, nil, e.auth)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Printf("\n📥 Response (Status: %d):\n", response.StatusCode)

	// Pretty print the response
	xmlFormatter := formatter.NewXMLFormatter()
	formatted, _ := xmlFormatter.Format(response.Body)
	fmt.Println(formatted)

	// Also extract just the body content
	bodyContent, _ := xmlFormatter.ExtractBody(response.Body)
	if bodyContent != string(response.Body) {
		fmt.Println("\n📦 Response Body Content:")
		formattedBody, _ := xmlFormatter.Format([]byte(bodyContent))
		fmt.Println(formattedBody)
	}
}

func (e *Explorer) getLocalName(qname string) string {
	parts := strings.Split(qname, ":")
	if len(parts) > 1 {
		return parts[1]
	}
	return qname
}

func (e *Explorer) generateReport() {
	fmt.Println("\n📊 Generate Service Report")
	fmt.Println("1. JSON format")
	fmt.Println("2. YAML format")
	fmt.Println("0. Cancel")
	fmt.Print("Select format: ")

	choice, err := e.readSingleChar()
	if err != nil {
		return
	}

	var format string
	switch choice {
	case "0":
		return
	case "1":
		format = "json"
	case "2":
		format = "yaml"
	default:
		fmt.Println("❌ Invalid option")
		return
	}

	generator := report.NewGenerator()
	rep := generator.Generate(e.service, e.wsdlURL, true)

	var output []byte
	switch format {
	case "json":
		output, err = json.MarshalIndent(rep, "", "  ")
	case "yaml":
		output, err = yaml.Marshal(rep)
	}

	if err != nil {
		fmt.Printf("❌ Failed to generate report: %v\n", err)
		return
	}

	fmt.Printf("\n📋 Service Report (%s):\n", strings.ToUpper(format))
	fmt.Println("========================================")
	fmt.Println(string(output))
}

func (e *Explorer) readSingleChar() (string, error) {
	// Save current terminal state
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return "", err
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// Read single character
	b := make([]byte, 1)
	_, err = os.Stdin.Read(b)
	if err != nil {
		return "", err
	}

	// Check for Ctrl+C (ASCII 3)
	if b[0] == 3 {
		fmt.Println("\n\nInterrupted by user")
		os.Exit(0)
	}

	// Echo the character (except for control characters)
	if b[0] >= 32 && b[0] < 127 {
		fmt.Printf("%c\n", b[0])
	} else {
		fmt.Println()
	}

	return string(b[0]), nil
}
