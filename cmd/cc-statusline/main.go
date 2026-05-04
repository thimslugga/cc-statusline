package main

import (
	"fmt"
	"io"
	"os"
	"time"

	json "github.com/goccy/go-json"
	"github.com/mattn/go-isatty"
)

func main() {
	cwd, _ := os.Getwd()

	// TTY: running directly in a terminal rather than piped from Claude Code.
	// Render placeholder bars so the layout is visible immediately.
	if isatty.IsTerminal(os.Stdin.Fd()) || isatty.IsCygwinTerminal(os.Stdin.Fd()) {
		cfg := loadConfig(cwd)
		fmt.Println(renderStatusLine(&RateLimits{}, nil, cfg, time.Now()))
		return
	}

	raw, err := io.ReadAll(os.Stdin)
	if err != nil || len(raw) == 0 {
		return
	}

	// Detect mode: subagent payloads carry a "tasks" key; statusLine carries "rate_limits".
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return
	}

	cfg := loadConfig(cwd)

	if _, isSubagent := probe["tasks"]; isSubagent {
		writeSubagentRows(os.Stdout, parseSubagent(raw), *cfg.SubagentStatusLine, time.Now())
		return
	}

	limits, session := parseStatusLine(raw)
	if limits == nil {
		limits = &RateLimits{} // placeholder until real data arrives
	}
	fmt.Println(renderStatusLine(limits, session, cfg, time.Now()))
}
