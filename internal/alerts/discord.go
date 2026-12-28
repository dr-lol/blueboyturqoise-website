package alerts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// DiscordChannel identifies which Discord webhook to use
type DiscordChannel string

const (
	// ChannelAlerts for urgent notifications: budget breaches, large transactions, low balance
	ChannelAlerts DiscordChannel = "alerts"
	// ChannelInfo for informational notifications: bills paid, savings transfers, milestones
	ChannelInfo DiscordChannel = "info"
)

// Discord embed colors
const (
	ColorWarning = 0xFFA500 // Orange for 90% warning
	ColorBreach  = 0xFF0000 // Red for 100% breach
	ColorSuccess = 0x00FF00 // Green for positive events
	ColorInfo    = 0x3498DB // Blue for informational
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

// getWebhookURL returns the webhook URL for the specified channel
func getWebhookURL(channel DiscordChannel) string {
	switch channel {
	case ChannelAlerts:
		url := os.Getenv("DISCORD_WEBHOOK_ALERTS")
		if url == "" {
			// Fall back to legacy URL for backwards compatibility
			return os.Getenv("DISCORD_WEBHOOK_URL")
		}
		return url
	case ChannelInfo:
		url := os.Getenv("DISCORD_WEBHOOK_INFO")
		if url == "" {
			// Fall back to alerts channel if info not configured
			return getWebhookURL(ChannelAlerts)
		}
		return url
	default:
		return os.Getenv("DISCORD_WEBHOOK_URL")
	}
}

// SendDiscordEmbedToChannel sends an embed to the specified Discord channel
func SendDiscordEmbedToChannel(channel DiscordChannel, embed DiscordEmbed) error {
	webhookURL := getWebhookURL(channel)
	if webhookURL == "" {
		return fmt.Errorf("discord webhook not configured for channel %s", channel)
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

// SendDiscordEmbed sends an embed to the alerts channel (legacy compatibility)
func SendDiscordEmbed(embed DiscordEmbed) error {
	return SendDiscordEmbedToChannel(ChannelAlerts, embed)
}

// SendBudgetWarning sends a budget warning notification (90% threshold)
func SendBudgetWarning(category string, spent, budget float64, percentUsed float64) error {
	embed := DiscordEmbed{
		Title:       fmt.Sprintf("⚠️ Budget Warning: %s", category),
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

	return SendDiscordEmbedToChannel(ChannelAlerts, embed)
}

// SendBudgetBreach sends a budget breach notification (100% threshold)
func SendBudgetBreach(category string, spent, budget float64, percentUsed float64) error {
	embed := DiscordEmbed{
		Title:       fmt.Sprintf("🚨 Budget Exceeded: %s", category),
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

	return SendDiscordEmbedToChannel(ChannelAlerts, embed)
}

// SendLargeTransactionAlert sends an alert for transactions >= $500
func SendLargeTransactionAlert(merchant string, amount float64, category string, accountName string) error {
	embed := DiscordEmbed{
		Title:       "💰 Large Transaction",
		Description: fmt.Sprintf("A transaction of **$%.2f** was detected.", amount),
		Color:       ColorWarning,
		Fields: []EmbedField{
			{Name: "Merchant", Value: merchant, Inline: true},
			{Name: "Category", Value: category, Inline: true},
			{Name: "Account", Value: accountName, Inline: true},
		},
		Footer:    &EmbedFooter{Text: "Finance Agent - Transaction Alert"},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return SendDiscordEmbedToChannel(ChannelAlerts, embed)
}

// SendLowBalanceAlert sends an alert when checking balance <= $150
func SendLowBalanceAlert(accountName string, balance float64) error {
	embed := DiscordEmbed{
		Title:       "⚠️ Low Balance Warning",
		Description: fmt.Sprintf("Your **%s** account balance is low.", accountName),
		Color:       ColorBreach,
		Fields: []EmbedField{
			{Name: "Current Balance", Value: fmt.Sprintf("$%.2f", balance), Inline: true},
			{Name: "Threshold", Value: "$150.00", Inline: true},
		},
		Footer:    &EmbedFooter{Text: "Finance Agent - Balance Alert"},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return SendDiscordEmbedToChannel(ChannelAlerts, embed)
}

// SendBillPaidAlert sends an info notification when a recurring bill is paid
func SendBillPaidAlert(billName string, amount float64, accountName string, newBalance float64) error {
	embed := DiscordEmbed{
		Title:       "📋 Bill Paid",
		Description: fmt.Sprintf("**%s** payment processed.", billName),
		Color:       ColorInfo,
		Fields: []EmbedField{
			{Name: "Amount", Value: fmt.Sprintf("$%.2f", amount), Inline: true},
			{Name: "Account", Value: accountName, Inline: true},
			{Name: "New Balance", Value: fmt.Sprintf("$%.2f", newBalance), Inline: true},
		},
		Footer:    &EmbedFooter{Text: "Finance Agent - Bill Payment"},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return SendDiscordEmbedToChannel(ChannelInfo, embed)
}

// SendSavingsTransferAlert sends an info notification when money is moved to savings
func SendSavingsTransferAlert(amount float64, fromAccount, toAccount string, newSavingsBalance float64) error {
	embed := DiscordEmbed{
		Title:       "💵 Savings Transfer",
		Description: fmt.Sprintf("**$%.2f** transferred to savings.", amount),
		Color:       ColorSuccess,
		Fields: []EmbedField{
			{Name: "From", Value: fromAccount, Inline: true},
			{Name: "To", Value: toAccount, Inline: true},
			{Name: "New Savings Balance", Value: fmt.Sprintf("$%.2f", newSavingsBalance), Inline: true},
		},
		Footer:    &EmbedFooter{Text: "Finance Agent - Savings Transfer"},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return SendDiscordEmbedToChannel(ChannelInfo, embed)
}

// SendGoalMilestoneAlert sends an info notification at 25/50/75/100% of a goal
func SendGoalMilestoneAlert(goalName string, percentComplete int, currentAmount, targetAmount float64) error {
	var title string
	switch percentComplete {
	case 100:
		title = "🎉 Goal Complete!"
	case 75:
		title = "🎯 Goal 75% Complete"
	case 50:
		title = "📊 Goal Halfway There"
	case 25:
		title = "🚀 Goal 25% Complete"
	default:
		title = fmt.Sprintf("📈 Goal %d%% Complete", percentComplete)
	}

	embed := DiscordEmbed{
		Title:       title,
		Description: fmt.Sprintf("**%s** has reached %d%% of target!", goalName, percentComplete),
		Color:       ColorSuccess,
		Fields: []EmbedField{
			{Name: "Current", Value: fmt.Sprintf("$%.2f", currentAmount), Inline: true},
			{Name: "Target", Value: fmt.Sprintf("$%.2f", targetAmount), Inline: true},
			{Name: "Remaining", Value: fmt.Sprintf("$%.2f", targetAmount-currentAmount), Inline: true},
		},
		Footer:    &EmbedFooter{Text: "Finance Agent - Goal Progress"},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return SendDiscordEmbedToChannel(ChannelInfo, embed)
}

// SendSavingsMilestoneAlert sends an info notification when savings hits $1k/$2k/$5k/etc
func SendSavingsMilestoneAlert(accountName string, milestone int, currentBalance float64) error {
	milestoneStr := fmt.Sprintf("$%dk", milestone/1000)
	if milestone >= 1000000 {
		milestoneStr = fmt.Sprintf("$%.1fM", float64(milestone)/1000000)
	}

	embed := DiscordEmbed{
		Title:       fmt.Sprintf("🏆 Savings Milestone: %s", milestoneStr),
		Description: fmt.Sprintf("**%s** has reached %s!", accountName, milestoneStr),
		Color:       ColorSuccess,
		Fields: []EmbedField{
			{Name: "Current Balance", Value: fmt.Sprintf("$%.2f", currentBalance), Inline: true},
			{Name: "Milestone", Value: milestoneStr, Inline: true},
		},
		Footer:    &EmbedFooter{Text: "Finance Agent - Savings Milestone"},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return SendDiscordEmbedToChannel(ChannelInfo, embed)
}

// SendWeeklySummary sends the Sunday night digest
func SendWeeklySummary(weekSpending float64, budgetStatus string, goalProgress []string) error {
	goalText := "No active goals"
	if len(goalProgress) > 0 {
		goalText = ""
		for _, g := range goalProgress {
			goalText += g + "\n"
		}
	}

	embed := DiscordEmbed{
		Title:       "📊 Weekly Financial Summary",
		Description: "Here's your financial snapshot for the week.",
		Color:       ColorInfo,
		Fields: []EmbedField{
			{Name: "Total Spending", Value: fmt.Sprintf("$%.2f", weekSpending), Inline: true},
			{Name: "Budget Status", Value: budgetStatus, Inline: true},
			{Name: "Goal Progress", Value: goalText, Inline: false},
		},
		Footer:    &EmbedFooter{Text: "Finance Agent - Weekly Summary"},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	return SendDiscordEmbedToChannel(ChannelInfo, embed)
}
