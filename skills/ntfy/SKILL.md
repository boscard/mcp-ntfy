---
name: ntfy
description: >-
  Sends push notifications via the mcp-ntfy MCP tools (ntfy_publish and related).
  Use whenever a task finishes (success or failure), the agent needs the user to
  take an action, approve something, answer a question, or when the user asks to
  notify, alert, or message via ntfy.
---

# ntfy notifications

Use the **mcp-ntfy** MCP server to reach the user on phone/desktop via ntfy.

## Mandatory notify moments

Call `ntfy_publish` **before** the final reply when any of these apply:

1. **Task finished** — work the user asked for is done (success or failure).
2. **Action required** — you need the user to approve, decide, answer, log in, run something local, or otherwise unblock you.
3. **Long wait over** — a deploy, test run, build, or similar background wait completed.

Do **not** wait for the user to ask “notify me.” If mcp-ntfy tools are unavailable, continue without notifying (do not invent alternate channels).

Skip notifications for trivial one-shot Q&A with no lasting work (e.g. “what does this function do?”).

## How to publish

Prefer omitting `topic` so the configured default topic is used.

| Situation | `title` | `priority` | `tags` (suggested) |
| --- | --- | --- | --- |
| Success / done | Short outcome | `default` or omit | `white_check_mark` |
| Failed / blocked | What failed | `high` | `x` |
| Needs user action | What you need | `high` | `bell` or `raising_hand` |
| FYI / progress (rare) | Brief status | `low` | `speech_balloon` |

**Message body:** 1–3 short lines — what happened, what (if anything) the user should do next. No secrets, tokens, or full file dumps.

**Optional fields:**

- `click` — useful http(s) URL (PR, CI run, docs).
- `markdown: true` — when the body benefits from simple markdown.

### Examples

Done:

```json
{
  "title": "mcp-ntfy: tests passed",
  "message": "go test ./... clean on main worktree.",
  "tags": ["white_check_mark"]
}
```

Needs action:

```json
{
  "title": "Need approval to push",
  "message": "Branch feat/ntfy-watch is ready. Reply here or approve a push to origin.",
  "priority": "high",
  "tags": ["raising_hand"]
}
```

Failed:

```json
{
  "title": "Build failed",
  "message": "golangci-lint errors in internal/ntfy/client.go. Fixing next unless you want a different approach.",
  "priority": "high",
  "tags": ["x"]
}
```

## Other tools (on request)

| Tool | Use when |
| --- | --- |
| `ntfy_list_messages` | User asks what was sent / recent topic history |
| `ntfy_get_message` | User gives a message id |
| `ntfy_wait_for_messages` | User said a reply is coming soon (timeout 1–60s); do not use as a background daemon |

Incoming ntfy messages do **not** wake an idle session. Only poll/wait when the user asks or as part of an explicit wait loop they requested.

## Rules

- One notification per finish or per distinct “need you” moment — no spam mid-task.
- Never put credentials, private keys, or `.env` contents in a notification.
- If publish fails, mention that briefly in chat and still complete the reply.
- Do not substitute chat-only “I’m done” for a publish when a mandatory notify moment applies and the tool is available.
