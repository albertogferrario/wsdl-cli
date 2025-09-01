package wsdl

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Parser struct {
	client *http.Client
}

func NewParser() *Parser {
	return &Parser{
		client: &http.Client{},
	}
}

func (p *Parser) Parse(url string) (*Service, error) {
	resp, err := p.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch WSDL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var definitions Definitions
	if err := xml.Unmarshal(body, &definitions); err != nil {
		return nil, fmt.Errorf("failed to parse WSDL: %w", err)
	}

	return p.buildService(&definitions)
}

func (p *Parser) buildService(def *Definitions) (*Service, error) {
	service := &Service{
		Name:            def.Name,
		TargetNamespace: def.TargetNamespace,
		Operations:      make([]Operation, 0),
	}

	for _, svc := range def.Services {
		service.Name = svc.Name
		for _, port := range svc.Ports {
			if port.SOAPAddress.Location != "" {
				service.Endpoint = port.SOAPAddress.Location
			}

			binding := p.findBinding(def, port.Binding)
			if binding == nil {
				continue
			}

			portType := p.findPortType(def, binding.Type)
			if portType == nil {
				continue
			}

			for _, op := range portType.Operations {
				operation := Operation{
					Name:          op.Name,
					InputMessage:  p.getMessageName(op.Input.Message),
					OutputMessage: p.getMessageName(op.Output.Message),
				}

				for _, bindOp := range binding.Operations {
					if bindOp.Name == op.Name {
						operation.SoapAction = bindOp.SOAPOperation.SOAPAction
						break
					}
				}

				// Extract message parts
				inputMsg := p.findMessage(def, op.Input.Message)
				if inputMsg != nil {
					operation.InputParts = inputMsg.Parts
					// Extract parameters from schema if available
					operation.InputParameters = p.extractParameters(def, inputMsg)
				}

				outputMsg := p.findMessage(def, op.Output.Message)
				if outputMsg != nil {
					operation.OutputParts = outputMsg.Parts
				}

				service.Operations = append(service.Operations, operation)
			}
		}
	}

	return service, nil
}

func (p *Parser) findBinding(def *Definitions, name string) *Binding {
	localName := p.getLocalName(name)
	for _, b := range def.Bindings {
		if b.Name == localName {
			return &b
		}
	}
	return nil
}

func (p *Parser) findPortType(def *Definitions, name string) *PortType {
	localName := p.getLocalName(name)
	for _, pt := range def.PortTypes {
		if pt.Name == localName {
			return &pt
		}
	}
	return nil
}

func (p *Parser) getLocalName(qname string) string {
	parts := strings.Split(qname, ":")
	if len(parts) > 1 {
		return parts[1]
	}
	return qname
}

func (p *Parser) getMessageName(qname string) string {
	return p.getLocalName(qname)
}

func (p *Parser) findMessage(def *Definitions, name string) *Message {
	localName := p.getLocalName(name)
	for _, m := range def.Messages {
		if m.Name == localName {
			return &m
		}
	}
	return nil
}

func (p *Parser) extractParameters(def *Definitions, msg *Message) []Parameter {
	var parameters []Parameter

	// For each message part that references an element
	for _, part := range msg.Parts {
		if part.Element != "" {
			// Find the element in the schema
			elementName := p.getLocalName(part.Element)
			for _, schema := range def.Types.Schemas {
				for _, element := range schema.Elements {
					if element.Name == elementName && element.ComplexType != nil && element.ComplexType.Sequence != nil {
						// Extract parameters from the sequence
						for _, seqElement := range element.ComplexType.Sequence.Elements {
							param := Parameter{
								Name:     seqElement.Name,
								Type:     p.getLocalName(seqElement.Type),
								Required: true, // Default to required
							}
							parameters = append(parameters, param)
						}
					}
				}
			}
		}
	}

	return parameters
}
