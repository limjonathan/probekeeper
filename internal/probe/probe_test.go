package probe

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func init() {
	Register(&HTTP{})
	Register(&TCP{})
}

func TestRegistryGetAndIDs(t *testing.T) {
	if _, err := Get("http"); err != nil {
		t.Fatalf("http should be registered: %v", err)
	}
	if _, err := Get("nope"); err == nil {
		t.Fatal("unknown type must error")
	}
	ids := IDs()
	hasHTTP, hasTCP := false, false
	for _, id := range ids {
		switch id {
		case "http":
			hasHTTP = true
		case "tcp":
			hasTCP = true
		}
	}
	if len(ids) < 2 || !hasHTTP || !hasTCP {
		t.Errorf("IDs must include http and tcp, got %v", ids)
	}
	for i := 1; i < len(ids); i++ {
		if ids[i-1] > ids[i] {
			t.Errorf("IDs not sorted: %v", ids)
			break
		}
	}
}

func TestRegisterNilIgnored(t *testing.T) {
	before := len(IDs())
	Register(nil)
	Register(&fakeProbe{id: ""})
	if len(IDs()) != before {
		t.Error("nil and empty-id probes must be ignored")
	}
}

type fakeProbe struct {
	id string
}

func (f *fakeProbe) ID() string { return f.id }
func (f *fakeProbe) Check(ctx context.Context, target string, timeout time.Duration) (Vars, error) {
	return Vars{}, nil
}

func TestHTTPCheckSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer srv.Close()
	p := &HTTP{}
	vars, err := p.Check(context.Background(), srv.URL, 5*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	status, ok := vars["STATUS"].(int)
	if !ok || status != 200 {
		t.Errorf("STATUS = %v, want 200", vars["STATUS"])
	}
	rt, ok := vars["RESPONSE_TIME"].(int64)
	if !ok || rt < 0 {
		t.Errorf("RESPONSE_TIME = %v, want int64 >= 0", vars["RESPONSE_TIME"])
	}
	body, _ := vars["BODY"].(string)
	if body != `{"status":"ok"}` {
		t.Errorf("BODY = %q", body)
	}
}

func TestHTTPCheckNon2xxIsNotTransportError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(503)
	}))
	defer srv.Close()
	vars, err := (&HTTP{}).Check(context.Background(), srv.URL, 5*time.Second)
	if err != nil {
		t.Fatalf("transport error not expected for 503: %v", err)
	}
	if vars["STATUS"].(int) != 503 {
		t.Errorf("STATUS = %v, want 503", vars["STATUS"])
	}
}

func TestHTTPCheckConnectionRefused(t *testing.T) {
	_, err := (&HTTP{}).Check(context.Background(), "http://127.0.0.1:1/", 2*time.Second)
	if err == nil {
		t.Fatal("expected transport error")
	}
	if !strings.Contains(err.Error(), "request failed") {
		t.Errorf("error should be wrapped: %v", err)
	}
}

func TestHTTPCheckTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()
	_, err := (&HTTP{}).Check(context.Background(), srv.URL, 50*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestHTTPInvalidURL(t *testing.T) {
	if _, err := (&HTTP{}).Check(context.Background(), "ht tp://bad url", time.Second); err == nil {
		t.Fatal("expected invalid URL error")
	}
}

func TestTCPCheckSuccessAndRefusal(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	go func() {
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			_ = c.Close()
		}
	}()
	vars, err := (&TCP{}).Check(context.Background(), l.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vars["CONNECTED"] != true {
		t.Errorf("CONNECTED = %v, want true", vars["CONNECTED"])
	}
	_, err = (&TCP{}).Check(context.Background(), "127.0.0.1:1", 500*time.Millisecond)
	if err == nil {
		t.Fatal("expected dial failure")
	}
	if !strings.Contains(err.Error(), "dial failed") {
		t.Errorf("error should be wrapped: %v", err)
	}
}

func TestWithRetriesSucceedsAfterFailures(t *testing.T) {
	var calls atomic.Int32
	vars, err := WithRetries(context.Background(), 2, func() (Vars, error) {
		if calls.Add(1) < 3 {
			return nil, errors.New("boom")
		}
		return Vars{"OK": true}, nil
	})
	if err != nil {
		t.Fatalf("expected success on attempt 3: %v", err)
	}
	if vars["OK"] != true {
		t.Errorf("vars = %v", vars)
	}
}

func TestWithRetriesExhaustsAttempts(t *testing.T) {
	_, err := WithRetries(context.Background(), 1, func() (Vars, error) {
		return nil, errors.New("always")
	})
	if err == nil || !strings.Contains(err.Error(), "all 2 attempts failed") {
		t.Fatalf("expected exhausted attempts error, got: %v", err)
	}
}

func TestWithRetriesContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := WithRetries(ctx, 3, func() (Vars, error) {
		return nil, errors.New("never called path still returns ctx err")
	})
	if err == nil {
		t.Fatal("cancelled context must abort retries")
	}
}
