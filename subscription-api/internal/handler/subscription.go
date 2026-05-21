package handler

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourname/subscription-api/internal/provider"
	"github.com/yourname/subscription-api/internal/store"
)

type SubscriptionHandler struct {
	registry *provider.Registry
	store    *store.InMemoryStore
	smsLink  string // Base URL for activation link (e.g., http://localhost:3000)
}

func NewSubscriptionHandler(registry *provider.Registry, store *store.InMemoryStore, smsLink string) *SubscriptionHandler {
	return &SubscriptionHandler{
		registry: registry,
		store:    store,
		smsLink:  smsLink,
	}
}

// Subscribe godoc
// POST /api/subscribe
func (h *SubscriptionHandler) Subscribe(c *gin.Context) {
	var req provider.SubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate provider exists
	p, err := h.registry.Get(req.Provider)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call provider's Subscribe API
	result, err := p.Subscribe(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	// Generate external 6-char activation code
	externalToken := generateActivationCode(6)
	for h.store.ExistsByToken(externalToken) {
		externalToken = generateActivationCode(6)
	}

	// Store activation record locally, keeping provider token internal
	record := &store.ActivationRecord{
		SubscriptionRequestID: result.SubscriptionRequestID,
		ActivationToken:       externalToken,
		ProviderToken:         result.ActivationToken,
		UserID:                req.UserID,
		MSISDN:                req.MSISDN,
		Provider:              req.Provider,
		Plan:                  req.Plan,
		Status:                result.Status,
		CreatedAt:             time.Now(),
		TokenExpiresAt:        ptrTime(time.Now().Add(7 * 24 * time.Hour)), // 7 days expiry
		Message:               fmt.Sprintf("Subscription request created successfully"),
	}

	if err := h.store.Save(record); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save subscription"})
		return
	}

	// Generate activation link with external 6-char token
	activationLink := fmt.Sprintf("%s/activation/%s", h.smsLink, externalToken)

	// Return response with SMS-style message and activation link
	c.JSON(http.StatusOK, gin.H{
		"subscriptionRequestId": result.SubscriptionRequestID,
		"activationToken":       externalToken,
		"status":                result.Status,
		"sms": gin.H{
			"message": fmt.Sprintf("Your activation link: %s", activationLink),
			"link":    activationLink,
		},
	})
}

// Activate godoc
// POST /api/activate
func (h *SubscriptionHandler) Activate(c *gin.Context) {
	var req provider.ActivateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get activation record from store
	record, err := h.store.GetByToken(req.ActivationToken)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Activation token not found"})
		return
	}

	// Check if token already used
	if record.Status == "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Subscription already activated"})
		return
	}

	// Check if token expired
	if record.TokenExpiresAt != nil && time.Now().After(*record.TokenExpiresAt) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Activation token expired"})
		return
	}

	// Get provider
	p, err := h.registry.Get(record.Provider)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call provider's Activate API using the internal provider token
	result, err := p.Activate(c.Request.Context(), record.ProviderToken)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("Activation failed: %v", err)})
		return
	}

	// Update local record status
	now := time.Now()
	record.Status = "active"
	record.ActivatedAt = &now
	record.ExternalReferenceID = result.ExternalReferenceID
	record.Message = result.Message

	if err := h.store.Update(record); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update subscription"})
		return
	}

	// Return activation response
	c.JSON(http.StatusOK, result)
}

// GetSubscriptionStatus godoc
// GET /api/subscription-status
func (h *SubscriptionHandler) GetSubscriptionStatus(c *gin.Context) {
	activationToken := c.Query("activationToken")
	if activationToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "activationToken query parameter required"})
		return
	}

	// Get activation record from store
	record, err := h.store.GetByToken(activationToken)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found"})
		return
	}

	// Get provider
	p, err := h.registry.Get(record.Provider)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call provider's status API using the internal provider token
	result, err := p.GetSubscriptionStatus(c.Request.Context(), record.ProviderToken)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("Status check failed: %v", err)})
		return
	}

	// Enrich with local data
	result.SubscriptionRequestID = record.SubscriptionRequestID
	result.UserID = record.UserID
	result.Provider = record.Provider
	result.Plan = record.Plan

	c.JSON(http.StatusOK, result)
}

// GetProviders godoc
// GET /api/providers
func (h *SubscriptionHandler) GetProviders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"providers": h.registry.All(),
	})
}

// Helper function
func ptrTime(t time.Time) *time.Time {
	return &t
}

func generateActivationCode(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			b[i] = charset[0]
			continue
		}
		b[i] = charset[num.Int64()]
	}
	return string(b)
}
