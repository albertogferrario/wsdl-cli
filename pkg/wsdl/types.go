package wsdl

import "encoding/xml"

type Service struct {
	Name            string
	TargetNamespace string
	Endpoint        string
	Operations      []Operation
}

type Operation struct {
	Name            string
	InputMessage    string
	OutputMessage   string
	SoapAction      string
	InputParts      []Part
	OutputParts     []Part
	InputParameters []Parameter
}

type Definitions struct {
	XMLName         xml.Name     `xml:"definitions"`
	Name            string       `xml:"name,attr"`
	TargetNamespace string       `xml:"targetNamespace,attr"`
	Types           Types        `xml:"types"`
	Services        []ServiceDef `xml:"service"`
	PortTypes       []PortType   `xml:"portType"`
	Bindings        []Binding    `xml:"binding"`
	Messages        []Message    `xml:"message"`
}

type ServiceDef struct {
	Name  string `xml:"name,attr"`
	Ports []Port `xml:"port"`
}

type Port struct {
	Name        string      `xml:"name,attr"`
	Binding     string      `xml:"binding,attr"`
	SOAPAddress SOAPAddress `xml:"http://schemas.xmlsoap.org/wsdl/soap/ address"`
}

type SOAPAddress struct {
	Location string `xml:"location,attr"`
}

type PortType struct {
	Name       string              `xml:"name,attr"`
	Operations []PortTypeOperation `xml:"operation"`
}

type PortTypeOperation struct {
	Name   string        `xml:"name,attr"`
	Input  OperationPart `xml:"input"`
	Output OperationPart `xml:"output"`
}

type OperationPart struct {
	Message string `xml:"message,attr"`
}

type Binding struct {
	Name       string             `xml:"name,attr"`
	Type       string             `xml:"type,attr"`
	Operations []BindingOperation `xml:"operation"`
}

type BindingOperation struct {
	Name          string        `xml:"name,attr"`
	SOAPOperation SOAPOperation `xml:"http://schemas.xmlsoap.org/wsdl/soap/ operation"`
}

type SOAPOperation struct {
	SOAPAction string `xml:"soapAction,attr"`
}

type Message struct {
	Name  string `xml:"name,attr"`
	Parts []Part `xml:"part"`
}

type Part struct {
	Name    string `xml:"name,attr"`
	Element string `xml:"element,attr"`
	Type    string `xml:"type,attr"`
}

// Schema types for parsing WSDL schema definitions
type Types struct {
	Schemas []Schema `xml:"http://www.w3.org/2001/XMLSchema schema"`
}

type Schema struct {
	TargetNamespace string    `xml:"targetNamespace,attr"`
	Elements        []Element `xml:"element"`
}

type Element struct {
	Name        string       `xml:"name,attr"`
	Type        string       `xml:"type,attr"`
	ComplexType *ComplexType `xml:"complexType"`
}

type ComplexType struct {
	Sequence *Sequence `xml:"sequence"`
}

type Sequence struct {
	Elements []Element `xml:"element"`
}

// Parameter represents a parsed operation parameter
type Parameter struct {
	Name     string
	Type     string
	Required bool
}
