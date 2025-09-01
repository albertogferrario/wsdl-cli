package formatter

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
)

type XMLFormatter struct {
	Indent string
}

func NewXMLFormatter() *XMLFormatter {
	return &XMLFormatter{
		Indent: "  ",
	}
}

func (f *XMLFormatter) Format(data []byte) (string, error) {
	// First try to decode as XML to validate
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var buf bytes.Buffer
	encoder := xml.NewEncoder(&buf)
	encoder.Indent("", f.Indent)

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			// If parsing fails, return the original
			return string(data), nil
		}

		if err := encoder.EncodeToken(token); err != nil {
			return string(data), nil
		}
	}

	if err := encoder.Flush(); err != nil {
		return string(data), nil
	}

	return buf.String(), nil
}

func (f *XMLFormatter) FormatCompact(data []byte) string {
	// Remove unnecessary whitespace while preserving structure
	lines := strings.Split(string(data), "\n")
	var result []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return strings.Join(result, "\n")
}

func (f *XMLFormatter) ExtractBody(soapResponse []byte) (string, error) {
	// Simple extraction of SOAP body content
	responseStr := string(soapResponse)

	// Find Body start
	bodyStart := strings.Index(responseStr, "<soap:Body>")
	if bodyStart == -1 {
		bodyStart = strings.Index(responseStr, "<soapenv:Body>")
		if bodyStart == -1 {
			bodyStart = strings.Index(responseStr, "<Body>")
			if bodyStart == -1 {
				return responseStr, nil
			}
		}
	}

	// Find Body end
	bodyEnd := strings.Index(responseStr, "</soap:Body>")
	if bodyEnd == -1 {
		bodyEnd = strings.Index(responseStr, "</soapenv:Body>")
		if bodyEnd == -1 {
			bodyEnd = strings.Index(responseStr, "</Body>")
			if bodyEnd == -1 {
				return responseStr, nil
			}
		}
	}

	// Extract content between body tags
	startTag := strings.Index(responseStr[bodyStart:], ">") + bodyStart + 1
	if startTag > bodyStart && bodyEnd > startTag {
		bodyContent := responseStr[startTag:bodyEnd]
		return strings.TrimSpace(bodyContent), nil
	}

	return responseStr, nil
}
