package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wsdl-cli",
	Short: "Command-line interface for WSDL/SOAP services",
	Long:  `Command-line interface for WSDL/SOAP web services. Parse, test, explore, and generate reports.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(testCmd)
	rootCmd.AddCommand(parseCmd)
	rootCmd.AddCommand(exploreCmd)
	rootCmd.AddCommand(reportCmd)
}
