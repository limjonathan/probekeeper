package alert

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Discord struct {
	Client *http.Client
}

const discordMaxLen = 2000

func (d *Discord) ID() string { return "discord" }

func (d *Discord) NeedsURL() bool { return true }

func (d *Discord) Send(ctx context.Context, webhookURL string, p Payload) error {
	content := fmt.Sprintf("**%s**\n%s", p.Title, p.Body)
	if len(content) > discordMaxLen {
		ellipsis := "…"
		content = content[:discordMaxLen-len(ellipsis)] + ellipsis
	}
	client := d.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return postJSON(ctx, client, webhookURL, mustJSON(map[string]string{"content": content}))
}

type Webhook struct {
	Client *http.Client
}

func (w *Webhook) ID() string { return "webhook" }

func (w *Webhook) NeedsURL() bool { return true }

type webhookBody struct {
	Service  string `json:"service"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Severity string `json:"severity"`
	At       string `json:"at"`
}

func (w *Webhook) Send(ctx context.Context, webhookURL string, p Payload) error {
	body := mustJSON(webhookBody{
		Service:  p.Service,
		Title:    p.Title,
		Body:     strings.TrimSpace(p.Body),
		Severity: string(p.Severity),
		At:       p.At.UTC().Format(time.RFC3339),
	})
	client := w.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return postJSON(ctx, client, webhookURL, body)
}

func mustJSON(v any) []byte {
	b, err := marshalJSON(v)
	if err != nil {
		return []byte("{}")
	}
	return b
}
