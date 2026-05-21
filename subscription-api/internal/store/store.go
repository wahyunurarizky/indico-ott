package store

import (
	"fmt"
	"sync"
	"time"
)

// ActivationRecord menyimpan state aktivasi lokal
type ActivationRecord struct {
	SubscriptionRequestID string    `json:"subscriptionRequestId"`
	ActivationToken       string    `json:"activationToken"`      // external 6-char code
	ProviderToken         string    `json:"providerToken,omitempty"` // internal provider token
	UserID                string    `json:"userId"`
	MSISDN                string    `json:"msisdn"`
	Provider              string    `json:"provider"`
	Plan                  string    `json:"plan"`
	Status                string    `json:"status"` // pending_activation, active, failed
	ExternalReferenceID   string    `json:"externalReferenceId,omitempty"`
	ActivatedAt           *time.Time `json:"activatedAt,omitempty"`
	TokenExpiresAt        *time.Time `json:"tokenExpiresAt,omitempty"`
	CreatedAt             time.Time `json:"createdAt"`
	Message               string    `json:"message,omitempty"`
}

// InMemoryStore menyimpan activation records dalam memory
type InMemoryStore struct {
	mu      sync.RWMutex
	records map[string]*ActivationRecord // key: external activationToken
	byReqID map[string]*ActivationRecord // key: subscriptionRequestID
}

// NewInMemoryStore creates a new in-memory store
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		records: make(map[string]*ActivationRecord),
		byReqID: make(map[string]*ActivationRecord),
	}
}

// Save menyimpan activation record
func (s *InMemoryStore) Save(record *ActivationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if record.ActivationToken == "" {
		return fmt.Errorf("activation token is required")
	}

	if record.ProviderToken == "" {
		return fmt.Errorf("provider token is required")
	}

	if _, exists := s.records[record.ActivationToken]; exists {
		return fmt.Errorf("activation token already exists")
	}

	s.records[record.ActivationToken] = record
	s.byReqID[record.SubscriptionRequestID] = record
	return nil
}

// GetByToken mengambil record berdasarkan activation token
func (s *InMemoryStore) GetByToken(token string) (*ActivationRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	record, ok := s.records[token]
	if !ok {
		return nil, fmt.Errorf("activation token not found")
	}

	return record, nil
}

// ExistsByToken memeriksa apakah activation token sudah ada
func (s *InMemoryStore) ExistsByToken(token string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.records[token]
	return exists
}

// GetBySubscriptionID mengambil record berdasarkan subscription request ID
func (s *InMemoryStore) GetBySubscriptionID(reqID string) (*ActivationRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	record, ok := s.byReqID[reqID]
	if !ok {
		return nil, fmt.Errorf("subscription request not found")
	}

	return record, nil
}

// Update mengupdate activation record
func (s *InMemoryStore) Update(record *ActivationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.records[record.ActivationToken]; !ok {
		return fmt.Errorf("activation token not found")
	}

	s.records[record.ActivationToken] = record
	s.byReqID[record.SubscriptionRequestID] = record
	return nil
}
