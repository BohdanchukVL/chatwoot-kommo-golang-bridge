package kommo

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/cluster"
)

type Note struct {
	EntityID   int    `json:"entity_id"`
	NoteType   string `json:"note_type"`
	Text       string `json:"text"`
	CreatedAt  int64  `json:"created_at"`
}

func (c *Client) AddNote(entityID int, entityType string, cluster *cluster.ClusteredConversation, chatwootBaseURL string) error {
	summary := c.buildSummary(cluster, chatwootBaseURL)

	body := map[string]interface{}{
		"entity_id": entityID,
		"note_type": "common",
		"text":      summary,
		"created_at": time.Now().Unix(),
	}

	payload := []map[string]interface{}{body}

	resp, err := c.doRequest("POST", fmt.Sprintf("/api/v4/%s/%d/notes", entityType, entityID), payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var result struct {
		Embedded struct {
			Notes []struct {
				ID int `json:"id"`
			} `json:"notes"`
		} `json:"_embedded"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	return nil
}

func (c *Client) buildSummary(cluster *cluster.ClusteredConversation, chatwootBaseURL string) string {
	summary := fmt.Sprintf("Chatwoot conversation #%d\n", cluster.ConversationID)
	summary += fmt.Sprintf("Cluster ID: %s\n\n", cluster.ClusterID)
	summary += fmt.Sprintf("Messages: %d\n", len(cluster.Messages))
	summary += fmt.Sprintf("Language: %s\n", cluster.LangGuessed)
	summary += fmt.Sprintf("Time: %s - %s\n",
		time.Unix(cluster.FirstAt, 0).Format(time.RFC3339),
		time.Unix(cluster.LastAt, 0).Format(time.RFC3339))

	if chatwootBaseURL != "" {
		summary += fmt.Sprintf("Link: %s/app/accounts/%d/conversations/%d\n",
			chatwootBaseURL, cluster.AccountID, cluster.ConversationID)
	}

	summary += "\n---\n\n"
	summary += cluster.TextConcat

	if len(summary) > 8000 {
		summary = summary[:8000] + "..."
	}

	return summary
}

func (c *Client) NoteExists(entityID int, entityType string, clusterID string) (bool, error) {
	resp, err := c.doRequest("GET", fmt.Sprintf("/api/v4/%s/%d/notes", entityType, entityID), nil)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	bodyBytes, readErr := io.ReadAll(resp.Body)
	if readErr != nil && readErr != io.EOF {
		return false, readErr
	}
	if len(bodyBytes) == 0 {
		return false, nil
	}
	var result struct {
		Embedded struct {
			Notes []struct {
				Text string `json:"text"`
			} `json:"notes"`
		} `json:"_embedded"`
	}
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return false, nil
	}

	for _, note := range result.Embedded.Notes {
		if contains(note.Text, clusterID) {
			return true, nil
		}
	}

	return false, nil
}

func contains(text, substr string) bool {
	if len(text) < len(substr) {
		return false
	}
	return containsSubstring(text, substr)
}

func containsSubstring(text, substr string) bool {
	for i := 0; i <= len(text)-len(substr); i++ {
		if text[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}


