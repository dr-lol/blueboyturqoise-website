package alerts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Discord embed colors
const (
	ColorWarning = 0xFFA500 // Orange for 90% warning
	ColorBreach  = 0xFF0000 // Red for 100% breach
)

// DiscordEmbed represents a Discord rich embed
type DiscordEmbed struct {
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description,omitempty"`
	Color       int            `json:"color,omitempty"`
	Fields      []EmbedField   `json:"fields,omitempty"`
	Footer      *EmbedFooter   `json:"footer,omitempty"`
	Timestamp   string         `json:"timestamp,omitempty"`
}

// EmbedField represents a field in a Discord embed
type EmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// EmbedFooter represents the footer of a Discord embed
type EmbedFooter struct {
	Text string `json:"text"`
}

// DiscordWebhookPayload represents the full webhook payload
type DiscordWebhookPayload struct {
	Content string         `json:"content,omitempty"`
	Embeds  []DiscordEmbed `json:"embeds,omitempty"`
}

// SendDiscordEmbed sends an embed to the configured Discord webhook
func SendDiscordEmbed(embed DiscordEmbed) error {
	webhookURL := os.Getenv("DISCORD_WEBHOOK_URL")
	if webhookURL == "" {
		return fmt.Errorf("DISCORD_WEBHOOK_URL not configured")
	}

	payload := DiscordWebhookPayload{
		Embeds: []DiscordEmbed{embed},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest("POST", webhookURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("discord returned status %d", resp.StatusCode)
	}

	return nil
}

// SendBudgetWarning sends a budget warning notification (90% threshold)
func SendBudgetWarning(category string, spent, budget float64, percentUsed float64) error {
	embed := DiscordEmbed{
		Title:       fmt.Sprintf("Budget Warning: %s", category),
		Description: fmt.Sprintf("You've used **%.0f%%** of your bi-weekly budget for %s.", percentUsed, category),
		Color:       ColorWarning,
		Fields: []EmbedField{
			{Name: "Spent", Value: fmt.Sprintf("$%.2f", spent), Inline: true},
			{Name: "Budget", Value: fmt.Sprintf("$%.2f", budget), Inline: true},
			{Name: "Remaining", Value: fmt.Sprintf("$%.2f", budget-spent), Inline: true},
		},
		Footer:    &EmbedFooter{Text: "Finance Agent - Budget Alert"},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return SendDiscordEmbed(embed)
}

// SendBudgetBreach sends a budget breach notification (100% threshold)
func SendBudgetBreach(category string, spent, budget float64, percentUsed float64) error {
	embed := DiscordEmbed{
		Title:       fmt.Sprintf("Budget Exceeded: %s", category),
		Description: fmt.Sprintf("You've exceeded your bi-weekly budget for %s by **$%.2f**!", category, spent-budget),
		Color:       ColorBreach,
		Fields: []EmbedField{
			{Name: "Spent", Value: fmt.Sprintf("$%.2f", spent), Inline: true},
			{Name: "Budget", Value: fmt.Sprintf("$%.2f", budget), Inline: true},
			{Name: "Over Budget", Value: fmt.Sprintf("$%.2f", spent-budget), Inline: true},
		},
		Footer:    &EmbedFooter{Text: "Finance Agent - Budget Alert"},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return SendDiscordEmbed(embed)
}
