package report

import (
	"strings"
	"time"

	"github.com/albertogferrario/wsdl-cli/pkg/wsdl"
)

// Generator creates reports from WSDL services
type Generator struct {
	version string
}

// NewGenerator creates a new report generator
func NewGenerator() *Generator {
	return &Generator{
		version: "1.0.0",
	}
}

// Generate creates a comprehensive report from a WSDL service
func (g *Generator) Generate(service *wsdl.Service, wsdlURL string, includeStats bool) *Report {
	report := &Report{
		Metadata: Metadata{
			GeneratedAt: time.Now(),
			Version:     g.version,
			WSDLURL:     wsdlURL,
		},
		Service: ServiceInfo{
			Name:            service.Name,
			TargetNamespace: service.TargetNamespace,
			Endpoints:       []string{service.Endpoint},
		},
		Operations: g.convertOperations(service.Operations),
	}

	if includeStats {
		report.Statistics = g.generateStatistics(service)
	}

	return report
}

// convertOperations converts WSDL operations to report operations
func (g *Generator) convertOperations(wsdlOps []wsdl.Operation) []Operation {
	operations := make([]Operation, 0, len(wsdlOps))

	for _, op := range wsdlOps {
		operation := Operation{
			Name:       op.Name,
			SoapAction: op.SoapAction,
			Input: MessageInfo{
				Name:       op.InputMessage,
				Parameters: g.convertParameters(op.InputParameters),
			},
			Output: MessageInfo{
				Name:       op.OutputMessage,
				Parameters: make([]Parameter, 0), // Output parameters could be parsed similarly
			},
		}
		operations = append(operations, operation)
	}

	return operations
}

// convertParameters converts WSDL parameters to report parameters
func (g *Generator) convertParameters(wsdlParams []wsdl.Parameter) []Parameter {
	params := make([]Parameter, 0, len(wsdlParams))

	for _, p := range wsdlParams {
		param := Parameter{
			Name:     p.Name,
			Type:     g.normalizeType(p.Type),
			Required: p.Required,
		}
		params = append(params, param)
	}

	return params
}

// normalizeType converts XML schema types to more readable format
func (g *Generator) normalizeType(xmlType string) string {
	// Remove namespace prefixes
	parts := strings.Split(xmlType, ":")
	if len(parts) > 1 {
		xmlType = parts[1]
	}

	// Map common XML schema types to simpler names
	typeMap := map[string]string{
		"string":       "string",
		"int":          "integer",
		"integer":      "integer",
		"long":         "long",
		"double":       "double",
		"float":        "float",
		"boolean":      "boolean",
		"dateTime":     "datetime",
		"date":         "date",
		"decimal":      "decimal",
		"base64Binary": "binary",
	}

	if mapped, ok := typeMap[xmlType]; ok {
		return mapped
	}

	return xmlType
}

// generateStatistics creates service statistics
func (g *Generator) generateStatistics(service *wsdl.Service) *Statistics {
	stats := &Statistics{
		TotalOperations: len(service.Operations),
		TotalEndpoints:  1, // Currently we track one endpoint per service
		TypeBreakdown:   make(map[string]int),
	}

	// Count parameter types
	for _, op := range service.Operations {
		for _, param := range op.InputParameters {
			normalizedType := g.normalizeType(param.Type)
			stats.TypeBreakdown[normalizedType]++
		}
	}

	// Calculate complexity score (simple heuristic)
	stats.ComplexityScore = g.calculateComplexity(service)

	return stats
}

// calculateComplexity calculates a simple complexity score
func (g *Generator) calculateComplexity(service *wsdl.Service) int {
	score := 0

	// Base score on number of operations
	score += len(service.Operations) * 10

	// Add complexity for parameters
	for _, op := range service.Operations {
		score += len(op.InputParameters) * 5
	}

	return score
}
