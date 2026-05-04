package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	json "github.com/goccy/go-json"
)

// subagentPayload mirrors the JSON Claude Code pipes to the subagentStatusLine command.
type subagentPayload struct {
	Columns int            `json:"columns"`
	Tasks   []subagentTask `json:"tasks"`
}

type subagentTask struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	Description string `json:"description"`
	Label       string `json:"label"`
	StartTime   string `json:"startTime"`
	TokenCount  int64  `json:"tokenCount"`
	CWD         string `json:"cwd"`
}

// subagentRow is one JSON line written to stdout to override a task's row.
type subagentRow struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

// taskStatusIcon returns the icon and color style for a task's status.
func taskStatusIcon(status string) (icon string, style lipgloss.Style) {
	switch status {
	case "running":
		return "●", styleGreen
	case "completed", "done":
		return "✓", styleGreen
	case "error", "failed":
		return "✗", styleRed
	default:
		return "○", styleGray
	}
}

// formatTaskTokens renders a task's token count for display, e.g. "12.3k tok".
// Returns the empty string for zero or negative counts so callers can omit it.
func formatTaskTokens(n int64) string {
	if n <= 0 {
		return ""
	}
	return formatTokenCount(n) + " tok"
}

// formatTaskElapsed renders the duration since task start as "1h2m" / "5m30s" / "12s".
// Returns the empty string for non-positive durations.
func formatTaskElapsed(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh%dm", h, m)
	} else if m > 0 {
		return fmt.Sprintf("%dm%ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// renderSubagentTask formats one task as a styled row using the given options.
func renderSubagentTask(t subagentTask, opts SubagentRowOptions, now time.Time) string {
	icon, iconStyle := taskStatusIcon(t.Status)

	var parts []string
	parts = append(parts, iconStyle.Render(icon)+" "+styleBold.Render(t.Name))

	if opts.ShowDescription && t.Description != "" {
		desc := []rune(t.Description)
		if len(desc) > taskDescriptionMaxRunes {
			desc = append(desc[:taskDescriptionMaxRunes-1], '…')
		}
		parts = append(parts, styleGray.Render(string(desc)))
	}

	if opts.ShowTokens {
		if tok := formatTaskTokens(t.TokenCount); tok != "" {
			parts = append(parts, tok)
		}
	}

	if opts.ShowElapsed && t.StartTime != "" {
		if start, err := time.Parse(time.RFC3339, t.StartTime); err == nil {
			if elapsed := formatTaskElapsed(now.Sub(start)); elapsed != "" {
				parts = append(parts, styleGray.Render(elapsed))
			}
		}
	}

	return strings.Join(parts, "  ")
}

// parseSubagent decodes the subagent panel JSON payload into its task list.
// Returns nil on parse failure.
func parseSubagent(raw []byte) []subagentTask {
	var payload subagentPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil
	}
	return payload.Tasks
}

// writeSubagentRows emits one JSON-line override per task to w. Tasks with
// empty IDs are skipped (they're returned-as-default by Claude Code).
func writeSubagentRows(w io.Writer, tasks []subagentTask, opts SubagentRowOptions, now time.Time) {
	bw := bufio.NewWriter(w)
	enc := json.NewEncoder(bw)
	for _, t := range tasks {
		if t.ID == "" {
			continue
		}
		_ = enc.Encode(subagentRow{ID: t.ID, Content: renderSubagentTask(t, opts, now)})
	}
	bw.Flush()
}
