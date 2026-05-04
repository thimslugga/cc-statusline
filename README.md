# cc-statusline

A status line + subagent panel renderer for Claude Code. Reads the JSON Claude
Code pipes via stdin (v2.1.80+) and renders a colored, configurable status line
with gradient progress bars.

## Features

- Renders both the primary `statusLine` and the `subagentStatusLine` panel from
  a single binary — auto-detects which mode it's running in
- Gradient progress bars (green → yellow → red) for rate limits and context window
- Configurable layout via YAML (`~/.claude/cc-statusline.yml`) — choose which
  items appear and in what order
- Reset countdowns for the 5-hour and 7-day usage windows
- Optional fields: session cost, effort level, thinking indicator, vim mode,
  agent name, git worktree
- Zero-config defaults work out of the box

## Installation

### Quick install (Linux / macOS / Windows WSL)

```bash
curl -fsSL https://raw.githubusercontent.com/thimslugga/cc-statusline/main/scripts/install.sh | bash
```

Installs the binary to `~/.local/bin/cc-statusline` and adds both `statusLine`
and `subagentStatusLine` entries to `~/.claude/settings.json`.

### Manual download

Pick your platform from [Releases](https://github.com/thimslugga/cc-statusline/releases):

| Platform | Binary |
|----------|--------|
| Linux (x64) | `cc-statusline-linux-amd64` |
| Linux (ARM64) | `cc-statusline-linux-arm64` |
| macOS (Intel) | `cc-statusline-darwin-amd64` |
| macOS (Apple Silicon) | `cc-statusline-darwin-arm64` |
| Windows (x64) | `cc-statusline-windows-amd64.exe` |

Drop it anywhere on your `$PATH` and point `~/.claude/settings.json` at it
(see Configuration below).

### From source

```bash
git clone https://github.com/thimslugga/cc-statusline.git
cd cc-statusline
just install-local
```

## Configuration

### settings.json

Add to `~/.claude/settings.json`. Both modes use the same binary:

```json
{
  "statusLine": {
    "type": "command",
    "command": "/Users/YOU/.local/bin/cc-statusline"
  },
  "subagentStatusLine": {
    "type": "command",
    "command": "/Users/YOU/.local/bin/cc-statusline"
  }
}
```

> **Note:** Use absolute paths. Claude Code does not expand `~` in the
> `command` field.

### YAML layout config (optional)

Create `~/.claude/cc-statusline.yml` (or `cc-statusline.yaml`, or per-project
at `<cwd>/.claude/cc-statusline.yml`) to control what's shown and in what order:

```yaml
bar_width: 10

status_line:
  - name: session
    show_tokens: true
    show_cost: false
    show_effort: false
    show_thinking: false
  - name: agent
  - name: five_hour
    show_timer: true
  - name: seven_day
    show_timer: true
  # - name: worktree
  # - name: vim_mode

subagent_status_line:
  show_description: true
  show_tokens: true
  show_elapsed: true
```

Items are rendered left-to-right in the order listed. Remove an item to hide
it. See `cc-statusline.example.yml` for the full set of options.

Per-project configs override the global config; both override built-in defaults.

## Output

### Primary status line (one row)

```
Sonnet 4.6 ▌▌░░░░░░░░ 25% (50k/200k) │ 5h ▌▌░░░░░░░░ 23% ⏱ 1h59m │ 7d ▌▌▌▌░░░░░░ 41% ⏱ 5d
```

| Item | Description |
|------|-------------|
| `Sonnet 4.6` | Model name |
| `▌▌░░░░░░░░ 25% (50k/200k)` | Context window usage |
| `5h ▌▌░░░░░░░░ 23% ⏱ 1h59m` | 5-hour usage window + reset countdown |
| `7d ▌▌▌▌░░░░░░ 41% ⏱ 5d` | 7-day usage window + reset countdown |

When run before Claude Code has pushed any data, placeholders appear:

```
-- ░░░░░░░░░░ -- │ 5h ░░░░░░░░░░ -- │ 7d ░░░░░░░░░░ --
```

### Subagent panel (one row per active agent)

```
● security-reviewer  Reviewing auth middleware  12.3k tok  2m
✓ test-writer        Writing unit tests          8.9k tok  5m
✗ code-reviewer      Failed: context limit       200k tok  1m
```

## Color thresholds

| Usage | Bar | Label |
|-------|-----|-------|
| < 70% | Green-tinted gradient | Green |
| 70–90% | Yellow-tinted gradient | Yellow |
| > 90% | Red-tinted gradient | Red |

## How it works

Claude Code (v2.1.80+) invokes the configured `statusLine` and
`subagentStatusLine` commands once per refresh tick, piping a JSON payload
on stdin. The binary parses the payload and writes the rendered output to
stdout.

For the primary status line, the rendered string is printed once.
For the subagent panel, one JSON line per task is written, in the format
`{"id": "...", "content": "..."}`, which Claude Code uses to override
each task's row in the panel.

The same binary handles both modes by inspecting the top-level keys of the
incoming JSON (`tasks` → subagent mode; `rate_limits` → statusline mode).

## Testing locally

Pipe an example payload to the binary to preview the rendering without
running Claude Code:

```bash
just test-render            # primary status line
just test-render-subagent   # subagent panel
```

Or feed your own JSON: `cat payload.json | ./bin/cc-statusline`.

## Requirements

- Claude Code **v2.1.80+** (older versions don't pipe rate limits via stdin)
- Go **1.26+** (only for building from source)

## License

MIT
