# WSDL CLI

Command-line interface for WSDL/SOAP web services. Test operations, explore services interactively, and generate reports for API integration.

## Features

- Parse WSDL files to extract service information
- Execute SOAP operations with custom payloads
- Interactive terminal interface for service exploration
- Generate service reports in JSON/YAML format
- Support for Basic Authentication and WS-Security
- Override service endpoints

## Installation

### From Source

```bash
git clone https://github.com/albertogferrario/wsdl-cli.git
cd wsdl-cli
go build -o wsdl-cli
```

### Prerequisites

- Go 1.23 or higher
- Terminal with UTF-8 support (for interactive mode)

## Usage

```bash
# Parse a WSDL file
./wsdl-cli parse https://example.com/service?wsdl

# Test an operation
./wsdl-cli test https://example.com/service?wsdl \
  --operation GetUser \
  --body-file request.xml

# Explore interactively
./wsdl-cli explore https://example.com/service?wsdl

# Generate a report
./wsdl-cli report https://example.com/service?wsdl --format json
```

## Commands

### Parse

Display service information from a WSDL file:

```bash
./wsdl-cli parse <WSDL_URL>
```

Output includes:
- Service name and namespace
- Available operations
- Endpoints
- Input/output parameters

### Test

Execute a SOAP operation:

```bash
./wsdl-cli test <WSDL_URL> [flags]

Flags:
  --operation string   Operation name to test (required)
  --body-file string   Path to request body XML file
  --endpoint string    Override service endpoint
  --output string      Output format: text or json (default "text")
  --header strings     Custom HTTP headers (format: "Key=Value")
  --auth-type string   Authentication type: basic or wssecurity
  --username string    Username for authentication
  --password string    Password for authentication
```

Example:
```bash
./wsdl-cli test https://api.example.com/service?wsdl \
  --operation CreateOrder \
  --body-file order.xml \
  --auth-type wssecurity \
  --username myuser \
  --password mypass
```

### Explore

Interactive terminal interface for WSDL service exploration:

```bash
./wsdl-cli explore <WSDL_URL>
```

Navigation:
- Arrow keys: Navigate operations
- Enter: Select operation
- Tab: Switch panels
- Esc: Go back
- q: Quit

### Report

Generate structured service reports:

```bash
./wsdl-cli report <WSDL_URL> [flags]

Flags:
  --format string   Output format: json or yaml (default "json")
  --stats          Include service statistics (default true)
```

Report structure:
```json
{
  "metadata": {
    "generated_at": "2025-09-01T10:00:00Z",
    "version": "1.0.0",
    "wsdl_url": "https://example.com/service?wsdl"
  },
  "service": {
    "name": "UserService",
    "target_namespace": "http://example.com/user",
    "endpoints": ["https://api.example.com/UserService"]
  },
  "operations": [
    {
      "name": "GetUser",
      "soap_action": "http://example.com/user/GetUser",
      "input": {
        "name": "GetUserRequest",
        "parameters": [
          {
            "name": "userId",
            "type": "string",
            "required": true
          }
        ]
      }
    }
  ]
}
```

## Authentication

### Environment Variables

```bash
export WSDL_AUTH_TYPE=basic
export WSDL_USERNAME=myuser
export WSDL_PASSWORD=mypass
export WSDL_URL=https://api.example.com/service?wsdl

./wsdl-cli test --operation GetUser --body-file request.xml
```

### Basic Authentication

```bash
./wsdl-cli test <WSDL_URL> \
  --auth-type basic \
  --username user \
  --password pass \
  --operation GetData
```

### WS-Security

Adds SOAP security headers with UsernameToken:

```bash
./wsdl-cli test <WSDL_URL> \
  --auth-type wssecurity \
  --username user \
  --password pass \
  --operation SecureOperation
```

## Request Bodies

### From File

```bash
./wsdl-cli test <WSDL_URL> \
  --operation CreateUser \
  --body-file request.xml
```

### From Stdin

```bash
echo '<User><Name>John</Name></User>' | ./wsdl-cli test <WSDL_URL> \
  --operation CreateUser
```

## Examples

Sample request files in `examples/`:

- `get-user-request.xml` - User lookup
- `create-order-request.xml` - Nested structures
- `search-products-request.xml` - Query criteria

## Integration

```bash
# Extract operation names
./wsdl-cli report https://api.example.com/service?wsdl | jq '.operations[].name'

# Export service specification
./wsdl-cli report https://api.example.com/service?wsdl --format yaml > service-spec.yaml

# Pipeline integration
./wsdl-cli report $SERVICE_URL | python validate_api.py
```

## License

MIT