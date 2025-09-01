package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/albertogferrario/wsdl-cli/pkg/report"
	"github.com/albertogferrario/wsdl-cli/pkg/wsdl"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	reportFormat string
	includeStats bool
)

var reportCmd = &cobra.Command{
	Use:   "report [WSDL URL]",
	Short: "Generate structured WSDL service report",
	Long:  `Generate structured report of WSDL service. Includes service metadata, operations, parameters, and statistics.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runReport,
}

func init() {
	reportCmd.Flags().StringVarP(&reportFormat, "format", "f", "json", "Output format (json, yaml)")
	reportCmd.Flags().BoolVar(&includeStats, "stats", true, "Include statistics in the report")
}

func runReport(cmd *cobra.Command, args []string) error {
	wsdlURL := args[0]

	// Parse WSDL
	parser := wsdl.NewParser()
	service, err := parser.Parse(wsdlURL)
	if err != nil {
		return fmt.Errorf("failed to parse WSDL: %w", err)
	}

	// Generate report
	generator := report.NewGenerator()
	rep := generator.Generate(service, wsdlURL, includeStats)

	// Marshal report based on format
	var output []byte
	switch reportFormat {
	case "json":
		output, err = json.MarshalIndent(rep, "", "  ")
	case "yaml":
		output, err = yaml.Marshal(rep)
	default:
		return fmt.Errorf("unsupported format: %s", reportFormat)
	}

	if err != nil {
		return fmt.Errorf("failed to marshal report: %w", err)
	}

	// Print report to stdout
	fmt.Println(string(output))

	return nil
}
