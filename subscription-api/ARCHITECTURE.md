# Architecture & Design Decisions

## Overview

This document describes the architectural choices and key design decisions made for the INDICO OTT Integration Service backend.

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Client Layer                             │
│          (Frontend React App / External Platform)           │
└────────────────────────┬────────────────────────────────────┘
                         │ HTTP/REST
                         ▼
┌─────────────────────────────────────────────────────────────┐
│              HTTP Handler & Router (Gin)                    │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │Subscribe │  │ Activate │  │  Status  │  │Providers │   │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └──────────┘   │
└───────┼─────────────┼─────────────┼──────────────────────────┘
        │             │             │
        ▼             ▼             ▼
┌─────────────────────────────────────────────────────────────┐
│              Provider Abstraction Layer                      │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              Provider Registry                       │  │
│  └──────┬──────────────────────────┬──────────────────┬─┘  │
│         │                          │                  │    │
│    ┌────▼─────┐          ┌────────▼────┐        ┌────▼──┐ │
│    │  NETPLAY │          │  DISNEPLAY  │        │Future │ │
│    │ Provider │          │  Provider   │        │ OTT   │ │
│    └─────┬────┘          └─────┬──────┘        └───┬───┘ │
└─────────┼────────────────────────┼──────────────────┼─────┘
          │                        │                  │
          ▼                        ▼                  ▼
     [NETPLAY API]           [DISNEPLAY API]   [Future APIs]
```

## Key Design Patterns

### 1. Provider Interface Pattern

**Purpose:** Abstract provider-specific implementation details behind a unified interface.

**Implementation:**

```go
type Provider interface {
    Subscribe(ctx context.Context, req SubscribeRequest) (*SubscribeResponse, error)
    Activate(ctx context.Context, activationToken string) (*ActivateResponse, error)
    GetSubscriptionStatus(ctx context.Context, activationToken string) (*StatusResponse, error)
    Info() ProviderInfo
}
```

**Benefits:**

- Each provider implements independently
- Provider-specific logic remains isolated
- Easy to add/remove providers
- Testing is simpler (mock providers)

**Example Flow:**

```
Client Request
    ↓
Handler validates request
    ↓
Get Provider from Registry
    ↓
Provider normalizes to its API format
    ↓
Call upstream provider API
    ↓
Provider normalizes response back
    ↓
Return unified response to client
```

### 2. Registry Pattern

**Purpose:** Centralize provider instance management and discovery.

```go
type Registry struct {
    providers map[string]Provider
}

func (r *Registry) Get(name string) (Provider, error)
func (r *Registry) All() []ProviderInfo
```

**Benefits:**

- Single source of truth for available providers
- Providers registered once in `NewRegistry()`
- Dynamic provider lookup by name
- Easy to mock for testing

### 3. Local Store Pattern

**Purpose:** Manage subscription and activation state locally without external database.

```go
type InMemoryStore struct {
    mu      sync.RWMutex
    records map[string]*ActivationRecord     // key: activationToken
    byReqID map[string]*ActivationRecord     // key: subscriptionRequestID
}
```

**Features:**

- Thread-safe with `sync.RWMutex`
- Dual indexing (token-based and request-based lookups)
- No external dependencies
- Easily upgradeable to persistent storage

**Trade-offs:**

- ✅ Fast development
- ❌ Data lost on restart
- ❌ Single instance only

### 4. Context-Aware API Calls

**Purpose:** Propagate request context through all layers for proper cancellation and timeout handling.

```go
func (p *netplayProvider) Subscribe(ctx context.Context, req SubscribeRequest) (*SubscribeResponse, error) {
    httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, ...)
    // Request respects client timeout and cancellation signals
}
```

**Benefits:**

- Prevents resource leaks
- Respects client-side timeouts
- Clean shutdown support
- Better observability

## Data Flow: Subscribe → Activate → Status

### Phase 1: Subscribe

```
External Platform
      │
      ▼
POST /api/subscribe
{userId, msisdn, provider, plan}
      │
      ▼
Handler validates input
      │
      ▼
Get Provider from Registry
      │
      ▼
Provider.Subscribe(ctx, request)
      │
      ├─→ Hit NETPLAY /api/subscribe
      ├─→ Map request to provider format
      ├─→ Set idempotency key (UUID)
      ├─→ Parse response
      └─→ Normalize to standard format
      │
      ▼
Create ActivationRecord locally
      │
      ▼
Generate activation link
      │
      ▼
Return with SMS-style message
```

**Local State After Subscribe:**

```json
{
  "subscriptionRequestId": "SUBREQ-xxx",
  "activationToken": "uuid-xxx",
  "userId": "user-123",
  "msisdn": "628...",
  "provider": "NETPLAY",
  "status": "pending_activation",
  "createdAt": "2026-05-22T...",
  "expiresAt": "2026-05-29T..."
}
```

---

### Phase 2: Activate

```
Frontend (user clicks activate button)
      │
      ▼
POST /api/activate
{activationToken}
      │
      ▼
Handler validates input
      │
      ▼
Lookup token in local store
      │
      ├─→ Check if already activated → Error
      ├─→ Check if expired → Error
      └─→ Continue
      │
      ▼
Get Provider from Registry
      │
      ▼
Provider.Activate(ctx, token)
      │
      ├─→ Hit NETPLAY /api/activate
      ├─→ Provider-specific auth (if needed)
      ├─→ Parse response
      └─→ Normalize to standard format
      │
      ▼
Update local ActivationRecord
      │
      ▼
Return activation result
```

**Local State After Activate:**

```json
{
  "...same as before...",
  "status": "active",
  "activatedAt": "2026-05-22T16:29:33Z",
  "externalReferenceId": "EXT-8BCFA609"
}
```

---

### Phase 3: Status Check

```
Frontend (show current status)
      │
      ▼
GET /api/subscription-status?activationToken=xxx
      │
      ▼
Handler validates input
      │
      ▼
Lookup token in local store
      │
      ├─→ Token not found → Error 404
      └─→ Continue
      │
      ▼
Get Provider from Registry
      │
      ▼
Provider.GetSubscriptionStatus(ctx, token)
      │
      ├─→ Hit NETPLAY /api/subscription-status
      ├─→ Parse response
      └─→ Normalize to standard format
      │
      ▼
Enrich with local data
      │
      ▼
Return combined status
```

## Error Handling Strategy

### Error Propagation

Errors flow with context to help debugging:

```
User Error (400)
│
├─ Missing field: "userId is required"
├─ Invalid provider: "provider 'FOO' not found"
└─ Token validation: "activation token already activated"
      │
      └─→ Client sees clear message

Provider Error (502)
│
├─ netplay: upstream error 500: {"error": "Rate limited"}
├─ Includes provider context + raw error
└─→ Client can retry or escalate

System Error (500)
│
├─ Failed to save subscription
├─ Failed to update subscription
└─→ Client should retry

```

### Graceful Degradation

For production, consider:

- Provider failover (if provider A fails, try provider B)
- Exponential backoff with jitter
- Circuit breaker pattern
- Dead letter queue for failed requests

## Security Considerations

### Current Implementation (MVP)

**What's included:**

- Request validation (required fields)
- Context timeouts (10 seconds per provider)
- No sensitive data in logs (by default)
- Idempotency keys for NETPLAY API

**What's missing (for production):**

- Authentication/Authorization on `/subscribe`
- Rate limiting per API key
- HTTPS enforcement (app-level)
- Input sanitization (SQL injection, etc.)
- CORS policy (currently wildcard)
- Activation token strength validation

### Recommended Production Hardening

1. **API Authentication**

   ```go
   // Require API key
   r.Use(authMiddleware())
   api.POST("/subscribe", checkAPIKey, subscriptionHandler.Subscribe)
   ```

2. **Rate Limiting**

   ```go
   // Per-IP rate limiter
   r.Use(rateLimitMiddleware(100 * time.Minute)) // 100 req/min
   ```

3. **HTTPS**
   ```go
   r.RunTLS(":8080", "cert.pem", "key.pem")
   ```

## Database Migration Path

### Current: In-Memory Store

```go
// Works for MVP
store := store.NewInMemoryStore()
```

### Step 1: Store Interface

```go
type Store interface {
    Save(record *ActivationRecord) error
    GetByToken(token string) (*ActivationRecord, error)
    GetBySubscriptionID(reqID string) (*ActivationRecord, error)
    Update(record *ActivationRecord) error
}
```

### Step 2: Add PostgreSQL Implementation

```go
type PostgresStore struct {
    db *sql.DB
}

func (s *PostgresStore) Save(record *ActivationRecord) error {
    // SQL INSERT
}
```

### Step 3: Swap Implementation

```go
// main.go - just change this line
// store := store.NewInMemoryStore()
store := store.NewPostgresStore(dbConn)
```

**Benefits:**

- No other code changes needed
- Backward compatible
- Can test both implementations

## Testing Strategy

### Unit Tests

**What's tested:**

1. **Store Tests** (`store_test.go`)
   - CRUD operations
   - Token expiry logic
   - Concurrent access

2. **Provider Tests** (`provider_test.go`)
   - Response normalization
   - Registry resolution
   - Context propagation

### Integration Tests (Future)

```go
// Test full flow
func TestSubscribeActivateFlow(t *testing.T) {
    // 1. POST /subscribe
    // 2. Parse activation link
    // 3. POST /activate
    // 4. GET /subscription-status
    // 5. Verify all states
}
```

### Load Testing (Future)

```go
// Test concurrent activations
func BenchmarkActivate(b *testing.B) {
    for i := 0; i < b.N; i++ {
        handler.Activate(ctx, token)
    }
}
```

## Performance Considerations

### Current Optimizations

- In-memory lookups: O(1)
- Thread-safe with RWMutex (readers don't block each other)
- HTTP client reuse (single client instance per provider)
- Request timeouts (10s to prevent hanging)

### Potential Bottlenecks

1. **Provider API latency**
   - Mitigation: Async activation with webhooks
   - Add caching for status queries

2. **Single instance**
   - Mitigation: Horizontal scaling with load balancer + shared DB
   - Add Redis for distributed cache

3. **Memory growth**
   - Mitigation: Periodic cleanup of expired tokens
   - Migrate to persistent store

## Monitoring & Observability

### Current Logging

```go
log.Printf("Server running on :%s", cfg.Port)
log.Printf("netplay: upstream error %d: %s", statusCode, body)
```

### Future Improvements

1. **Structured Logging**

   ```go
   log.WithFields(map[string]interface{}{
       "provider": "NETPLAY",
       "token": token,
       "duration": latency,
   }).Info("Activation completed")
   ```

2. **Metrics**

   ```
   subscription_requests_total{provider="NETPLAY"} 150
   subscription_errors_total{provider="NETPLAY",error="timeout"} 5
   subscription_duration_seconds{provider="NETPLAY",quantile="0.95"} 0.25
   ```

3. **Tracing**
   - Add OpenTelemetry for distributed tracing
   - Track request IDs across provider calls

## Conclusion

This architecture prioritizes:

1. **Simplicity** - Easy to understand and extend
2. **Flexibility** - Provider abstraction for multi-partner support
3. **Testability** - Clear separation of concerns
4. **Pragmatism** - In-memory store for MVP, upgradeable to persistent storage

The design aligns with the assignment requirements for "provider abstraction in mind" while keeping implementation pragmatic within the 8-hour timeframe.

---

**Document Version:** 1.0  
**Last Updated:** May 2026  
**Status:** Approved for MVP Release
