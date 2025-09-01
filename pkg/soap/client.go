package soap

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
}

type Response struct {
	StatusCode int
	Headers    map[string][]string
	Body       []byte
}

type AuthConfig struct {
	Type     string // "basic", "wssecurity", or "none"
	Username string
	Password string
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{},
	}
}

func (c *Client) Call(endpoint, soapAction string, body []byte, headers map[string]string) (*Response, error) {
	return c.CallWithAuth(endpoint, soapAction, body, headers, nil)
}

func (c *Client) CallWithAuth(endpoint, soapAction string, body []byte, headers map[string]string, auth *AuthConfig) (*Response, error) {
	var envelope []byte

	if auth != nil && auth.Type == "wssecurity" {
		envelope = c.wrapInEnvelopeWithWSSecurity(body, auth.Username, auth.Password)
	} else {
		envelope = c.wrapInEnvelope(body)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(envelope))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	if soapAction != "" {
		req.Header.Set("SOAPAction", soapAction)
	}

	if auth != nil && auth.Type == "basic" {
		basicAuth := base64.StdEncoding.EncodeToString([]byte(auth.Username + ":" + auth.Password))
		req.Header.Set("Authorization", "Basic "+basicAuth)
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       respBody,
	}, nil
}

func (c *Client) wrapInEnvelope(body []byte) []byte {
	envelope := `<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    %s
  </soap:Body>
</soap:Envelope>`

	return []byte(fmt.Sprintf(envelope, string(body)))
}

func (c *Client) wrapInEnvelopeWithWSSecurity(body []byte, username, password string) []byte {
	timestamp := time.Now().UTC().Format(time.RFC3339)
	envelope := `<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:wsse="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd" xmlns:wsu="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd">
  <soap:Header>
    <wsse:Security soap:mustUnderstand="1">
      <wsu:Timestamp wsu:Id="TS-1">
        <wsu:Created>%s</wsu:Created>
      </wsu:Timestamp>
      <wsse:UsernameToken wsu:Id="UsernameToken-1">
        <wsse:Username>%s</wsse:Username>
        <wsse:Password Type="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-username-token-profile-1.0#PasswordText">%s</wsse:Password>
      </wsse:UsernameToken>
    </wsse:Security>
  </soap:Header>
  <soap:Body>
    %s
  </soap:Body>
</soap:Envelope>`

	return []byte(fmt.Sprintf(envelope, timestamp, username, password, string(body)))
}
