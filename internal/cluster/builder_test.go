package cluster

import (
	"testing"
	"time"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/chatwoot"
)

type mockStore struct {
	messages map[int][]*chatwoot.NormalizedMessage
	timers   map[int]int64
}

func (m *mockStore) AddMessage(conversationID int, msg *chatwoot.NormalizedMessage) error {
	m.messages[conversationID] = append(m.messages[conversationID], msg)
	return nil
}

func (m *mockStore) GetMessages(conversationID int, windowSec int) ([]*chatwoot.NormalizedMessage, error) {
	return m.messages[conversationID], nil
}

func (m *mockStore) ClearBuffer(conversationID int) error {
	delete(m.messages, conversationID)
	return nil
}

func (m *mockStore) SetDebounceTimer(conversationID int, durationSec int) error {
	m.timers[conversationID] = time.Now().Unix() + int64(durationSec)
	return nil
}

func (m *mockStore) GetDebounceTimer(conversationID int) (int64, error) {
	return m.timers[conversationID], nil
}

func (m *mockStore) ClearDebounceTimer(conversationID int) error {
	delete(m.timers, conversationID)
	return nil
}

func (m *mockStore) GetActiveConversations() ([]int, error) {
	convs := make([]int, 0, len(m.timers))
	for id := range m.timers {
		convs = append(convs, id)
	}
	return convs, nil
}

func TestBuilder_BuildCluster(t *testing.T) {
	store := &mockStore{
		messages: make(map[int][]*chatwoot.NormalizedMessage),
		timers:   make(map[int]int64),
	}

	builder := NewBuilder(store, BuilderConfig{
		GroupingWindowSec: 180,
		MaxTextConcatSize: 8000,
	})

	email := "test@example.com"
	msg1 := &chatwoot.NormalizedMessage{
		EventID:        "chatwoot:2:39:905",
		AccountID:      2,
		ConversationID: 39,
		MessageID:      905,
		Content:        "First message",
		CreatedAt:      time.Now().Unix() - 100,
		Sender: chatwoot.SenderInfo{
			ID:   23,
			Name: "Test User",
			Email: &email,
			Lang: "uk",
		},
	}

	msg2 := &chatwoot.NormalizedMessage{
		EventID:        "chatwoot:2:39:914",
		AccountID:      2,
		ConversationID: 39,
		MessageID:      914,
		Content:        "Second message",
		CreatedAt:      time.Now().Unix(),
		Sender: chatwoot.SenderInfo{
			ID:   23,
			Name: "Test User",
			Email: &email,
			Lang: "uk",
		},
	}

	store.messages[39] = []*chatwoot.NormalizedMessage{msg1, msg2}

	cluster, err := builder.BuildCluster(39, 2)
	if err != nil {
		t.Fatalf("BuildCluster failed: %v", err)
	}

	if cluster.ClusterID == "" {
		t.Error("ClusterID should not be empty")
	}

	if len(cluster.Messages) != 2 {
		t.Errorf("Expected 2 messages, got %d", len(cluster.Messages))
	}

	if cluster.TextConcat != "First message\nSecond message" {
		t.Errorf("Unexpected text_concat: %s", cluster.TextConcat)
	}
}

