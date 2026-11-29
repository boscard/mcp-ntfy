package mcptools

import (
	"context"
	"fmt"
	"strings"

	"github.com/boscard/mcp-ntfy/internal/ntfy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Register adds all ntfy tools to the MCP server.
func Register(server *mcp.Server, client *ntfy.Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "ntfy_publish",
		Description: "Publish a notification to an ntfy topic on the configured public or private server. Use for alerts, status updates, or messages an agent wants a human to see. At least one of message or title is required.",
	}, makePublish(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "ntfy_list_messages",
		Description: "Poll cached messages from an ntfy topic (poll=1). Returns recent message events. Pass since from a previous response (message id, unix timestamp, or duration like 1h) to fetch only newer messages.",
	}, makeList(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "ntfy_get_message",
		Description: "Fetch a single cached ntfy message by id from a topic.",
	}, makeGet(client))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "ntfy_wait_for_messages",
		Description: "Wait on an ntfy JSON stream until one or more messages arrive or timeout (1-60s, default 15). Use when expecting an incoming notification shortly. Prefer ntfy_list_messages for history.",
	}, makeWait(client))
}

type publishInput struct {
	Topic    string   `json:"topic,omitempty" jsonschema:"Topic name. Defaults to NTFY_DEFAULT_TOPIC."`
	Message  string   `json:"message,omitempty" jsonschema:"Notification body."`
	Title    string   `json:"title,omitempty" jsonschema:"Notification title."`
	Priority string   `json:"priority,omitempty" jsonschema:"Priority: 1-5 or min/low/default/high/max/urgent."`
	Tags     []string `json:"tags,omitempty" jsonschema:"Tags (emoji short codes supported by ntfy)."`
	Click    string   `json:"click,omitempty" jsonschema:"URL opened when the notification is tapped (http/https)."`
	Markdown bool     `json:"markdown,omitempty" jsonschema:"If true, render message as Markdown."`
	Delay    string   `json:"delay,omitempty" jsonschema:"Deliver later: duration (30m), unix timestamp, or natural time."`
	Cache    *bool    `json:"cache,omitempty" jsonschema:"If false, do not store the message in the server cache."`
}

type publishOutput struct {
	ID       string   `json:"id"`
	Time     int64    `json:"time"`
	Topic    string   `json:"topic"`
	Message  string   `json:"message,omitempty"`
	Title    string   `json:"title,omitempty"`
	Priority int      `json:"priority,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

func makePublish(client *ntfy.Client) func(context.Context, *mcp.CallToolRequest, publishInput) (*mcp.CallToolResult, publishOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in publishInput) (*mcp.CallToolResult, publishOutput, error) {
		prio, err := ntfy.PriorityString(in.Priority)
		if err != nil {
			return toolErr(err), publishOutput{}, nil
		}
		if in.Click != "" && !strings.HasPrefix(in.Click, "http://") && !strings.HasPrefix(in.Click, "https://") {
			return toolErr(fmt.Errorf("click must be an http or https URL")), publishOutput{}, nil
		}

		resp, err := client.Publish(ctx, ntfy.PublishRequest{
			Topic:    in.Topic,
			Message:  in.Message,
			Title:    in.Title,
			Priority: prio,
			Tags:     in.Tags,
			Click:    in.Click,
			Markdown: in.Markdown,
			Delay:    in.Delay,
			Cache:    in.Cache,
		})
		if err != nil {
			return toolErr(err), publishOutput{}, nil
		}

		out := publishOutput{
			ID:       resp.ID,
			Time:     resp.Time,
			Topic:    resp.Topic,
			Message:  resp.Message,
			Title:    resp.Title,
			Priority: resp.Priority,
			Tags:     resp.Tags,
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: ntfy.FormatPublish(resp)}},
		}, out, nil
	}
}

type listInput struct {
	Topic     string   `json:"topic,omitempty" jsonschema:"Topic name. Defaults to NTFY_DEFAULT_TOPIC."`
	Since     string   `json:"since,omitempty" jsonschema:"Replay cursor: all, latest, message id, unix timestamp, or duration (e.g. 24h). Defaults to server default (all)."`
	Title     string   `json:"title,omitempty" jsonschema:"Exact title filter."`
	Message   string   `json:"message,omitempty" jsonschema:"Exact message body filter."`
	Priority  []string `json:"priority,omitempty" jsonschema:"Include messages matching any of these priorities."`
	Tags      []string `json:"tags,omitempty" jsonschema:"Require all of these tags."`
	Scheduled bool     `json:"scheduled,omitempty" jsonschema:"Also include delayed messages not yet delivered."`
	Limit     int      `json:"limit,omitempty" jsonschema:"Max messages to return (keeps the newest). Default unlimited up to cache."`
}

type listOutput struct {
	Messages  []ntfy.Message `json:"messages"`
	Count     int            `json:"count"`
	NextSince string         `json:"next_since,omitempty"`
}

func makeList(client *ntfy.Client) func(context.Context, *mcp.CallToolRequest, listInput) (*mcp.CallToolResult, listOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in listInput) (*mcp.CallToolResult, listOutput, error) {
		msgs, err := client.Poll(ctx, ntfy.PollOptions{
			Topic:     in.Topic,
			Since:     in.Since,
			Title:     in.Title,
			Message:   in.Message,
			Priority:  in.Priority,
			Tags:      in.Tags,
			Scheduled: in.Scheduled,
			Limit:     in.Limit,
		})
		if err != nil {
			return toolErr(err), listOutput{}, nil
		}
		out := listOutput{Messages: msgs, Count: len(msgs)}
		if len(msgs) > 0 {
			out.NextSince = msgs[len(msgs)-1].ID
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: ntfy.FormatMessages(msgs)}},
		}, out, nil
	}
}

type getInput struct {
	ID    string `json:"id" jsonschema:"required,12-character message id"`
	Topic string `json:"topic,omitempty" jsonschema:"Topic name. Defaults to NTFY_DEFAULT_TOPIC."`
}

type getOutput struct {
	Found   bool          `json:"found"`
	Message *ntfy.Message `json:"message,omitempty"`
}

func makeGet(client *ntfy.Client) func(context.Context, *mcp.CallToolRequest, getInput) (*mcp.CallToolResult, getOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in getInput) (*mcp.CallToolResult, getOutput, error) {
		if strings.TrimSpace(in.ID) == "" {
			return toolErr(fmt.Errorf("id is required")), getOutput{}, nil
		}
		msgs, err := client.Poll(ctx, ntfy.PollOptions{
			Topic: in.Topic,
			ID:    in.ID,
			Since: "all",
		})
		if err != nil {
			return toolErr(err), getOutput{}, nil
		}
		if len(msgs) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "message not found in cache (expired or wrong topic)"}},
			}, getOutput{Found: false}, nil
		}
		m := msgs[0]
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: ntfy.FormatMessages([]ntfy.Message{m})}},
		}, getOutput{Found: true, Message: &m}, nil
	}
}

type waitInput struct {
	Topic   string `json:"topic,omitempty" jsonschema:"Topic name. Defaults to NTFY_DEFAULT_TOPIC."`
	Since   string `json:"since,omitempty" jsonschema:"Optional since cursor before waiting for new messages."`
	Timeout int    `json:"timeout,omitempty" jsonschema:"Seconds to wait (1-60). Default 15."`
	Limit   int    `json:"limit,omitempty" jsonschema:"Max messages to collect before returning (1-50). Default 1."`
}

type waitOutput struct {
	Messages []ntfy.Message `json:"messages"`
	Count    int            `json:"count"`
	TimedOut bool           `json:"timed_out"`
}

func makeWait(client *ntfy.Client) func(context.Context, *mcp.CallToolRequest, waitInput) (*mcp.CallToolResult, waitOutput, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in waitInput) (*mcp.CallToolResult, waitOutput, error) {
		msgs, err := client.Wait(ctx, ntfy.WaitOptions{
			Topic:   in.Topic,
			Since:   in.Since,
			Timeout: in.Timeout,
			Limit:   in.Limit,
		})
		if err != nil {
			return toolErr(err), waitOutput{}, nil
		}
		out := waitOutput{
			Messages: msgs,
			Count:    len(msgs),
			TimedOut: len(msgs) == 0,
		}
		text := ntfy.FormatMessages(msgs)
		if out.TimedOut {
			text = "timed out waiting for messages (none received)"
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: text}},
		}, out, nil
	}
}

func toolErr(err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
	}
}
