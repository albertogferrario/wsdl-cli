package report

import "time"

// Report represents the complete service report for API integration
type Report struct {
	Metadata   Metadata    `json:"metadata" yaml:"metadata"`
	Service    ServiceInfo `json:"service" yaml:"service"`
	Operations []Operation `json:"operations" yaml:"operations"`
	Statistics *Statistics `json:"statistics,omitempty" yaml:"statistics,omitempty"`
}

// Metadata contains report generation information
type Metadata struct {
	GeneratedAt time.Time `json:"generated_at" yaml:"generated_at"`
	Version     string    `json:"version" yaml:"version"`
	WSDLURL     string    `json:"wsdl_url" yaml:"wsdl_url"`
}

// ServiceInfo contains service-level information
type ServiceInfo struct {
	Name            string   `json:"name" yaml:"name"`
	TargetNamespace string   `json:"target_namespace" yaml:"target_namespace"`
	Endpoints       []string `json:"endpoints" yaml:"endpoints"`
	Description     string   `json:"description,omitempty" yaml:"description,omitempty"`
}

// Operation represents a SOAP operation with full details
type Operation struct {
	Name        string      `json:"name" yaml:"name"`
	SoapAction  string      `json:"soap_action" yaml:"soap_action"`
	Description string      `json:"description,omitempty" yaml:"description,omitempty"`
	Input       MessageInfo `json:"input" yaml:"input"`
	Output      MessageInfo `json:"output" yaml:"output"`
}

// MessageInfo contains information about operation messages
type MessageInfo struct {
	Name       string      `json:"name" yaml:"name"`
	Parameters []Parameter `json:"parameters" yaml:"parameters"`
}

// Parameter represents an operation parameter
type Parameter struct {
	Name        string `json:"name" yaml:"name"`
	Type        string `json:"type" yaml:"type"`
	Required    bool   `json:"required" yaml:"required"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// Statistics contains optional service statistics
type Statistics struct {
	TotalOperations int            `json:"total_operations" yaml:"total_operations"`
	TotalEndpoints  int            `json:"total_endpoints" yaml:"total_endpoints"`
	ComplexityScore int            `json:"complexity_score" yaml:"complexity_score"`
	TypeBreakdown   map[string]int `json:"type_breakdown" yaml:"type_breakdown"`
}
