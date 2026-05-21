package provider

import (
	"context"
)

// SubscribeRequest is the unified request our API accepts.
type SubscribeRequest struct {
	UserID   string `json:"userId" binding:"required"`
	MSISDN   string `json:"msisdn" binding:"required"`
	Provider string `json:"provider" binding:"required"`
	Plan     string `json:"plan" binding:"required"`
}

// SubscribeResponse matches NETPLAY API response format
type SubscribeResponse struct {
	SubscriptionRequestID string `json:"subscriptionRequestId"`
	ActivationToken       string `json:"activationToken"`
	Status                string `json:"status"`
}

// ActivateRequest is passed to activate endpoint
type ActivateRequest struct {
	ActivationToken string `json:"activationToken" binding:"required"`
}

// ActivateResponse matches NETPLAY API response format
type ActivateResponse struct {
	Provider            string `json:"provider"`
	UserID              string `json:"userId"`
	ActivationStatus    string `json:"activationStatus"`
	SubscriptionStatus  string `json:"subscriptionStatus"`
	Plan                string `json:"plan"`
	ExternalReferenceID string `json:"externalReferenceId"`
	ActivatedAt         string `json:"activatedAt"`
	Message             string `json:"message"`
}

// StatusResponse matches NETPLAY API response format
type StatusResponse struct {
	SubscriptionRequestID string `json:"subscriptionRequestId"`
	UserID                string `json:"userId"`
	Provider              string `json:"provider"`
	Plan                  string `json:"plan"`
	SubscriptionStatus    string `json:"subscriptionStatus"`
	ActivatedAt           string `json:"activatedAt"`
	TokenExpiresAt        string `json:"tokenExpiresAt"`
	ExternalReferenceID   string `json:"externalReferenceId"`
	Message               string `json:"message"`
}

// ProviderInfo holds metadata about a provider shown in /providers endpoint.
type ProviderInfo struct {
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	SupportedPlan []string `json:"supportedPlans"`
}

// Provider is the interface every provider must implement.
// Adding a new provider = implement this interface, register in registry.go.
type Provider interface {
	Subscribe(ctx context.Context, req SubscribeRequest) (*SubscribeResponse, error)
	Activate(ctx context.Context, activationToken string) (*ActivateResponse, error)
	GetSubscriptionStatus(ctx context.Context, activationToken string) (*StatusResponse, error)
	Info() ProviderInfo
}
