# mcp-ntfy

MCP server that lets agents publish and receive messages via [ntfy](https://ntfy.sh/) — the public `ntfy.sh` service or any self-hosted server.

## Features

- **Publish** notifications (title, priority, tags, click URL, markdown, delay)
- **List / get** cached messages (`poll=1`)
- **Wait** briefly on a live JSON stream for incoming messages
- Works with **public or private** ntfy servers
- Auth via **Bearer token** or **HTTP Basic**
- Optional **topic allowlist**
- **YAML config file** and/or environment variables

## Install

### From source

```bash
go install github.com/boscard/mcp-ntfy/cmd/mcp-ntfy@latest
```

### From a release

Download a binary from [GitHub Releases](https://github.com/boscard/mcp-ntfy/releases), unpack it, and put `mcp-ntfy` on your `PATH`.

## Configuration

Settings merge in this order (later wins):

1. Built-in defaults (`base_url` = `https://ntfy.sh`)
2. YAML config file (if found or passed with `--config`)
3. Environment variables (non-empty values override the file)

### Config file

See [`mcp-ntfy.example.yaml`](mcp-ntfy.example.yaml). Search order when `--config` is omitted:

1. `NTFY_CONFIG` (explicit path via env)
2. `./mcp-ntfy.yaml`
3. `./mcp-ntfy.yml`
4. `$XDG_CONFIG_HOME/mcp-ntfy/config.yaml` (default `~/.config/mcp-ntfy/config.yaml`)

```bash
mcp-ntfy --config /path/to/mcp-ntfy.yaml
```

An explicit `--config` path that does not exist is an error. Auto-discovery may find nothing; then only defaults and env are used.

### Environment variables

| Variable | Required | Description |
| --- | --- | --- |
| `NTFY_CONFIG` | no | Path to YAML config (used when `--config` is omitted) |
| `NTFY_BASE_URL` | no | Server base URL (default `https://ntfy.sh`) |
| `NTFY_TOKEN` | no | Access token (`Authorization: Bearer …`) |
| `NTFY_USERNAME` / `NTFY_PASSWORD` | no | Basic auth (do not combine with `NTFY_TOKEN`) |
| `NTFY_DEFAULT_TOPIC` | no | Topic used when a tool omits `topic` |
| `NTFY_ALLOWED_TOPICS` | no | Comma-separated allowlist; if set, other topics are rejected |

Anonymous access is fine for open public topics.

## MCP client setup

### Using a config file (recommended)

```json
{
  "mcpServers": {
    "ntfy": {
      "command": "mcp-ntfy",
      "args": ["--config", "/home/you/.config/mcp-ntfy/config.yaml"]
    }
  }
}
```

### Using environment variables only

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
