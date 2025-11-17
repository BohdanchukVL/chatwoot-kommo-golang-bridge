package cluster

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/chatwoot"
)

type Builder struct {
	store ClusterStore
	cfg   BuilderConfig
}

type BuilderConfig struct {
	GroupingWindowSec int
	MaxTextConcatSize int
}

func NewBuilder(store ClusterStore, cfg BuilderConfig) *Builder {
	return &Builder{
		store: store,
		cfg:   cfg,
	}
}

func (b *Builder) AddMessage(msg *chatwoot.NormalizedMessage) error {
	return b.store.AddMessage(msg.ConversationID, msg)
}

func (b *Builder) BuildCluster(conversationID int, accountID int) (*ClusteredConversation, error) {
	messages, err := b.store.GetMessages(conversationID, b.cfg.GroupingWindowSec)
	if err != nil {
		return nil, fmt.Errorf("get messages: %w", err)
	}

	if len(messages) == 0 {
		return nil, fmt.Errorf("no messages in buffer")
	}

	sort.Slice(messages, func(i, j int) bool {
		return messages[i].CreatedAt < messages[j].CreatedAt
	})

	firstMsg := messages[0]
	lastMsg := messages[len(messages)-1]

	clusterID := fmt.Sprintf("chatwoot:%d:%d:cluster:%d-%d",
		accountID,
		conversationID,
		firstMsg.CreatedAt,
		lastMsg.CreatedAt)

	textParts := make([]string, 0, len(messages))
	for _, msg := range messages {
		textParts = append(textParts, msg.Content)
	}

	textConcat := strings.Join(textParts, "\n")
	if len(textConcat) > b.cfg.MaxTextConcatSize {
		textConcat = textConcat[:b.cfg.MaxTextConcatSize] + "..."
	}

	langGuessed := guessLanguage(messages)

	cluster := &ClusteredConversation{
		ClusterID:     clusterID,
		AccountID:     accountID,
		ConversationID: conversationID,
		FirstAt:       firstMsg.CreatedAt,
		LastAt:        lastMsg.CreatedAt,
		Messages:      make([]MessageInCluster, len(messages)),
		TextConcat:    textConcat,
		LangGuessed:   langGuessed,
		Sender:        firstMsg.Sender,
	}

	for i, msg := range messages {
		cluster.Messages[i] = MessageInCluster{
			MessageID: msg.MessageID,
			Content:   msg.Content,
			CreatedAt: msg.CreatedAt,
		}
	}

	return cluster, nil
}

func guessLanguage(messages []*chatwoot.NormalizedMessage) string {
	if len(messages) == 0 {
		return ""
	}

	for _, msg := range messages {
		if msg.Sender.Lang != "" {
			return msg.Sender.Lang
		}
	}

	return ""
}

func (b *Builder) ScheduleDebounce(conversationID int, debounceSec int) error {
	return b.store.SetDebounceTimer(conversationID, debounceSec)
}

func (b *Builder) ClearCluster(conversationID int) error {
	return b.store.ClearBuffer(conversationID)
}

func (b *Builder) ShouldFlush(conversationID int) (bool, error) {
	expiresAt, err := b.store.GetDebounceTimer(conversationID)
	if err != nil {
		return false, err
	}

	if expiresAt == 0 {
		return false, nil
	}

	return time.Now().Unix() >= expiresAt, nil
}

