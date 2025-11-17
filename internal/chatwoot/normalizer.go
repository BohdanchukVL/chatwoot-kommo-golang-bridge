package chatwoot

import (
	"fmt"
	"strconv"
)

type NormalizedMessage struct {
	EventID        string `json:"event_id"`
	AccountID      int    `json:"account_id"`
	ConversationID int    `json:"conversation_id"`
	MessageID      int    `json:"message_id"`
	Channel        string `json:"channel"`
	Content        string `json:"content"`
	ContentType    string `json:"content_type"`
	CreatedAt      int64  `json:"created_at"`
	Sender         SenderInfo `json:"sender"`
}

type SenderInfo struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Email      *string `json:"email"`
	Lang       string `json:"lang"`
	TGID       int64  `json:"tg_id"`
	TGUsername string `json:"tg_username"`
}

func Normalize(payload *WebhookPayload) (*NormalizedMessage, error) {
	if payload == nil {
		return nil, fmt.Errorf("payload is nil")
	}

	eventID := fmt.Sprintf("chatwoot:%d:%d:%d",
		payload.Account.ID,
		payload.Conversation.ID,
		payload.ID)

	sender := extractSender(payload.Conversation.Meta.Sender)

	return &NormalizedMessage{
		EventID:        eventID,
		AccountID:      payload.Account.ID,
		ConversationID: payload.Conversation.ID,
		MessageID:      payload.ID,
		Channel:        payload.Conversation.Channel,
		Content:        payload.Content,
		ContentType:    payload.ContentType,
		CreatedAt:      int64(payload.CreatedAt),
		Sender:         sender,
	}, nil
}

func extractSender(s Sender) SenderInfo {
	info := SenderInfo{
		ID:    s.ID,
		Name:  s.Name,
		Email: s.Email,
	}

	if s.AdditionalAttrs != nil {
		if lang, ok := s.AdditionalAttrs["language_code"].(string); ok {
			info.Lang = lang
		}

		if tgID, ok := s.AdditionalAttrs["social_telegram_user_id"]; ok {
			switch v := tgID.(type) {
			case int64:
				info.TGID = v
			case int:
				info.TGID = int64(v)
			case float64:
				info.TGID = int64(v)
			case string:
				if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
					info.TGID = parsed
				}
			}
		}

		if tgUsername, ok := s.AdditionalAttrs["social_telegram_user_name"].(string); ok {
			info.TGUsername = tgUsername
		}
	}

	return info
}

func ShouldProcess(payload *WebhookPayload) bool {
	if payload == nil {
		return false
	}

	if payload.Private {
		return false
	}

	if payload.MessageType != "incoming" {
		return false
	}

	if payload.ContentType != "text" {
		return false
	}

	return true
}

