//go:build integration

package email

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

const (
	mailhogAPIBaseURL = "http://localhost:8025"
	mailhogAPIV2      = mailhogAPIBaseURL + "/api/v2"
)

// MailHogMessage represents a message from MailHog API
type MailHogMessage struct {
	ID      string `json:"ID"`
	From    struct {
		Mailbox string `json:"Mailbox"`
		Domain  string `json:"Domain"`
	} `json:"From"`
	To []struct {
		Mailbox string `json:"Mailbox"`
		Domain  string `json:"Domain"`
	} `json:"To"`
	Content struct {
		Headers map[string][]string `json:"Headers"`
		Body    string               `json:"Body"`
		Size    int                  `json:"Size"`
	} `json:"Content"`
	Created time.Time `json:"Created"`
}

// MailHogMessagesResponse represents the response from MailHog API
type MailHogMessagesResponse struct {
	Total int               `json:"total"`
	Count int               `json:"count"`
	Start int               `json:"start"`
	Items []MailHogMessage  `json:"items"`
}

// checkMailHogAvailable checks if MailHog is running and accessible
func checkMailHogAvailable(t *testing.T) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(mailhogAPIBaseURL + "/api/v2/messages")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// cleanupMailHog deletes all messages from MailHog
func cleanupMailHog(t *testing.T) {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("DELETE", mailhogAPIBaseURL+"/api/v1/messages", nil)
	if err != nil {
		t.Fatalf("Failed to create cleanup request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Logf("Warning: Failed to cleanup MailHog (may not be running): %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Logf("Warning: MailHog cleanup returned status %d", resp.StatusCode)
	}
}

// getMailHogMessages fetches all messages from MailHog
func getMailHogMessages(t *testing.T) []MailHogMessage {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(mailhogAPIV2 + "/messages")
	if err != nil {
		t.Fatalf("Failed to fetch MailHog messages: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("MailHog API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read MailHog response: %v", err)
	}

	var messagesResp MailHogMessagesResponse
	if err := json.Unmarshal(body, &messagesResp); err != nil {
		t.Fatalf("Failed to parse MailHog response: %v", err)
	}

	return messagesResp.Items
}

// verifyEmailContent verifies that an email in MailHog matches expected values
func verifyEmailContent(t *testing.T, messages []MailHogMessage, expectedSubject string, expectedTo []string, expectedFrom string, expectedBodyContains []string) {
	if len(messages) == 0 {
		t.Fatal("No messages found in MailHog")
	}

	// Get the most recent message
	msg := messages[len(messages)-1]

	// Verify from address
	if expectedFrom != "" {
		fromAddr := fmt.Sprintf("%s@%s", msg.From.Mailbox, msg.From.Domain)
		if fromAddr != expectedFrom {
			t.Errorf("Expected from address %s, got %s", expectedFrom, fromAddr)
		}
	}

	// Verify to addresses
	if len(expectedTo) > 0 {
		if len(msg.To) != len(expectedTo) {
			t.Errorf("Expected %d recipients, got %d", len(expectedTo), len(msg.To))
		}
		for i, expected := range expectedTo {
			if i < len(msg.To) {
				toAddr := fmt.Sprintf("%s@%s", msg.To[i].Mailbox, msg.To[i].Domain)
				if toAddr != expected {
					t.Errorf("Expected to address %s, got %s", expected, toAddr)
				}
			}
		}
	}

	// Verify subject
	if expectedSubject != "" {
		subject := msg.Content.Headers["Subject"]
		if len(subject) == 0 || subject[0] != expectedSubject {
			t.Errorf("Expected subject %s, got %v", expectedSubject, subject)
		}
	}

	// Verify body contains expected strings
	if len(expectedBodyContains) > 0 {
		body := msg.Content.Body
		for _, expected := range expectedBodyContains {
			if !bytes.Contains([]byte(body), []byte(expected)) {
				t.Errorf("Expected body to contain '%s', but it didn't", expected)
			}
		}
	}
}

// waitForMailHogMessage waits for a message to appear in MailHog (with timeout)
func waitForMailHogMessage(t *testing.T, timeout time.Duration) []MailHogMessage {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		messages := getMailHogMessages(t)
		if len(messages) > 0 {
			return messages
		}
		time.Sleep(100 * time.Millisecond)
	}
	return []MailHogMessage{}
}


