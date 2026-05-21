package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/yourname/subscription-api/config"
)

type disneyplayProvider struct {
	baseURL string
	client  *http.Client
}

func NewDisneyplayProvider(cfg *config.Config) Provider {
	return &disneyplayProvider{
		baseURL: cfg.DisneyBaseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// disneyplaySubscribePayload — struktur payload Disneplay berbeda dari Netplay.
type disneyplaySubscribePayload struct {
	CustomerID  string `json:"customer_id"`
	PhoneNumber string `json:"phone_number"`
	PackageCode string `json:"package_code"`
}

// disneyplaySubscribeResponse
type disneyplaySubscribeResponse struct {
	OrderID string `json:"order_id"`
	Code    int    `json:"code"`
	Desc    string `json:"desc"`
}

func (p *disneyplayProvider) Subscribe(ctx context.Context, req SubscribeRequest) (*SubscribeResponse, error) {
	// Map unified request → Disneplay-specific payload
	payload := disneyplaySubscribePayload{
		CustomerID:  req.UserID,
		PhoneNumber: req.MSISDN,
		PackageCode: req.Plan,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("disneplay: marshal payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v1/subscriptions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("disneplay: create request: %w", err)
	}

	// Disneplay-specific headers (berbeda dari Netplay)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Api-Version", "2024-01")
	httpReq.Header.Set("Idempotency-Key", uuid.New().String())

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("disneplay: send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("disneplay: read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("disneplay: upstream error %d: %s", resp.StatusCode, string(respBody))
	}

	var disneyResp disneyplaySubscribeResponse
	if err := json.Unmarshal(respBody, &disneyResp); err != nil {
		return nil, fmt.Errorf("disneplay: parse response: %w", err)
	}

	// Normalize to standard format
	return &SubscribeResponse{
		SubscriptionRequestID: disneyResp.OrderID,
		ActivationToken:       uuid.New().String(), // Generate a token for Disneplay too
		Status:                "pending_activation",
	}, nil
}

func (p *disneyplayProvider) Activate(ctx context.Context, activationToken string) (*ActivateResponse, error) {
	// Placeholder implementation for Disneplay activation
	return &ActivateResponse{
		Provider:            "DISNEPLAY",
		ActivationStatus:    "success",
		SubscriptionStatus:  "active",
		Message:             "Subscription activated successfully",
		ExternalReferenceID: "EXT-" + activationToken[:8],
		ActivatedAt:         time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (p *disneyplayProvider) GetSubscriptionStatus(ctx context.Context, activationToken string) (*StatusResponse, error) {
	// Placeholder implementation for Disneplay status
	return &StatusResponse{
		SubscriptionStatus:  "active",
		Message:             "Subscription is active",
		ExternalReferenceID: "EXT-" + activationToken[:8],
		ActivatedAt:         time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (p *disneyplayProvider) Info() ProviderInfo {
	return ProviderInfo{
		Name:          "DISNEPLAY",
		Description:   "Disneplay entertainment subscription provider",
		SupportedPlan: []string{"BASIC_MONTHLY", "PREMIUM_MONTHLY", "FAMILY_ANNUAL"},
	}
}
