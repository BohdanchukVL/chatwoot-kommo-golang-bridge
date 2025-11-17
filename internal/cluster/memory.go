package cluster

import (
	"sync"
	"time"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/chatwoot"
)

type MemoryStore struct {
	mu          sync.RWMutex
	buffers     map[int][]*chatwoot.NormalizedMessage
	debounceTimers map[int]int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		buffers:        make(map[int][]*chatwoot.NormalizedMessage),
		debounceTimers: make(map[int]int64),
	}
}

func (s *MemoryStore) AddMessage(conversationID int, msg *chatwoot.NormalizedMessage) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.buffers[conversationID] = append(s.buffers[conversationID], msg)
	return nil
}

func (s *MemoryStore) GetMessages(conversationID int, windowSec int) ([]*chatwoot.NormalizedMessage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	messages, exists := s.buffers[conversationID]
	if !exists {
		return nil, nil
	}

	now := time.Now().Unix()
	cutoff := now - int64(windowSec)

	filtered := make([]*chatwoot.NormalizedMessage, 0)
	for _, msg := range messages {
		if msg.CreatedAt >= cutoff {
			filtered = append(filtered, msg)
		}
	}

	return filtered, nil
}

func (s *MemoryStore) ClearBuffer(conversationID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.buffers, conversationID)
	return nil
}

func (s *MemoryStore) SetDebounceTimer(conversationID int, durationSec int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	expiresAt := time.Now().Unix() + int64(durationSec)
	s.debounceTimers[conversationID] = expiresAt
	return nil
}

func (s *MemoryStore) GetDebounceTimer(conversationID int) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	expiresAt, exists := s.debounceTimers[conversationID]
	if !exists {
		return 0, nil
	}

	return expiresAt, nil
}

func (s *MemoryStore) ClearDebounceTimer(conversationID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.debounceTimers, conversationID)
	return nil
}

func (s *MemoryStore) GetActiveConversations() ([]int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	conversations := make([]int, 0, len(s.debounceTimers))
	for convID := range s.debounceTimers {
		conversations = append(conversations, convID)
	}
	return conversations, nil
}

