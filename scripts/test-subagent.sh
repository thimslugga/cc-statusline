#!/bin/bash
set -euo pipefail

# Sends mock Claude Code subagentStatusLine JSON to the binary for visual testing.
# Edit the tasks array below to test different agent states.

BINARY="${1:-./bin/cc-statusline}"

if [[ ! -x "$BINARY" ]]; then
  echo "Binary not found: $BINARY — run 'just build' first." >&2
  exit 1
fi

NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

echo "{
  \"columns\": 120,
  \"tasks\": [
    {
      \"id\":          \"task-001\",
      \"name\":        \"security-reviewer\",
      \"type\":        \"agent\",
      \"status\":      \"running\",
      \"description\": \"Reviewing authentication middleware for vulnerabilities\",
      \"startTime\":   \"$NOW\",
      \"tokenCount\":  12345,
      \"cwd\":         \"/workspace/myproject\"
    },
    {
      \"id\":          \"task-002\",
      \"name\":        \"test-writer\",
      \"type\":        \"agent\",
      \"status\":      \"completed\",
      \"description\": \"Writing unit tests for user service\",
      \"startTime\":   \"$NOW\",
      \"tokenCount\":  8900,
      \"cwd\":         \"/workspace/myproject\"
    },
    {
      \"id\":          \"task-003\",
      \"name\":        \"code-reviewer\",
      \"type\":        \"agent\",
      \"status\":      \"error\",
      \"description\": \"Failed: context limit exceeded\",
      \"startTime\":   \"$NOW\",
      \"tokenCount\":  200000,
      \"cwd\":         \"/workspace/myproject\"
    }
  ]
}" | "$BINARY"
