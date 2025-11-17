package chatwoot

import (
	"testing"
)

func TestNormalize(t *testing.T) {
	email := "test@example.com"
	payload := &WebhookPayload{
		Account: Account{
			ID:   2,
			Name: "Test Account",
		},
		Content:     "Hello",
		ContentType: "text",
		MessageType: "incoming",
		ID:          914,
		CreatedAt:   UnixTimestamp(1762775344),
		Conversation: Conversation{
			ID:      39,
			Channel: "Channel::Telegram",
			Meta: Meta{
				Sender: Sender{
					ID:    23,
					Name:  "Test User",
					Email: &email,
					AdditionalAttrs: map[string]interface{}{
						"language_code":            "uk",
						"social_telegram_user_id":   6993585484,
						"social_telegram_user_name": "testuser",
					},
				},
			},
		},
		Private: false,
	}

	normalized, err := Normalize(payload)
	if err != nil {
		t.Fatalf("Normalize failed: %v", err)
	}

	if normalized.EventID != "chatwoot:2:39:914" {
		t.Errorf("Expected event_id 'chatwoot:2:39:914', got '%s'", normalized.EventID)
	}

	if normalized.Sender.Lang != "uk" {
		t.Errorf("Expected lang 'uk', got '%s'", normalized.Sender.Lang)
	}

	if normalized.Sender.TGID != 6993585484 {
		t.Errorf("Expected tg_id 6993585484, got %d", normalized.Sender.TGID)
	}
}

func TestShouldProcess(t *testing.T) {
	tests := []struct {
		name    string
		payload *WebhookPayload
		want    bool
	}{
		{
			name: "valid incoming text",
			payload: &WebhookPayload{
				MessageType: "incoming",
				ContentType: "text",
				Private:     false,
			},
			want: true,
		},
		{
			name: "private message",
			payload: &WebhookPayload{
				MessageType: "incoming",
				ContentType: "text",
				Private:     true,
			},
			want: false,
		},
		{
			name: "outgoing message",
			payload: &WebhookPayload{
				MessageType: "outgoing",
				ContentType: "text",
				Private:     false,
			},
			want: false,
		},
		{
			name: "non-text content",
			payload: &WebhookPayload{
				MessageType: "incoming",
				ContentType: "image",
				Private:     false,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ShouldProcess(tt.payload); got != tt.want {
				t.Errorf("ShouldProcess() = %v, want %v", got, tt.want)
			}
		})
	}
}

