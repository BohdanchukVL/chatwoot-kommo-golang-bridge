package kommo

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/cluster"
)

type Lead struct {
	ID     int `json:"id"`
	Name   string `json:"name"`
	StatusID int `json:"status_id"`
	PipelineID int `json:"pipeline_id"`
	Embedded struct {
		Contacts []struct {
			ID int `json:"id"`
		} `json:"contacts"`
	} `json:"_embedded"`
}

func (c *Client) UpsertLead(contactID int, cluster *cluster.ClusteredConversation) (int, error) {
	if c.leadPipelineID == 0 || c.leadStatusID == 0 {
		return 0, nil
	}

	leadName := fmt.Sprintf("Chatwoot: %s", cluster.Sender.Name)
	if len(cluster.Messages) > 0 {
		leadName = fmt.Sprintf("Chatwoot: %s - %s", cluster.Sender.Name, cluster.Messages[0].Content)
		if len(leadName) > 100 {
			leadName = leadName[:100]
		}
	}

	body := map[string]interface{}{
		"name":        leadName,
		"status_id":   c.leadStatusID,
		"pipeline_id": c.leadPipelineID,
		"_embedded": map[string]interface{}{
			"contacts": []map[string]interface{}{
				{"id": contactID},
			},
		},
	}

	payload := []map[string]interface{}{body}

	resp, err := c.doRequest("POST", "/api/v4/leads", payload)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnprocessableEntity {
		var errorResp struct {
			ValidationErrors map[string]interface{} `json:"validation-errors"`
		}
		json.NewDecoder(resp.Body).Decode(&errorResp)
		return 0, fmt.Errorf("validation error: %v", errorResp.ValidationErrors)
	}

	var result struct {
		Embedded struct {
			Leads []struct {
				ID int `json:"id"`
			} `json:"leads"`
		} `json:"_embedded"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	if len(result.Embedded.Leads) == 0 {
		return 0, fmt.Errorf("no lead created")
	}

	return result.Embedded.Leads[0].ID, nil
}


