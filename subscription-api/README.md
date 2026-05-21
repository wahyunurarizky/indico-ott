# INDICO OTT Integration Service - Backend

Fullstack OTT subscription and activation service for INDICO platform. This implementation focuses on the backend Go service that integrates with NETPLAY Premium and supports extensible provider abstraction.

## Project Overview

This project implements an OTT (Over-The-Top) subscription service that:

- Accepts subscription requests from an external purchase platform
- Simulates SMS delivery with activation links
- Integrates with NETPLAY API for subscription activation
- Manages activation state locally
- Provides subscription status checking
- Supports extensible provider architecture for adding new OTT partners

## Tech Stack

**Backend:**

- Go 1.22+
- Gin framework for HTTP routing and middleware
- In-memory data storage (JSON-serializable structures)
- Standard library: `net/http`, `context`, `encoding/json`, `sync`

**External APIs:**

- NETPLAY API: `https://ctazh5lrhe.execute-api.ap-southeast-3.amazonaws.com/dev/api`

## Project Structure

```
subscription-api/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── config/
│   └── config.go                # Configuration management
├── internal/
│   ├── handler/
│   │   └── subscription.go       # HTTP handler for subscription endpoints
│   ├── middleware/
│   │   └── logger.go            # Request logging middleware
│   ├── provider/
│   │   ├── provider.go          # Provider interface definitions
│   │   ├── netplay.go           # NETPLAY provider implementation
│   │   ├── disneplay.go         # DISNEPLAY provider implementation (extensibility demo)
│   │   ├── registry.go          # Provider registry for dynamic provider management
│   │   └── provider_test.go     # Provider tests
│   └── store/
│       ├── store.go             # In-memory activation state store
│       └── store_test.go        # Store tests
├── go.mod
├── go.sum
└── README.md
```

## Architecture & Design

### Provider Abstraction Pattern

The backend uses a **Provider interface** to abstract OTT-specific implementation details:

```go
type Provider interface {
    Subscribe(ctx context.Context, req SubscribeRequest) (*SubscribeResponse, error)
    Activate(ctx context.Context, activationToken string) (*ActivateResponse, error)
    GetSubscriptionStatus(ctx context.Context, activationToken string) (*StatusResponse, error)
    Info() ProviderInfo
}
```

**Benefits:**

- Easy to add new providers (e.g., DisneyPlay, HBO Max) by implementing this interface
- Provider-specific logic is isolated (different API contracts, headers, auth mechanisms)
- Request normalization happens transparently
- Main API contract remains stable regardless of provider changes

### Data Flow

```
1. External Platform
         ↓
2. POST /api/subscribe
         ↓
3. Hit NETPLAY /subscribe API (if NETPLAY provider)
         ↓
4. Generate activation token & local record
         ↓
5. Return SMS-style response with activation link
         ↓
6. Frontend opens activation link
         ↓
7. POST /api/activate with activation token
         ↓
8. Hit NETPLAY /activate API
         ↓
9. Update local activation state
         ↓
10. Return activation result to frontend
```

### Local Persistence Strategy

**Choice: In-Memory Store with Sync Map**

**Why:**

- Simple and fast for this MVP phase
- No external database dependencies during development
- Thread-safe using `sync.RWMutex`
- Easily upgradeable to file-based or database-backed storage

**Trade-offs:**

- Data is lost on server restart
- Not suitable for production (consider PostgreSQL/MongoDB for production)
- Single instance only (no horizontal scaling)

**How to evolve:**

- Create a `Store` interface instead of concrete `InMemoryStore`
- Implement `FileStore` for JSON file persistence
- Implement `DatabaseStore` for PostgreSQL/MongoDB
- Swap implementations in `main.go` without changing business logic

## Setup & Installation

### Prerequisites

- Go 1.22 or later
- macOS/Linux/Windows with shell access

### Environment Variables

Create a `.env` file or set these environment variables:

```bash
# Server configuration
PORT=8080                                               # HTTP server port
SMS_LINK=http://localhost:3000                         # Base URL for activation links (for SMS generation)

# NETPLAY API configuration
NETPLAY_BASE_URL=https://ctazh5lrhe.execute-api.ap-southeast-3.amazonaws.com/dev   # NETPLAY base URL
NETPLAY_API_KEY=ed828890-9eb3-4e8d-98e6-84f215728fe5                              # NETPLAY API key (if required)

# DISNEPLAY API configuration (for extensibility demo)
DISNEPLAY_BASE_URL=https://api.disneplay.example.com   # Placeholder for future provider
```

## Running the Backend

### 1. Install Dependencies

```bash
go mod download
go mod tidy
```

### 2. Run Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run specific package tests
go test ./internal/provider -v
go test ./internal/store -v
```

### 3. Start the Server

```bash
# Standard run
go run ./cmd/api/main.go

# With environment variables
export PORT=8080
export SMS_LINK=http://localhost:3000
go run ./cmd/api/main.go

# Or pass them inline
NETPLAY_API_KEY=your-key PORT=8080 go run ./cmd/api/main.go
```

The server will start on `http://localhost:8080`

### 4. Build for Production

```bash
go build -o subscription-api ./cmd/api
./subscription-api
```

## API Endpoints

### 1. Subscribe - `POST /api/subscribe`

Initiates a subscription request. Called by external purchase platform after user completes payment.

**Request:**

```json
{
  "userId": "user-123",
  "msisdn": "6281234567890",
  "provider": "NETPLAY",
  "plan": "PREMIUM_30D"
}
```

**Response (200 OK):**

```json
{
  "subscriptionRequestId": "SUBREQ-F52CBE2C",
  "activationToken": "2e81d51b-9b6a-4d62-ad74-6b0a7f6be448",
  "status": "pending_activation",
  "sms": {
    "message": "Your activation link: http://localhost:3000/activation/2e81d51b-9b6a-4d62-ad74-6b0a7f6be448",
    "link": "http://localhost:3000/activation/2e81d51b-9b6a-4d62-ad74-6b0a7f6be448"
  }
}
```

**Error Responses:**

- `400 Bad Request` - Invalid request body
- `404 Not Found` - Provider not found
- `502 Bad Gateway` - NETPLAY API error

---

### 2. Activate - `POST /api/activate`

Activates a subscription using the activation token. Called by frontend after user clicks activate.

**Request:**

```json
{
  "activationToken": "2e81d51b-9b6a-4d62-ad74-6b0a7f6be448"
}
```

**Response (200 OK):**

```json
{
  "provider": "NETPLAY",
  "userId": "user-123",
  "activationStatus": "success",
  "subscriptionStatus": "active",
  "plan": "PREMIUM_30D",
  "externalReferenceId": "EXT-8BCFA609",
  "activatedAt": "2026-05-17T16:29:33Z",
  "message": "Subscription activated successfully"
}
```

**Error Responses:**

- `400 Bad Request` - Invalid token, already activated, or token expired
- `404 Not Found` - Token not found
- `502 Bad Gateway` - NETPLAY API error

---

### 3. Subscription Status - `GET /api/subscription-status`

Checks the current status of a subscription.

**Query Parameters:**

- `activationToken` (required) - The activation token from subscribe response

**Response (200 OK):**

```json
{
  "subscriptionRequestId": "SUBREQ-F52CBE2C",
  "userId": "user-123",
  "provider": "NETPLAY",
  "plan": "PREMIUM_30D",
  "subscriptionStatus": "active",
  "activatedAt": "2026-05-17T16:29:33Z",
  "tokenExpiresAt": "2026-05-20T16:29:04Z",
  "externalReferenceId": "EXT-8BCFA609",
  "message": "Subscription is active"
}
```

**Error Responses:**

- `400 Bad Request` - Missing activationToken parameter
- `404 Not Found` - Token not found
- `502 Bad Gateway` - NETPLAY API error

---

### 4. List Providers - `GET /api/providers`

Lists available OTT providers.

**Response (200 OK):**

```json
{
  "providers": [
    {
      "name": "NETPLAY",
      "description": "Netplay Premium streaming subscription provider",
      "supportedPlans": ["PREMIUM_30D"]
    },
    {
      "name": "DISNEPLAY",
      "description": "Disneplay entertainment subscription provider",
      "supportedPlans": ["BASIC_MONTHLY", "PREMIUM_MONTHLY", "FAMILY_ANNUAL"]
    }
  ]
}
```

## Testing

### Unit Tests

The project includes comprehensive unit tests for:

1. **Store Tests** (`internal/store/store_test.go`)
   - Save and retrieval of activation records
   - Update operations
   - Error handling for missing records

2. **Provider Tests** (`internal/provider/provider_test.go`)
   - Provider info retrieval
   - Response normalization across different providers
   - Registry resolution
   - Context handling in async operations

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestInMemoryStore_SaveAndGet ./internal/store

# Verbose output
go test -v ./...
```

## Design Decisions & Trade-offs

### 1. In-Memory Store

**Decision:** Use in-memory map with sync.RWMutex instead of database

**Rationale:**

- Fast MVP development
- No external dependencies during development
- Good for prototyping and testing

**Trade-off:**

- Data lost on restart
- Not suitable for production
- Single-instance only

**Future Improvement:**

- Implement `Store` interface and swap to PostgreSQL
- Add persistent layer while keeping business logic unchanged

---

### 2. Provider Interface Abstraction

**Decision:** Define Provider interface early with Subscribe, Activate, GetStatus methods

**Rationale:**

- Different OTT services have different APIs and authentication
- Clear boundary between provider-specific and platform logic
- Easy to add new providers without modifying core code

**Trade-off:**

- More boilerplate than a flat structure
- Need to normalize responses across providers

**Benefit:**

- Aligns with requirements: "provider abstraction in mind"

---

### 3. Activation Token Management

**Decision:** Generate UUID activation tokens and store mappings locally

**Rationale:**

- Unique tokens prevent collisions
- Enables token expiry and validation
- Allows linking token → subscription → user locally

**Security Note:**

- Tokens should be transmitted over HTTPS only
- Consider shorter expiry in production (now: 7 days)
- Add rate limiting to prevent brute-force activation attempts

---

### 4. SMS Simulation

**Decision:** Return activation link in API response with SMS-style message

**Rationale:**

- No real SMS service needed for MVP
- Frontend can show the link in a modal/notification
- Easy to integrate with real SMS service later (Twilio, AWS SNS)

**Future Improvement:**

```go
// Could be extended to:
// - Integrate with Twilio for real SMS
// - Queue for async delivery
// - Track delivery status
```

---

### 5. Error Handling Strategy

**Decision:** Let upstream provider errors propagate with context

**Rationale:**

- Clear error messages for debugging
- Maintains error chain for logs
- Frontend gets actionable error info

**Example:**

```go
// netplay: upstream error 500: {"error": "Rate limited"}
// Shows provider context + actual error
```

---

## Known Limitations

1. **No Database Persistence**
   - Subscriptions are lost on server restart
   - Use in-memory store only for development/testing

2. **No Authentication/Authorization**
   - POST /api/subscribe is open (assumes external platform handles auth)
   - Consider adding API keys or OAuth for production

3. **No Rate Limiting**
   - Vulnerable to brute-force activation attempts
   - Consider adding middleware with token bucket algorithm

4. **Single Instance Only**
   - In-memory store doesn't share state across instances
   - Deploy multiple instances behind load balancer with shared database

5. **Hardcoded Activation Token Expiry**
   - Set to 7 days globally
   - Consider configurable per-provider in future

6. **Limited Error Tracking**
   - No structured logging
   - No distributed tracing
   - Add log aggregation (DataDog, Elastic) for production

7. **DISNEPLAY is Mock**
   - Disneplay provider is placeholder implementation
   - Actual integration would require real API details

## What Would Be Improved With More Time

### Priority 1 - Security & Operations

1. **Database Persistence**
   - Migrate from in-memory to PostgreSQL
   - Add transaction support for consistency
   - Implement migration system (golang-migrate)

2. **Authentication**
   - API key authentication for `/subscribe` endpoint
   - Rate limiting per API key
   - Request signing for webhook validation

3. **Structured Logging**
   - JSON logs with correlation IDs
   - Structured fields for provider/user/token
   - Log aggregation integration (ELK, Datadog)

### Priority 2 - Monitoring & Reliability

4. **Metrics & Observability**
   - Prometheus metrics (request latency, error rates by provider)
   - Distributed tracing (OpenTelemetry)
   - Health check endpoint (`GET /health`)

5. **Retry Logic**
   - Exponential backoff for provider API calls
   - Circuit breaker pattern for failing providers
   - Dead letter queue for failed activations

6. **Graceful Error Recovery**
   - Provider failover (e.g., try backup provider)
   - Async activation with webhook callbacks
   - Audit log for activation attempts

### Priority 3 - Feature Enhancement

7. **Advanced Token Management**
   - Token refresh mechanism
   - Configurable token expiry per provider
   - Token revocation support

8. **Testing Improvements**
   - Integration tests against mock NETPLAY API
   - Load testing for performance validation
   - Contract testing with provider endpoints

9. **Documentation**
   - OpenAPI/Swagger specification
   - Provider integration guide for onboarding
   - Deployment runbook for production setup

10. **DevOps**
    - Docker containerization
    - Kubernetes manifests
    - CI/CD pipeline (GitHub Actions)
    - Infrastructure as Code (Terraform)

## AI Usage Note

This implementation was developed with assistance from GitHub Copilot and Claude AI:

**Where AI was used:**

- Project structure and layout design
- HTTP handler implementation pattern
- Store synchronization mechanisms (sync.RWMutex)
- Error handling patterns
- Testing structure and assertions
- README documentation

**How it was verified:**

- All code was reviewed and understood before committing
- API contracts manually validated against NETPLAY spec
- Error flows manually tested
- Design decisions were made intentionally

**What was manual:**

- Architecture and provider abstraction design
- Understanding of requirements and constraints
- Integration logic and flow coordination
- Error handling strategy
- Trade-off analysis and documentation

## Contributing

To add a new provider:

1. Create new file: `internal/provider/newprovider.go`
2. Implement Provider interface:

   ```go
   type newProvider struct {
       baseURL string
       client  *http.Client
   }

   func (p *newProvider) Subscribe(ctx context.Context, req SubscribeRequest) (*SubscribeResponse, error) {
       // Implementation
   }

   func (p *newProvider) Activate(ctx context.Context, token string) (*ActivateResponse, error) {
       // Implementation
   }

   func (p *newProvider) GetSubscriptionStatus(ctx context.Context, token string) (*StatusResponse, error) {
       // Implementation
   }

   func (p *newProvider) Info() ProviderInfo {
       return ProviderInfo{...}
   }
   ```

3. Register in `internal/provider/registry.go`:
   ```go
   func NewRegistry(cfg *config.Config) *Registry {
       r := &Registry{providers: make(map[string]Provider)}
       r.Register(NewNetplayProvider(cfg))
       r.Register(NewDisneyplayProvider(cfg))
       r.Register(NewYourProvider(cfg))  // Add here
       return r
   }
   ```

## License

Confidential - INDICO Telkomsel

---

**Last Updated:** May 2026
**Backend Implementation:** Go 1.22 + Gin
**Status:** MVP Ready

### GET /api/providers

```bash
curl http://localhost:8080/api/providers
```

## Tambah Provider Baru

1. Buat file baru `internal/provider/myprovider.go`
2. Implement interface `Provider`:
   ```go
   type Provider interface {
       Subscribe(ctx context.Context, req SubscribeRequest) (*SubscribeResponse, error)
       Info() ProviderInfo
   }
   ```
3. Register di `registry.go`:
   ```go
   r.Register(NewMyProvider(cfg))
   ```
4. Tambah config jika perlu di `config/config.go`

Selesai. Tidak perlu ubah handler atau routing sama sekali.
