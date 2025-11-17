package cluster

import "github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/chatwoot"

type ClusteredConversation struct {
	ClusterID     string                    `json:"cluster_id"`
	AccountID     int                       `json:"account_id"`
	ConversationID int                      `json:"conversation_id"`
	FirstAt       int64                     `json:"first_at"`
	LastAt        int64                     `json:"last_at"`
	Messages      []MessageInCluster        `json:"messages"`
	TextConcat    string                    `json:"text_concat"`
	LangGuessed   string                    `json:"lang_guessed"`
	Sender        chatwoot.SenderInfo       `json:"sender"`
}

type MessageInCluster struct {
	MessageID  int    `json:"message_id"`
	Content    string `json:"content"`
	CreatedAt  int64  `json:"created_at"`
}

type ClusterStore interface {
	AddMessage(conversationID int, msg *chatwoot.NormalizedMessage) error
	GetMessages(conversationID int, windowSec int) ([]*chatwoot.NormalizedMessage, error)
	ClearBuffer(conversationID int) error
	SetDebounceTimer(conversationID int, durationSec int) error
	GetDebounceTimer(conversationID int) (int64, error)
	ClearDebounceTimer(conversationID int) error
	GetActiveConversations() ([]int, error)
}

