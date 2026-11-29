package mcptools

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/boscard/mcp-ntfy/internal/config"
	"github.com/boscard/mcp-ntfy/internal/ntfy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPublishToolRejectsBadClick(t *testing.T) {
	cfg := &config.Config{BaseURL: "http://example.invalid", DefaultTopic: "alerts"}
	client := ntfy.NewClient(cfg)
	fn := makePublish(client)

	res, _, err := fn(context.Background(), &mcp.CallToolRequest{}, publishInput{
		Message: "hi",
		Click:   "ftp://bad",
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res == nil || !res.IsError {
		t.Fatal("expected tool error for bad click URL")
	}
}

func TestPublishToolSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(ntfy.PublishResponse{
			ID:      "abcdefghijkl",
			Time:    1,
			Event:   "message",
			Topic:   "alerts",
			Message: "hi",
		})
	}))
	defer srv.Close()

	cfg := &config.Config{BaseURL: srv.URL, DefaultTopic: "alerts"}
	client := ntfy.NewClient(cfg)
	fn := makePublish(client)
	res, out, err := fn(context.Background(), &mcp.CallToolRequest{}, publishInput{Message: "hi"})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if res.IsError {
		t.Fatalf("tool error: %+v", res)
	}
	if out.ID != "abcdefghijkl" {
		t.Fatalf("id = %q", out.ID)
	}
}

func TestGetToolNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &config.Config{BaseURL: srv.URL, DefaultTopic: "alerts"}
	client := ntfy.NewClient(cfg)
	fn := makeGet(client)
	res, out, err := fn(context.Background(), &mcp.CallToolRequest{}, getInput{ID: "missingmsgid1"})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected tool error")
	}
	if out.Found {
		t.Fatal("expected not found")
	}
}

func TestListToolReturnsCursor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"id":"msg1aaaaaaaa","time":1,"event":"message","topic":"alerts","message":"one"}`+"\n")
	}))
	defer srv.Close()

	cfg := &config.Config{BaseURL: srv.URL, DefaultTopic: "alerts"}
	client := ntfy.NewClient(cfg)
	fn := makeList(client)
	_, out, err := fn(context.Background(), &mcp.CallToolRequest{}, listInput{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if out.NextSince != "msg1aaaaaaaa" {
		t.Fatalf("next_since = %q", out.NextSince)
	}
}

func TestGetToolRequiresID(t *testing.T) {
	cfg := &config.Config{BaseURL: "http://example.invalid", DefaultTopic: "alerts"}
	client := ntfy.NewClient(cfg)
	fn := makeGet(client)
	res, _, err := fn(context.Background(), &mcp.CallToolRequest{}, getInput{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected error")
	}
}
