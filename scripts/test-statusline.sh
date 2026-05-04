#!/bin/bash
set -euo pipefail

# Sends mock Claude Code status-line JSON to the binary for visual testing.
# Edit the values below to test different states.

BINARY="${1:-./bin/cc-statusline}"

if [[ ! -x "$BINARY" ]]; then
  echo "Binary not found: $BINARY — run 'just build' first." >&2
  exit 1
fi

NOW=$(date +%s)

echo "{
  \"model\":          { \"id\": \"claude-sonnet-4-6\", \"display_name\": \"Sonnet 4.6\" },
  \"session_id\":     \"test-session-abc\",
  \"session_name\":   \"my-project\",
  \"context_window\": { \"total_input_tokens\": 15234, \"total_output_tokens\": 4521, \"context_window_size\": 200000, \"used_percentage\": 25 },
  \"cost\":           { \"total_cost_usd\": 0.0123 },
  \"effort\":         { \"level\": \"high\" },
  \"thinking\":       { \"enabled\": false },
  \"rate_limits\":    { \"five_hour\": { \"used_percentage\": 23.5, \"resets_at\": $((NOW + 7200)) },
                       \"seven_day\": { \"used_percentage\": 41.2, \"resets_at\": $((NOW + 432000)) } },
  \"agent\":          { \"name\": \"\" },
  \"worktree\":       { \"name\": \"\", \"branch\": \"\" },
  \"vim\":            { \"mode\": \"\" }
}" | "$BINARY"
