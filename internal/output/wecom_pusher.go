package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// WeComConfig holds WeChat Work webhook configuration
type WeComConfig struct {
	WebhookURL string        // Webhook URL for sending messages
	Timeout    time.Duration  // HTTP request timeout
	Retries    int            // Number of retries on failure
}

// DefaultWeComConfig returns default WeChat Work configuration
func DefaultWeComConfig() WeComConfig {
	return WeComConfig{
		WebhookURL: "",
		Timeout:    10 * time.Second,
		Retries:    3,
	}
}

// WeComMessage represents a WeChat Work message
type WeComMessage struct {
	MsgType string `json:"msgtype"`
	Text    struct {
		Content string `json:"content"`
	} `json:"text"`
}

// WeComCardMessage represents a WeChat Work card message
type WeComCardMessage struct {
	MsgType string `json:"msgtype"`
	Card    struct {
		Content string `json:"content"`
	} `json:"card"`
}

// WeComPusher handles sending messages to WeChat Work
type WeComPusher struct {
	config WeComConfig
	client *http.Client
}

// NewWeComPusher creates a new WeChat Work pusher
func NewWeComPusher(config WeComConfig) *WeComPusher {
	return &WeComPusher{
		config: config,
		client: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// SetWebhookURL sets the webhook URL
func (p *WeComPusher) SetWebhookURL(url string) {
	p.config.WebhookURL = url
}

// IsConfigured returns true if the webhook URL is configured
func (p *WeComPusher) IsConfigured() bool {
	return p.config.WebhookURL != ""
}

// SendText sends a text message to WeChat Work
func (p *WeComPusher) SendText(content string) error {
	if p.config.WebhookURL == "" {
		return fmt.Errorf("webhook URL not configured")
	}

	msg := WeComMessage{
		MsgType: "text",
	}
	msg.Text.Content = content

	return p.sendMessage(msg)
}

// SendCard sends a card message to WeChat Work
func (p *WeComPusher) SendCard(content string) error {
	if p.config.WebhookURL == "" {
		return fmt.Errorf("webhook URL not configured")
	}

	msg := WeComCardMessage{
		MsgType: "text",
	}
	msg.Card.Content = content

	return p.sendMessage(msg)
}

// sendMessage sends a message to WeChat Work with retries
func (p *WeComPusher) sendMessage(msg interface{}) error {
	var lastErr error

	for i := 0; i <= p.config.Retries; i++ {
		err := p.doSend(msg)
		if err == nil {
			return nil
		}
		lastErr = err

		if i < p.config.Retries {
			time.Sleep(time.Duration(i+1) * time.Second) // Exponential backoff
		}
	}

	return fmt.Errorf("failed to send WeChat Work message after %d retries: %w", p.config.Retries, lastErr)
}

// doSend performs the actual HTTP request
func (p *WeComPusher) doSend(msg interface{}) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequest("POST", p.config.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// SendEvacuateCard sends an evacuation recommendation card to WeChat Work
func (p *WeComPusher) SendEvacuateCard(card *PrintableCard) error {
	content := fmt.Sprintf(
		"【应急调渡通知】\n"+
			"消毒包: %s\n"+
			"建议排入时间: %s\n"+
			"目标手术室: %s\n"+
			"主刀医生: %s\n"+
			"备注: %s",
		card.PackageID,
		card.RecommendedTime.Format("15:04"),
		card.RoomID,
		card.DoctorName,
		card.Notes,
	)

	return p.SendText(content)
}

// SendRouteMap sends a route map to WeChat Work
func (p *WeComPusher) SendRouteMap(rm *RouteMap) error {
	content := rm.GenerateSummary()
	return p.SendText(content)
}

// WeComPusherMock is a mock implementation for testing
type WeComPusherMock struct {
	SentMessages []string
	ShouldFail   bool
}

// NewWeComPusherMock creates a mock WeChat Work pusher
func NewWeComPusherMock() *WeComPusherMock {
	return &WeComPusherMock{
		SentMessages: make([]string, 0),
	}
}

// SendText sends a text message (mock)
func (m *WeComPusherMock) SendText(content string) error {
	if m.ShouldFail {
		return fmt.Errorf("mock failure")
	}
	m.SentMessages = append(m.SentMessages, content)
	return nil
}

// SendCard sends a card message (mock)
func (m *WeComPusherMock) SendCard(content string) error {
	return m.SendText(content)
}

// SendEvacuateCard sends an evacuation card (mock)
func (m *WeComPusherMock) SendEvacuateCard(card *PrintableCard) error {
	msg := fmt.Sprintf("【应急调渡】%s -> %s at %s", card.PackageID, card.RoomID, card.RecommendedTime.Format("15:04"))
	return m.SendText(msg)
}