package ntfy

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/boscard/mcp-ntfy/internal/config"
)

func TestPublishSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		if r.URL.Path != "/alerts" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer tk_secret" {
			t.Fatalf("auth = %q", got)
		}
		if got := r.Header.Get("Title"); got != "Hello" {
			t.Fatalf("title = %q", got)
		}
		if got := r.Header.Get("Priority"); got != "high" {
			t.Fatalf("priority = %q", got)
		}
		if got := r.Header.Get("Tags"); got != "warning,server" {
			t.Fatalf("tags = %q", got)
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != "body text" {
			t.Fatalf("body = %q", body)
		}
		_ = json.NewEncoder(w).Encode(PublishResponse{
			ID:      "abcdefghijkl",
			Time:    1700000000,
			Event:   "message",
			Topic:   "alerts",
			Message: "body text",
			Title:   "Hello",
		})
	}))
	defer srv.Close()

	cfg := &config.Config{BaseURL: srv.URL, Token: "tk_secret", DefaultTopic: "alerts"}
	client := NewClient(cfg)
	resp, err := client.Publish(context.Background(), PublishRequest{
		Message:  "body text",
		Title:    "Hello",
		Priority: "high",
		Tags:     []string{"warning", "server"},
	})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if resp.ID != "abcdefghijkl" {
		t.Fatalf("id = %q", resp.ID)
	}
}

func TestPublishRequiresMessageOrTitle(t *testing.T) {
	cfg := &config.Config{BaseURL: "http://example.invalid", DefaultTopic: "alerts"}
	client := NewClient(cfg)
	if _, err := client.Publish(context.Background(), PublishRequest{}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestPublishRespectsAllowlist(t *testing.T) {
	cfg := &config.Config{
		BaseURL:       "http://example.invalid",
		AllowedTopics: map[string]struct{}{"alerts": {}},
	}
	client := NewClient(cfg)
	if _, err := client.Publish(context.Background(), PublishRequest{
		Topic:   "other",
		Message: "hi",
	}); err == nil {
		t.Fatal("expected allowlist error")
	}
}

func TestPublishBasicAuthAndCache(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "phil" || pass != "secret" {
			t.Fatalf("basic auth = %v %q %q", ok, user, pass)
		}
		if got := r.Header.Get("Cache"); got != "no" {
			t.Fatalf("cache = %q", got)
		}
		_ = json.NewEncoder(w).Encode(PublishResponse{ID: "id1234567890", Topic: "t", Event: "message"})
	}))
	defer srv.Close()

	cache := false
	cfg := &config.Config{BaseURL: srv.URL, Username: "phil", Password: "secret"}
	client := NewClient(cfg)
	_, err := client.Publish(context.Background(), PublishRequest{
		Topic:   "t",
		Message: "hi",
		Cache:   &cache,
	})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
}

func TestPollFiltersMessageEvents(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/alerts/json" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("poll") != "1" {
			t.Fatal("missing poll=1")
		}
		if r.URL.Query().Get("since") != "1h" {
			t.Fatalf("since = %q", r.URL.Query().Get("since"))
		}
		_, _ = io.WriteString(w, `{"id":"open1","time":1,"event":"open","topic":"alerts"}`+"\n")
		_, _ = io.WriteString(w, `{"id":"msg1aaaaaaaa","time":2,"event":"message","topic":"alerts","message":"one"}`+"\n")
		_, _ = io.WriteString(w, `{"id":"keep1","time":3,"event":"keepalive","topic":"alerts"}`+"\n")
		_, _ = io.WriteString(w, `{"id":"msg2bbbbbbbb","time":4,"event":"message","topic":"alerts","message":"two"}`+"\n")
	}))
	defer srv.Close()

	cfg := &config.Config{BaseURL: srv.URL, DefaultTopic: "alerts"}
	client := NewClient(cfg)
	msgs, err := client.Poll(context.Background(), PollOptions{Since: "1h", Limit: 1})
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("len = %d, want 1 (limit keeps newest)", len(msgs))
	}
	if msgs[0].ID != "msg2bbbbbbbb" {
		t.Fatalf("id = %q", msgs[0].ID)
	}
}

func TestPollHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "denied", http.StatusForbidden)
	}))
	defer srv.Close()

	cfg := &config.Config{BaseURL: srv.URL, DefaultTopic: "alerts"}
	client := NewClient(cfg)
	if _, err := client.Poll(context.Background(), PollOptions{}); err == nil {
		t.Fatal("expected HTTP error")
	}
}

func TestWaitCollectsMessagesAndStops(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("expected flusher")
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.WriteHeader(http.StatusOK)
		flusher.Flush()
		_, _ = io.WriteString(w, `{"id":"o","time":1,"event":"open","topic":"alerts"}`+"\n")
		flusher.Flush()
		_, _ = io.WriteString(w, `{"id":"m1","time":2,"event":"message","topic":"alerts","message":"hi"}`+"\n")
		flusher.Flush()
		// Keep connection open briefly; client should close after limit.
		time.Sleep(200 * time.Millisecond)
	}))
	defer srv.Close()

	cfg := &config.Config{BaseURL: srv.URL, DefaultTopic: "alerts"}
	client := NewClient(cfg)
	msgs, err := client.Wait(context.Background(), WaitOptions{Timeout: 5, Limit: 1})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if len(msgs) != 1 || msgs[0].Message != "hi" {
		t.Fatalf("msgs = %+v", msgs)
	}
}

func TestWaitTimeoutReturnsEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("expected flusher")
		}
		w.WriteHeader(http.StatusOK)
		flusher.Flush()
		_, _ = io.WriteString(w, `{"id":"o","time":1,"event":"open","topic":"alerts"}`+"\n")
		flusher.Flush()
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer srv.Close()

	cfg := &config.Config{BaseURL: srv.URL, DefaultTopic: "alerts"}
	client := NewClient(cfg)
	start := time.Now()
	msgs, err := client.Wait(context.Background(), WaitOptions{Timeout: 1, Limit: 1})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if len(msgs) != 0 {
		t.Fatalf("expected empty, got %+v", msgs)
	}
	if time.Since(start) > 3*time.Second {
		t.Fatalf("wait took too long: %v", time.Since(start))
	}
}

func TestPriorityString(t *testing.T) {
	ok, err := PriorityString("HIGH")
	if err != nil || ok != "high" {
		t.Fatalf("got %q %v", ok, err)
	}
	if _, err := PriorityString("nope"); err == nil {
		t.Fatal("expected error")
	}
}

func TestFormatHelpers(t *testing.T) {
	if FormatMessages(nil) != "[]" {
		t.Fatal("empty format")
	}
	s := FormatPublish(&PublishResponse{ID: "x", Topic: "t"})
	if !strings.Contains(s, `"id": "x"`) {
		t.Fatalf("format = %s", s)
	}
}
