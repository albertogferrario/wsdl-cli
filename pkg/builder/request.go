package builder

import (
	"fmt"
	"strings"

	"github.com/albertogferrario/wsdl-cli/pkg/wsdl"
)

type RequestBuilder struct{}

func NewRequestBuilder() *RequestBuilder {
	return &RequestBuilder{}
}

func (rb *RequestBuilder) BuildTemplate(op *wsdl.Operation) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("<%s", op.Name))

	// Add namespace if we have parts with elements
	if len(op.InputParts) > 0 && op.InputParts[0].Element != "" {
		builder.WriteString(" xmlns=\"http://example.com/namespace\"")
	}
	builder.WriteString(">\n")

	// Build content based on message parts
	for _, part := range op.InputParts {
		rb.buildPartTemplate(&builder, part, "  ")
	}

	// If no parts, add a helpful comment
	if len(op.InputParts) == 0 {
		builder.WriteString("  <!-- Add your request parameters here -->\n")
		builder.WriteString("  <!-- Check the WSDL for required elements -->\n")
	}

	builder.WriteString(fmt.Sprintf("</%s>", op.Name))

	return builder.String()
}

func (rb *RequestBuilder) buildPartTemplate(builder *strings.Builder, part wsdl.Part, indent string) {
	if part.Element != "" {
		// Element-based part
		elementName := rb.getLocalName(part.Element)
		builder.WriteString(fmt.Sprintf("%s<%s>", indent, elementName))
		builder.WriteString(rb.getTypeHint(part.Element))
		builder.WriteString(fmt.Sprintf("</%s>\n", elementName))
	} else if part.Type != "" {
		// Type-based part
		builder.WriteString(fmt.Sprintf("%s<%s>", indent, part.Name))
		builder.WriteString(rb.getTypeHint(part.Type))
		builder.WriteString(fmt.Sprintf("</%s>\n", part.Name))
	} else {
		// Generic part
		builder.WriteString(fmt.Sprintf("%s<%s>", indent, part.Name))
		builder.WriteString("<!-- value -->")
		builder.WriteString(fmt.Sprintf("</%s>\n", part.Name))
	}
}

func (rb *RequestBuilder) getTypeHint(typeStr string) string {
	localType := rb.getLocalName(typeStr)

	switch localType {
	case "string":
		return "<!-- string value -->"
	case "int", "integer", "long":
		return "<!-- numeric value -->"
	case "boolean":
		return "<!-- true or false -->"
	case "dateTime":
		return "<!-- 2025-09-01T10:00:00Z -->"
	case "date":
		return "<!-- 2025-09-01 -->"
	case "decimal", "float", "double":
		return "<!-- decimal value -->"
	default:
		return "<!-- complex type - check WSDL schema -->"
	}
}

func (rb *RequestBuilder) getLocalName(qname string) string {
	parts := strings.Split(qname, ":")
	if len(parts) > 1 {
		return parts[1]
	}
	return qname
}

func (rb *RequestBuilder) BuildInteractiveTemplate(op *wsdl.Operation, values map[string]string) string {
	var builder strings.Builder

	// Add namespace for better compatibility
	builder.WriteString(fmt.Sprintf("<%s xmlns=\"http://www.dataaccess.com/webservicesserver/\">\n", op.Name))

	// Use schema parameters if available
	if len(op.InputParameters) > 0 {
		for _, param := range op.InputParameters {
			value, exists := values[param.Name]
			if !exists {
				value = rb.getTypeHint(param.Type)
			}
			builder.WriteString(fmt.Sprintf("  <%s>%s</%s>\n", param.Name, value, param.Name))
		}
	} else {
		// Fall back to parts
		for _, part := range op.InputParts {
			partName := part.Name
			if part.Element != "" {
				partName = rb.getLocalName(part.Element)
			}

			value, exists := values[partName]
			if !exists {
				value = rb.getTypeHint(part.Type)
			}

			builder.WriteString(fmt.Sprintf("  <%s>%s</%s>\n", partName, value, partName))
		}
	}

	builder.WriteString(fmt.Sprintf("</%s>", op.Name))

	return builder.String()
}
