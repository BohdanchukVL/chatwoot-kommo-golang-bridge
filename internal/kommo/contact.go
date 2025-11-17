package kommo

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/bohdanchukvl/chatwoot-amocrm-golang-bridge/internal/cluster"
)

type Contact struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
	CustomFieldsValues []CustomFieldValue `json:"custom_fields_values,omitempty"`
}

type CustomFieldValue struct {
	FieldID int    `json:"field_id"`
	Values  []FieldValue `json:"values"`
}

type FieldValue struct {
	Value interface{} `json:"value"`
}

func (c *Client) UpsertContact(cluster *cluster.ClusteredConversation) (int, error) {
	contact, err := c.findContact(cluster)
	if err != nil {
		return 0, fmt.Errorf("find contact: %w", err)
	}

	if contact != nil {
		return c.updateContact(contact.ID, cluster)
	}

	return c.createContact(cluster)
}

func (c *Client) findContact(cluster *cluster.ClusteredConversation) (*Contact, error) {
	// Single definitive search strategy: query only (compatible across accounts).
	var query string
	if cluster.Sender.Email != nil && *cluster.Sender.Email != "" {
		query = url.QueryEscape(*cluster.Sender.Email)
	} else if cluster.Sender.TGID != 0 {
		query = url.QueryEscape(strconv.FormatInt(cluster.Sender.TGID, 10))
	} else {
		return nil, nil
	}

	ep := fmt.Sprintf("/api/v4/contacts?query=%s", query)
	resp, err := c.doRequest("GET", ep, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Embedded struct {
			Contacts []Contact `json:"contacts"`
		} `json:"_embedded"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if len(result.Embedded.Contacts) > 0 {
		return &result.Embedded.Contacts[0], nil
	}
	return nil, nil
}

func (c *Client) createContact(cluster *cluster.ClusteredConversation) (int, error) {
	contact := Contact{
		Name: cluster.Sender.Name,
	}

	if cluster.Sender.Email != nil {
		contact.Email = *cluster.Sender.Email
	}

	if cluster.Sender.TGID != 0 {
		contact.CustomFieldsValues = []CustomFieldValue{
			{
				FieldID: c.tgCustomFieldID,
				Values: []FieldValue{
					{Value: cluster.Sender.TGID},
				},
			},
		}
	}

	body := map[string]interface{}{
		"name": contact.Name,
	}

	if contact.Email != "" {
		body["email"] = []map[string]interface{}{
			{"value": contact.Email, "enum": "WORK"},
		}
	}

	if len(contact.CustomFieldsValues) > 0 {
		body["custom_fields_values"] = contact.CustomFieldsValues
	}

	payload := []map[string]interface{}{body}

	resp, err := c.doRequest("POST", "/api/v4/contacts", payload)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var result struct {
		Embedded struct {
			Contacts []struct {
				ID int `json:"id"`
			} `json:"contacts"`
		} `json:"_embedded"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	if len(result.Embedded.Contacts) == 0 {
		return 0, fmt.Errorf("no contact created")
	}

	return result.Embedded.Contacts[0].ID, nil
}

func (c *Client) updateContact(contactID int, cluster *cluster.ClusteredConversation) (int, error) {
	body := map[string]interface{}{
		"id":   contactID,
		"name": cluster.Sender.Name,
	}

	if cluster.Sender.TGID != 0 {
		body["custom_fields_values"] = []CustomFieldValue{
			{
				FieldID: c.tgCustomFieldID,
				Values: []FieldValue{
					{Value: cluster.Sender.TGID},
				},
			},
		}
	}

	payload := []map[string]interface{}{body}

	resp, err := c.doRequest("PATCH", "/api/v4/contacts", payload)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	return contactID, nil
}


