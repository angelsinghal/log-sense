package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/angelsinghal/logsense/internal/models"
)

const resendBaseURL = "https://api.resend.com/emails"

type Sender interface {
	SendIncidentNotification(ctx context.Context, incident models.Incident, engineer models.OnCallEngineer) error
}

type ResendSender struct {
	apiKey     string
	fromEmail  string
	httpClient *http.Client
}

func NewResendSender(apiKey, fromEmail string) *ResendSender {
	return &ResendSender{
		apiKey:    strings.TrimSpace(apiKey),
		fromEmail: strings.TrimSpace(fromEmail),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *ResendSender) Enabled() bool {
	return s != nil && s.apiKey != "" && s.fromEmail != ""
}

func (s *ResendSender) SendIncidentNotification(ctx context.Context, incident models.Incident, engineer models.OnCallEngineer) error {
	if !s.Enabled() {
		return fmt.Errorf("resend sender is not configured")
	}

	subject := fmt.Sprintf("[LogSense] Incident: %s", incident.Title)
	textBody := fmt.Sprintf(
		"Hello %s,\n\nA new incident has been created.\n\nService: %s\nType: %s\nTitle: %s\nCreated At: %s\nIncident ID: %s\n\nPlease review it in LogSense.\n",
		engineer.Name,
		incident.ServiceName,
		incident.IncidentType,
		incident.Title,
		incident.CreatedAt.UTC().Format(time.RFC3339),
		incident.ID,
	)

	payload := map[string]any{
		"from":    s.fromEmail,
		"to":      []string{engineer.Email},
		"subject": subject,
		"text":    textBody,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal resend payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, resendBaseURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create resend request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send resend request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("resend api returned %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	return nil
}
