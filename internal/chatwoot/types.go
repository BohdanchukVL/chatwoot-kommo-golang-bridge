package chatwoot

type WebhookPayload struct {
	Account     Account     `json:"account"`
	Content     string      `json:"content"`
	ContentType string      `json:"content_type"`
	MessageType string      `json:"message_type"`
	ID          int         `json:"id"`
	CreatedAt   UnixTimestamp `json:"created_at"`
	Conversation Conversation `json:"conversation"`
	SourceID    string      `json:"source_id"`
	Private     bool        `json:"private"`
	Status      string      `json:"status"`
}

type Account struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Conversation struct {
	ID          int    `json:"id"`
	Channel     string `json:"channel"`
	UnreadCount int    `json:"unread_count"`
	Meta        Meta   `json:"meta"`
}

type Meta struct {
	Sender Sender `json:"sender"`
}

type Sender struct {
	ID                int                `json:"id"`
	Name              string             `json:"name"`
	Email             *string            `json:"email"`
	AdditionalAttrs  map[string]interface{} `json:"additional_attributes"`
}

