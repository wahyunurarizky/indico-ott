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

type netplayProvider struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewNetplayProvider(cfg *config.Config) Provider {
	return &netplayProvider{
		baseURL: cfg.NetplayBaseURL,
		apiKey:  cfg.NetplayAPIKey,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// netplaySubscribeRequest matches NETPLAY API spec
type netplaySubscribeRequest struct {
	UserID   string `json:"userId"`
	MSISDN   string `json:"msisdn"`
	Provider string `json:"provider"`
	Plan     string `json:"plan"`
}

// netplaySubscribeResponse matches NETPLAY API response
type netplaySubscribeResponse struct {
	SubscriptionRequestID string `json:"subscriptionRequestId"`
	ActivationToken       string `json:"activationToken"`
	Status                string `json:"status"`
}

// netplayActivateRequest matches NETPLAY API spec
type netplayActivateRequest struct {
	ActivationToken string `json:"activationToken"`
}

// netplayActivateResponse matches NETPLAY API response
type netplayActivateResponse struct {
	Provider            string `json:"provider"`
	UserID              string `json:"userId"`
	ActivationStatus    string `json:"activationStatus"`
	SubscriptionStatus  string `json:"subscriptionStatus"`
	Plan                string `json:"plan"`
	ExternalReferenceID string `json:"externalReferenceId"`
	ActivatedAt         string `json:"activatedAt"`
	Message             string `json:"message"`
}

// netplayStatusResponse matches NETPLAY API response
type netplayStatusResponse struct {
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

func (p *netplayProvider) Subscribe(ctx context.Context, req SubscribeRequest) (*SubscribeResponse, error) {
	payload := netplaySubscribeRequest{
		UserID:   req.UserID,
		MSISDN:   req.MSISDN,
		Provider: req.Provider,
		Plan:     req.Plan,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("netplay: marshal payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/api/subscribe", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("netplay: create request: %w", err)
	}

	// Netplay-specific headers per API spec
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Idempotency-Key", uuid.New().String())

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("netplay: send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("netplay: read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("netplay: upstream error %d: %s", resp.StatusCode, string(respBody))
	}

	var netplayResp netplaySubscribeResponse
	if err := json.Unmarshal(respBody, &netplayResp); err != nil {
		return nil, fmt.Errorf("netplay: parse response: %w", err)
	}

	return &SubscribeResponse{
		SubscriptionRequestID: netplayResp.SubscriptionRequestID,
		ActivationToken:       netplayResp.ActivationToken,
		Status:                netplayResp.Status,
	}, nil
}

func (p *netplayProvider) Activate(ctx context.Context, activationToken string) (*ActivateResponse, error) {
	payload := netplayActivateRequest{
		ActivationToken: activationToken,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("netplay: marshal activate payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/api/activate", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("netplay: create activate request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("netplay: send activate request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("netplay: read activate response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("netplay: activate error %d: %s", resp.StatusCode, string(respBody))
	}

	var netplayResp netplayActivateResponse
	if err := json.Unmarshal(respBody, &netplayResp); err != nil {
		return nil, fmt.Errorf("netplay: parse activate response: %w", err)
	}

	return &ActivateResponse{
		Provider:            netplayResp.Provider,
		UserID:              netplayResp.UserID,
		ActivationStatus:    netplayResp.ActivationStatus,
		SubscriptionStatus:  netplayResp.SubscriptionStatus,
		Plan:                netplayResp.Plan,
		ExternalReferenceID: netplayResp.ExternalReferenceID,
		ActivatedAt:         netplayResp.ActivatedAt,
		Message:             netplayResp.Message,
	}, nil
}

func (p *netplayProvider) GetSubscriptionStatus(ctx context.Context, activationToken string) (*StatusResponse, error) {
	url := fmt.Sprintf("%s/api/subscription-status?activationToken=%s", p.baseURL, activationToken)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("netplay: create status request: %w", err)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("netplay: send status request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("netplay: read status response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("netplay: status error %d: %s", resp.StatusCode, string(respBody))
	}

	var netplayResp netplayStatusResponse
	if err := json.Unmarshal(respBody, &netplayResp); err != nil {
		return nil, fmt.Errorf("netplay: parse status response: %w", err)
	}

	return &StatusResponse{
		SubscriptionRequestID: netplayResp.SubscriptionRequestID,
		UserID:                netplayResp.UserID,
		Provider:              netplayResp.Provider,
		Plan:                  netplayResp.Plan,
		SubscriptionStatus:    netplayResp.SubscriptionStatus,
		ActivatedAt:           netplayResp.ActivatedAt,
		TokenExpiresAt:        netplayResp.TokenExpiresAt,
		ExternalReferenceID:   netplayResp.ExternalReferenceID,
		Message:               netplayResp.Message,
	}, nil
}

func (p *netplayProvider) Info() ProviderInfo {
	return ProviderInfo{
		Name:          "NETPLAY",
		Description:   "Netplay Premium streaming subscription provider",
		SupportedPlan: []string{"PREMIUM_30D"},
	}
}
