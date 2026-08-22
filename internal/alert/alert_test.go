package alert

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/limjonathan/probekeeper/internal/config"
)

func init() {
	Register(&Slack{})
	Register(&Discord{})
	Register(&Webhook{})
}

type received struct {
	mu       sync.Mutex
	bodies   []string
	statuses []int
}

func (r *received) handler(w http.ResponseWriter, req *http.Request) {
	b, _ := io.ReadAll(req.Body)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bodies = append(r.bodies, string(b))
	w.WriteHeader(200)
}

func TestRegistry(t *testing.T) {
	if _, err := Get("slack"); err != nil {
		t.Fatalf("slack missing: %v", err)
	}
	if _, err := Get("carrier-pigeon"); err == nil {
		t.Fatal("unknown channel must error")
	}
	ids := IDs()
	if len(ids) != 3 || ids[0] != "discord" || ids[1] != "slack" || ids[2] != "webhook" {
		t.Errorf("IDs = %v", ids)
	}
}

func payload() Payload {
	return Payload{
		Service:  "api",
		Title:    "api is down",
		Body:     "3 consecutive failures",
		Severity: SeverityDown,
		At:       time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC),
	}
}

func TestSlackSendsFormattedText(t *testing.T) {
	rec := &received{}
	srv := httptest.NewServer(http.HandlerFunc(rec.handler))
	defer srv.Close()
	t.Setenv("TEST_SLACK_URL", srv.URL)
	url, err := WebhookURLEnv("TEST_SLACK_URL")
	if err != nil {
		t.Fatal(err)
	}
	if err := (&Slack{}).Send(context.Background(), url, payload()); err != nil {
		t.Fatalf("send: %v", err)
	}
	var got map[string]string
	if err := json.Unmarshal([]byte(rec.bodies[0]), &got); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got["text"], "api is down") || !strings.Contains(got["text"], "3 consecutive failures") {
		t.Errorf("text = %q", got["text"])
	}
}

func TestDiscordTruncatesLongContent(t *testing.T) {
	rec := &received{}
	srv := httptest.NewServer(http.HandlerFunc(rec.handler))
	defer srv.Close()
	p := payload()
	p.Body = strings.Repeat("x", discordMaxLen+500)
	if err := (&Discord{}).Send(context.Background(), srv.URL, p); err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	_ = json.Unmarshal([]byte(rec.bodies[0]), &got)
	if len(got["content"]) > discordMaxLen {
		t.Errorf("content length = %d, must be <= %d", len(got["content"]), discordMaxLen)
	}
}

func TestWebhookSendsStructuredPayload(t *testing.T) {
	rec := &received{}
	srv := httptest.NewServer(http.HandlerFunc(rec.handler))
	defer srv.Close()
	if err := (&Webhook{}).Send(context.Background(), srv.URL, payload()); err != nil {
		t.Fatal(err)
	}
	var got webhookBody
	if err := json.Unmarshal([]byte(rec.bodies[0]), &got); err != nil {
		t.Fatal(err)
	}
	if got.Service != "api" || got.Severity != "down" || !strings.Contains(got.At, "2026-08-22T12:00:00Z") {
		t.Errorf("structured body wrong: %+v", got)
	}
}

func TestSendResolvesEnvAndWrapsErrors(t *testing.T) {
	cfg := config.Alert{ID: "ops", Type: "webhook", WebhookEnv: "MISSING_VAR_XYZ"}
	err := Send(context.Background(), cfg, payload())
	if err == nil || !strings.Contains(err.Error(), "MISSING_VAR_XYZ") {
		t.Fatalf("expected missing env error naming var: %v", err)
	}
	if !strings.Contains(err.Error(), "ops") {
		t.Errorf("error should name alert id: %v", err)
	}
}

func TestSendUnknownTypeFails(t *testing.T) {
	cfg := config.Alert{ID: "x", Type: "smoke-signal", WebhookEnv: "WHATEVER"}
	if err := Send(context.Background(), cfg, payload()); err == nil {
		t.Fatal("expected unknown channel error")
	}
}

func TestWebhookServerErrorPropagates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	}))
	defer srv.Close()
	if err := (&Webhook{}).Send(context.Background(), srv.URL, payload()); err == nil {
		t.Fatal("expected 5xx to produce error")
	}
}

func TestWebhookURLRequiresSetEnv(t *testing.T) {
	os.Unsetenv("DEFINITELY_UNSET_XYZ")
	if _, err := WebhookURLEnv("DEFINITELY_UNSET_XYZ"); err == nil {
		t.Fatal("unset env must error")
	}
	if _, err := WebhookURLEnv(""); err == nil {
		t.Fatal("empty env name must error")
	}
}
