package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"message-sender/internal/domain"
)

type Sender struct {
	url     string
	authKey string
	client  *http.Client
}

func NewSender(url, auth string, timeout time.Duration) *Sender {
	return &Sender{
		url:     url,
		authKey: auth,
		client:  &http.Client{Timeout: timeout},
	}
}

type payload struct {
	To      string `json:"to"`
	Content string `json:"content"`
}

type responseBody struct {
	Message   string `json:"message"`
	MessageID string `json:"messageId"`
}

func (s *Sender) Send(ctx context.Context, msg domain.Message) (string, error) {
	body, _ := json.Marshal(payload{To: msg.To, Content: msg.Content})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.authKey != "" {
		req.Header.Set("x-ins-auth-key", s.authKey)
	}

	res, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("webhook status=%d", res.StatusCode)
	}

	var rb responseBody
	_ = json.NewDecoder(res.Body).Decode(&rb)
	return rb.MessageID, nil
}
