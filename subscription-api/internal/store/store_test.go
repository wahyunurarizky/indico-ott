package store

import (
	"testing"
	"time"
)

func TestInMemoryStore_SaveAndGet(t *testing.T) {
	store := NewInMemoryStore()

	record := &ActivationRecord{
		SubscriptionRequestID: "SUBREQ-001",
		ActivationToken:       "token-001",
	ProviderToken:         "provider-token-001",
	UserID:                "user-123",
		CreatedAt:             time.Now(),
	}

	// Test Save
	err := store.Save(record)
	if err != nil {
		t.Errorf("Save failed: %v", err)
	}

	// Test GetByToken
	retrieved, err := store.GetByToken("token-001")
	if err != nil {
		t.Errorf("GetByToken failed: %v", err)
	}

	if retrieved.UserID != "user-123" {
		t.Errorf("Expected UserID 'user-123', got '%s'", retrieved.UserID)
	}
}

func TestInMemoryStore_GetBySubscriptionID(t *testing.T) {
	store := NewInMemoryStore()

	record := &ActivationRecord{
		SubscriptionRequestID: "SUBREQ-002",
		ActivationToken:       "token-002",
		ProviderToken:         "provider-token-002",
		UserID:                "user-456",
		MSISDN:                "6289876543210",
		Provider:              "NETPLAY",
		Plan:                  "PREMIUM_30D",
		Status:                "pending_activation",
		CreatedAt:             time.Now(),
	}

	store.Save(record)

	retrieved, err := store.GetBySubscriptionID("SUBREQ-002")
	if err != nil {
		t.Errorf("GetBySubscriptionID failed: %v", err)
	}

	if retrieved.ActivationToken != "token-002" {
		t.Errorf("Expected ActivationToken 'token-002', got '%s'", retrieved.ActivationToken)
	}
}

func TestInMemoryStore_Update(t *testing.T) {
	store := NewInMemoryStore()

	record := &ActivationRecord{
		SubscriptionRequestID: "SUBREQ-003",
		ActivationToken:       "token-003",
		ProviderToken:         "provider-token-003",
		UserID:                "user-789",
		Status:                "pending_activation",
		CreatedAt:             time.Now(),
	}

	store.Save(record)

	// Update record
	record.Status = "active"
	now := time.Now()
	record.ActivatedAt = &now
	err := store.Update(record)
	if err != nil {
		t.Errorf("Update failed: %v", err)
	}

	// Verify update
	updated, _ := store.GetByToken("token-003")
	if updated.Status != "active" {
		t.Errorf("Expected Status 'active', got '%s'", updated.Status)
	}
}

func TestInMemoryStore_NotFound(t *testing.T) {
	store := NewInMemoryStore()

	_, err := store.GetByToken("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent token")
	}
}
