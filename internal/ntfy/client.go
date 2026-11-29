package ntfy

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/boscard/mcp-ntfy/internal/config"
)

// Client talks to a ntfy server (public or self-hosted).
type Client struct {
	cfg        *config.Config
	httpClient *http.Client
}

// NewClient creates a Client using the given config.
func NewClient(cfg *config.Config) *Client {
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 0, // per-request contexts control deadlines
		},
	}
}

// Publish sends a notification to a topic.
func (c *Client) Publish(ctx context.Context, req PublishRequest) (*PublishResponse, error) {
	topic, err := c.cfg.ResolveTopic(req.Topic)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Message) == "" && strings.TrimSpace(req.Title) == "" {
		return nil, fmt.Errorf("at least one of message or title is required")
	}

	u, err := url.JoinPath(c.cfg.BaseURL, topic)
	if err != nil {
		return nil, fmt.Errorf("build publish URL: %w", err)
	}

	body := req.Message
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "text/plain; charset=utf-8")
	if req.Title != "" {
		httpReq.Header.Set("Title", req.Title)
	}
	if req.Priority != "" {
		httpReq.Header.Set("Priority", req.Priority)
	}
	if len(req.Tags) > 0 {
		httpReq.Header.Set("Tags", strings.Join(req.Tags, ","))
	}
	if req.Click != "" {
		httpReq.Header.Set("Click", req.Click)
	}
	if req.Markdown {
		httpReq.Header.Set("Markdown", "yes")
	}
	if req.Delay != "" {
		httpReq.Header.Set("Delay", req.Delay)
	}
	if req.Cache != nil && !*req.Cache {
		httpReq.Header.Set("Cache", "no")
	}
	c.applyAuth(httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("publish request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read publish response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("publish failed: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var out PublishResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("decode publish response: %w", err)
	}
	return &out, nil
}

// Poll fetches cached messages and closes the connection.
func (c *Client) Poll(ctx context.Context, opts PollOptions) ([]Message, error) {
	topic, err := c.cfg.ResolveTopic(opts.Topic)
	if err != nil {
		return nil, err
	}

	u, err := url.Parse(c.cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	u = u.JoinPath(topic, "json")
	q := u.Query()
	q.Set("poll", "1")
	if opts.Since != "" {
		q.Set("since", opts.Since)
	}
	if opts.ID != "" {
		q.Set("id", opts.ID)
	}
	if opts.Title != "" {
		q.Set("title", opts.Title)
	}
	if opts.Message != "" {
		q.Set("message", opts.Message)
	}
	if len(opts.Priority) > 0 {
		q.Set("priority", strings.Join(opts.Priority, ","))
	}
	if len(opts.Tags) > 0 {
		q.Set("tags", strings.Join(opts.Tags, ","))
	}
	if opts.Scheduled {
		q.Set("scheduled", "1")
	}
	u.RawQuery = q.Encode()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	c.applyAuth(httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("poll request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		return nil, fmt.Errorf("poll failed: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	msgs, err := readMessageStream(resp.Body)
	if err != nil {
		return nil, err
	}

	// Keep only message events; open/keepalive are irrelevant for poll.
	out := make([]Message, 0, len(msgs))
	for _, m := range msgs {
		if m.Event == "message" || m.Event == "" {
			out = append(out, m)
		}
	}
	if opts.Limit > 0 && len(out) > opts.Limit {
		out = out[len(out)-opts.Limit:]
	}
	return out, nil
}

// Wait opens a JSON stream until messages arrive or the timeout elapses.
func (c *Client) Wait(ctx context.Context, opts WaitOptions) ([]Message, error) {
	topic, err := c.cfg.ResolveTopic(opts.Topic)
	if err != nil {
		return nil, err
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 15
	}
	if timeout > 60 {
		timeout = 60
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}

	waitCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	u, err := url.Parse(c.cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	u = u.JoinPath(topic, "json")
	q := u.Query()
	if opts.Since != "" {
		q.Set("since", opts.Since)
	}
	u.RawQuery = q.Encode()

	httpReq, err := http.NewRequestWithContext(waitCtx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	c.applyAuth(httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if waitCtx.Err() != nil {
			return []Message{}, nil
		}
		return nil, fmt.Errorf("wait request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		return nil, fmt.Errorf("wait failed: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	out := make([]Message, 0, limit)
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var m Message
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			continue
		}
		if m.Event != "message" {
			continue
		}
		out = append(out, m)
		if len(out) >= limit {
			break
		}
	}
	if err := scanner.Err(); err != nil && waitCtx.Err() == nil {
		return out, fmt.Errorf("read wait stream: %w", err)
	}
	return out, nil
}

func (c *Client) applyAuth(req *http.Request) {
	if c.cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
		return
	}
	if c.cfg.Username != "" {
		req.SetBasicAuth(c.cfg.Username, c.cfg.Password)
	}
}

func readMessageStream(r io.Reader) ([]Message, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var out []Message
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var m Message
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			return nil, fmt.Errorf("decode message line: %w", err)
		}
		out = append(out, m)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read message stream: %w", err)
	}
	return out, nil
}

// FormatMessages returns a compact JSON string for tool output.
func FormatMessages(msgs []Message) string {
	if len(msgs) == 0 {
		return "[]"
	}
	b, err := json.MarshalIndent(msgs, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", msgs)
	}
	return string(b)
}

// FormatPublish returns a compact JSON string for a publish response.
func FormatPublish(resp *PublishResponse) string {
	b, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", resp)
	}
	return string(b)
}

// PriorityString validates or normalizes a priority value.
func PriorityString(p string) (string, error) {
	p = strings.TrimSpace(strings.ToLower(p))
	if p == "" {
		return "", nil
	}
	switch p {
	case "1", "2", "3", "4", "5", "min", "low", "default", "high", "max", "urgent":
		return p, nil
	default:
		if _, err := strconv.Atoi(p); err == nil {
			return "", fmt.Errorf("priority must be 1-5 or min/low/default/high/max/urgent")
		}
		return "", fmt.Errorf("invalid priority %q", p)
	}
}
