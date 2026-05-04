package main

import "strings"

// Session holds the model name, context window usage, and session metadata
// sourced from the Claude Code stdin push.
type Session struct {
	Model       string
	DisplayName string // friendly name from stdin (e.g. "Sonnet 4.6")
	ContextUsed int64
	ContextMax  int64
	// ContextPctServer is the server-computed usage percentage from stdin.
	// When non-zero it takes precedence over the locally derived value.
	ContextPctServer float64
	TotalCostUSD     float64
	EffortLevel      string // "low" | "medium" | "high" | ""
	ThinkingEnabled  bool
	VimMode          string // "NORMAL" | "INSERT" | "" etc.
	AgentName        string
	WorktreeName     string
}

// ContextPct returns context usage as a 0–100 percentage.
// Prefers the server-provided value when available.
func (s Session) ContextPct() float64 {
	if s.ContextPctServer > 0 {
		return s.ContextPctServer
	}
	if s.ContextMax == 0 {
		return 0
	}
	return float64(s.ContextUsed) / float64(s.ContextMax) * 100
}

// knownModelFamilies enumerates the family-name tokens that appear in
// Claude model IDs (e.g. "claude-sonnet-4-6"). Listed here to drive
// the modelDisplayName lookup below.
var knownModelFamilies = map[string]bool{
	"mythos": true,
	"opus":   true,
	"sonnet": true,
	"haiku":  true,
}

// modelDisplayName converts a model ID to a human-readable name matching
// the display_name field Claude Code sends via stdin (e.g. "Sonnet 4.6").
//
// New format: claude-{family}-{major}-{minor}[-{date}] → "Sonnet 4.6"
// Old format: claude-{major}-{minor}-{family}[-{date}] → "Claude 3.5 Sonnet"
func modelDisplayName(id string) string {
	parts := strings.Split(id, "-")
	if len(parts) > 0 && parts[0] == "claude" {
		parts = parts[1:]
	}
	if len(parts) < 3 {
		return id
	}
	title := func(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
	if knownModelFamilies[parts[0]] {
		return title(parts[0]) + " " + parts[1] + "." + parts[2]
	}
	if knownModelFamilies[parts[2]] {
		return "Claude " + parts[0] + "." + parts[1] + " " + title(parts[2])
	}
	return strings.TrimPrefix(id, "claude-")
}
