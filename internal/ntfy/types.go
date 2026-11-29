package ntfy

// Message is a ntfy JSON stream / poll message object.
type Message struct {
	ID         string         `json:"id"`
	Time       int64          `json:"time"`
	Expires    int64          `json:"expires,omitempty"`
	Event      string         `json:"event"`
	Topic      string         `json:"topic"`
	Message    string         `json:"message,omitempty"`
	Title      string         `json:"title,omitempty"`
	Tags       []string       `json:"tags,omitempty"`
	Priority   int            `json:"priority,omitempty"`
	Click      string         `json:"click,omitempty"`
	Attachment *Attachment    `json:"attachment,omitempty"`
	Actions    []any          `json:"actions,omitempty"`
	Extra      map[string]any `json:"-"`
}

// Attachment describes a file attached to a notification.
type Attachment struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Type    string `json:"type,omitempty"`
	Size    int64  `json:"size,omitempty"`
	Expires int64  `json:"expires,omitempty"`
}

// PublishRequest holds fields for publishing a notification.
type PublishRequest struct {
	Topic    string
	Message  string
	Title    string
	Priority string
	Tags     []string
	Click    string
	Markdown bool
	Delay    string
	Cache    *bool
}

// PublishResponse is the JSON body returned by a successful publish.
type PublishResponse struct {
	ID       string   `json:"id"`
	Time     int64    `json:"time"`
	Expires  int64    `json:"expires,omitempty"`
	Event    string   `json:"event"`
	Topic    string   `json:"topic"`
	Message  string   `json:"message,omitempty"`
	Title    string   `json:"title,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	Priority int      `json:"priority,omitempty"`
}

// PollOptions controls a poll=1 request.
type PollOptions struct {
	Topic     string
	Since     string
	ID        string
	Title     string
	Message   string
	Priority  []string
	Tags      []string
	Scheduled bool
	Limit     int
}

// WaitOptions controls a short-lived JSON stream subscription.
type WaitOptions struct {
	Topic   string
	Since   string
	Timeout int // seconds
	Limit   int
}
