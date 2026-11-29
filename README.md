# mcp-ntfy

MCP server that lets agents publish and receive messages via [ntfy](https://ntfy.sh/) — the public `ntfy.sh` service or any self-hosted server.

## Features

- **Publish** notifications (title, priority, tags, click URL, markdown, delay)
- **List / get** cached messages (`poll=1`)
- **Wait** briefly on a live JSON stream for incoming messages
- Works with **public or private** ntfy servers
- Auth via **Bearer token** or **HTTP Basic**
- Optional **topic allowlist**

## Install

### From source

```bash
go install github.com/boscard/mcp-ntfy/cmd/mcp-ntfy@latest
```

### From a release

Download a binary from [GitHub Releases](https://github.com/boscard/mcp-ntfy/releases), unpack it, and put `mcp-ntfy` on your `PATH`.

## Configuration

| Variable | Required | Description |
| --- | --- | --- |
| `NTFY_BASE_URL` | no | Server base URL (default `https://ntfy.sh`) |
| `NTFY_TOKEN` | no | Access token (`Authorization: Bearer …`) |
| `NTFY_USERNAME` / `NTFY_PASSWORD` | no | Basic auth (do not combine with `NTFY_TOKEN`) |
| `NTFY_DEFAULT_TOPIC` | no | Topic used when a tool omits `topic` |
| `NTFY_ALLOWED_TOPICS` | no | Comma-separated allowlist; if set, other topics are rejected |

Anonymous access is fine for open public topics.

## MCP client setup

### Cursor / Claude Desktop (`mcp.json`)

```json
{
  "mcpServers": {
    "ntfy": {
      "command": "mcp-ntfy",
      "env": {
        "NTFY_BASE_URL": "https://ntfy.sh",
        "NTFY_DEFAULT_TOPIC": "your-unguesable-topic",
        "NTFY_TOKEN": ""
      }
    }
  }
}
```

For a private server:

```json
{
  "mcpServers": {
    "ntfy": {
      "command": "mcp-ntfy",
      "env": {
        "NTFY_BASE_URL": "https://ntfy.example.com",
        "NTFY_TOKEN": "tk_...",
        "NTFY_DEFAULT_TOPIC": "alerts",
        "NTFY_ALLOWED_TOPICS": "alerts,deploys"
      }
    }
  }
}
```

## Tools

| Tool | Description |
| --- | --- |
| `ntfy_publish` | Send a notification to a topic |
| `ntfy_list_messages` | Poll cached messages (`since` cursor supported) |
| `ntfy_get_message` | Fetch one cached message by id |
| `ntfy_wait_for_messages` | Block up to 1–60s for new stream messages |

## Development

```bash
go test ./...
go build -o mcp-ntfy ./cmd/mcp-ntfy
```

## CI/CD security

CI runs on:

- pushes to `main`
- pull requests from **this repository**
- **fork** pull requests only after a maintainer adds the `ok-to-test` label

After a fork CI run, the `ok-to-test` label is removed so new commits need a fresh approval.

### Required GitHub setting

Because a malicious fork can rewrite workflow files in its branch, also enable:

**Settings → Actions → General → Fork pull request workflows from outside collaborators → Require approval for all outside collaborators**

Release builds run only on version tags (`v*`) via GoReleaser — never from pull requests.

## License

MIT
