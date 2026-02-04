# Auth Client

The auth client provides service-to-service authentication for Minisource microservices.

## Quick Start

```go
package main

import (
    "context"
    "log"
    
    "github.com/minisource/go-sdk/auth"
)

func main() {
    // Create auth client
    client := auth.NewClient(auth.ClientConfig{
        BaseURL:      "http://auth:8080",
        ClientID:     "your-client-id",
        ClientSecret: "your-client-secret",
        AutoRefresh:  true,
    })

    // Get a token
    token, err := client.GetToken(context.Background())
    if err != nil {
        log.Fatal(err)
    }
    
    log.Printf("Token: %s", token)
}
```

## Usage with HTTP Client

The auth client provides an HTTP client that automatically adds authentication:

```go
// Get authenticated HTTP client
httpClient := client.HTTPClient()

// Make authenticated requests
resp, err := httpClient.Get("http://other-service/api/endpoint")
```

## Usage with Custom HTTP Transport

```go
// Create custom transport with auth
transport := client.RoundTripper(http.DefaultTransport)

httpClient := &http.Client{
    Transport: transport,
    Timeout:   30 * time.Second,
}
```

## Token Validation

```go
// Validate a token
validation, err := client.ValidateToken(ctx, token)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Valid: %v, Service: %s, Scopes: %v\n", 
    validation.Valid, 
    validation.ServiceName, 
    validation.Scopes)
```

## Health Check

```go
if client.IsHealthy(ctx) {
    log.Println("Auth service is healthy")
}
```

## Configuration

| Option | Description | Default |
|--------|-------------|---------|
| BaseURL | Auth service URL | Required |
| ClientID | Service client ID | Required |
| ClientSecret | Service client secret | Required |
| Timeout | HTTP timeout | 10s |
| AutoRefresh | Auto-refresh expired tokens | false |
