# Profile API with Cat Facts

A simple RESTful API built with Go and Gin framework that returns profile information along with dynamic cat facts from an external API.

## Features

- ✅ RESTful GET endpoint at `/me`
- ✅ Returns JSON response with proper `Content-Type: application/json` header
- ✅ Integrates with [Cat Facts API](https://catfact.ninja/fact) for dynamic cat facts
- ✅ Fresh cat fact on every request (no caching)
- ✅ Dynamic UTC timestamp in ISO 8601 format
- ✅ Proper error handling and timeout management
- ✅ CORS support for cross-origin requests
- ✅ Environment variable configuration
- ✅ Health check endpoint
- ✅ Graceful error responses

## Response Structure

The `/me` endpoint returns the following JSON structure:

```json
{
  "status": "success",
  "user": {
    "email": "your-email@example.com",
    "name": "Your Full Name",
    "stack": "Go/Gin"
  },
  "timestamp": "2025-10-19T12:34:56.789Z",
  "fact": "A cat's learning capacity is about the same as a 2- to 3-year-old child."
}
```

## Prerequisites

- Go 1.21 or higher
- Internet connection (to fetch cat facts from external API)

## Installation

1. **Clone or download this repository**

2. **Install dependencies**

   ```bash
   go mod download
   ```

3. **Configure environment variables (optional)**

   Copy the example environment file:

   ```bash
   cp .env.example .env
   ```

   Edit `.env` with your information:

   ```
   USER_EMAIL=your-email@example.com
   USER_NAME=Your Full Name
   PORT=8080
   GIN_MODE=release
   ```

   Alternatively, you can export environment variables directly:

   ```bash
   export USER_EMAIL="your-email@example.com"
   export USER_NAME="Your Full Name"
   export PORT=8080
   ```

## Running Locally

### Method 1: Using `go run`

```bash
go run main.go
```

### Method 2: Build and run the binary

```bash
# Build the application
go build -o profile-api main.go

# Run the binary
./profile-api
```

### Method 3: With environment variables

```bash
USER_EMAIL="john.doe@example.com" USER_NAME="John Doe" PORT=8080 go run main.go
```

The server will start on the configured port (default: 8080) and display:

```
Starting server on port 8080...
Access the profile endpoint at: http://localhost:8080/me
```

## API Endpoints

### GET /me

Returns profile information with a random cat fact.

**Request:**

```bash
curl http://localhost:8080/me
```

**Response (200 OK):**

```json
{
  "status": "success",
  "user": {
    "email": "your-email@example.com",
    "name": "Your Full Name",
    "stack": "Go/Gin"
  },
  "timestamp": "2025-10-19T12:34:56.789123456Z",
  "fact": "Cats have 32 muscles in each ear."
}
```

**Error Response (503 Service Unavailable):**

```json
{
  "status": "error",
  "message": "Failed to fetch cat fact from external API"
}
```

### GET /health

Health check endpoint to verify the server is running.

**Request:**

```bash
curl http://localhost:8080/health
```

**Response (200 OK):**

```json
{
  "status": "healthy",
  "time": "2025-10-19T12:34:56Z"
}
```

## Testing

### Manual Testing

Test the endpoint using `curl`:

```bash
# Test the /me endpoint
curl -i http://localhost:8080/me

# Test with pretty JSON output
curl http://localhost:8080/me | jq

# Test multiple times to see different cat facts
for i in {1..3}; do echo "Request $i:"; curl -s http://localhost:8080/me | jq .fact; done
```

### Expected Behavior

1. Each request should return a `200 OK` status code
2. Content-Type header should be `application/json`
3. The `timestamp` field should update with each request
4. The `fact` field should contain different cat facts on each request
5. All required fields should be present in the response

## Error Handling

The API handles the following error scenarios:

- **External API Timeout**: 5-second timeout for Cat Facts API requests
- **External API Failure**: Returns `503 Service Unavailable` with error message
- **Network Errors**: Gracefully handles network connectivity issues
- **Invalid Response**: Handles cases where the external API returns unexpected data

## Configuration

### Environment Variables

| Variable     | Description                             | Default                  |
| ------------ | --------------------------------------- | ------------------------ |
| `USER_EMAIL` | Your email address                      | `your-email@example.com` |
| `USER_NAME`  | Your full name                          | `Your Full Name`         |
| `PORT`       | Server port                             | `8080`                   |
| `GIN_MODE`   | Gin framework mode (debug/release/test) | `release`                |

## Project Structure

```
stage-0/
├── main.go                          # Application entry point
├── internal/                        # Private application packages
│   ├── config/                      # Configuration management
│   │   └── config.go                # Environment variable loading
│   ├── models/                      # Data structures
│   │   └── response.go              # Response models
│   ├── service/                     # Business logic layer
│   │   └── catfact.go               # Cat Facts API integration
│   ├── handler/                     # HTTP request handlers
│   │   ├── profile.go               # Profile endpoint handler
│   │   └── health.go                # Health check handler
│   ├── middleware/                  # HTTP middleware
│   │   └── cors.go                  # CORS middleware
│   └── router/                      # Route configuration
│       └── router.go                # Router setup
├── go.mod                           # Go module dependencies
├── go.sum                           # Dependency checksums
├── .env.example                     # Example environment variables
├── .gitignore                       # Git ignore rules
├── README.md                        # This file
└── ARCHITECTURE.md                  # Architecture documentation
```

The application follows a modular architecture with clear separation of concerns:

- **config**: Configuration management
- **models**: Data structures and type definitions
- **service**: Business logic and external API integrations
- **handler**: HTTP request handlers
- **middleware**: Cross-cutting concerns (CORS, logging, etc.)
- **router**: Route registration and setup


## Technical Details

- **Framework**: Gin Web Framework (v1.10.0)
- **Go Version**: 1.21+
- **External API**: [Cat Facts API](https://catfact.ninja/fact)
- **Timeout**: 5 seconds for external API calls
- **Timestamp Format**: ISO 8601 (RFC3339Nano)
- **CORS**: Enabled for all origins

