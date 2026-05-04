package main

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/lipgloss/v2"
	json "github.com/goccy/go-json"
)

// RateLimitBucket holds a single usage window's fill percentage and reset time.
type RateLimitBucket struct {
	Pct      float64
	ResetsAt time.Time
}

// RateLimits holds the 5-hour and 7-day usage windows.
type RateLimits struct {
	FiveHour RateLimitBucket
	SevenDay RateLimitBucket
}

// statusLinePayload mirrors the full JSON schema Claude Code (v2.1.80+) injects
// on every status-line invocation via stdin.
type statusLinePayload struct {
	CWD         string `json:"cwd"`
	SessionID   string `json:"session_id"`
	SessionName string `json:"session_name"`
	Model       struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Workspace struct {
		GitWorktree string `json:"git_worktree"`
	} `json:"workspace"`
	Version string `json:"version"`
	Cost    struct {
		TotalCostUSD float64 `json:"total_cost_usd"`
	} `json:"cost"`
	ContextWindow struct {
		TotalInputTokens  int64   `json:"total_input_tokens"`
		TotalOutputTokens int64   `json:"total_output_tokens"`
		ContextWindowSize int64   `json:"context_window_size"`
		UsedPercentage    float64 `json:"used_percentage"`
	} `json:"context_window"`
	ExceedsTokens bool `json:"exceeds_200k_tokens"`
	Effort        struct {
		Level string `json:"level"`
	} `json:"effort"`
	Thinking struct {
		Enabled bool `json:"enabled"`
	} `json:"thinking"`
	RateLimits struct {
		FiveHour statusLineBucket `json:"five_hour"`
		SevenDay statusLineBucket `json:"seven_day"`
	} `json:"rate_limits"`
	Vim struct {
		Mode string `json:"mode"`
	} `json:"vim"`
	Agent struct {
		Name string `json:"name"`
	} `json:"agent"`
	Worktree struct {
		Name   string `json:"name"`
		Branch string `json:"branch"`
	} `json:"worktree"`
}

type statusLineBucket struct {
	UsedPercentage float64 `json:"used_percentage"`
	ResetsAt       float64 `json:"resets_at"` // Unix timestamp
}

// parseStatusLine decodes the statusLine JSON payload into rate limits and session
// data. Returns (nil, nil) when the payload lacks rate-limit data.
func parseStatusLine(raw []byte) (*RateLimits, *Session) {
	var p statusLinePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, nil
	}

	if p.RateLimits.FiveHour.ResetsAt == 0 {
		return nil, nil
	}

	limits := &RateLimits{
		FiveHour: RateLimitBucket{
			Pct:      p.RateLimits.FiveHour.UsedPercentage,
			ResetsAt: time.Unix(int64(p.RateLimits.FiveHour.ResetsAt), 0).UTC(),
		},
		SevenDay: RateLimitBucket{
			Pct:      p.RateLimits.SevenDay.UsedPercentage,
			ResetsAt: time.Unix(int64(p.RateLimits.SevenDay.ResetsAt), 0).UTC(),
		},
	}

	var session *Session
	if p.Model.ID != "" {
		cw := p.ContextWindow
		// Derive the displayed token count from the server's used_percentage rather
		// than the cumulative session totals, which grow unbounded across turns and
		// can far exceed the context window size.
		contextUsed := int64(cw.UsedPercentage / 100.0 * float64(cw.ContextWindowSize))
		session = &Session{
			Model:            p.Model.ID,
			DisplayName:      p.Model.DisplayName,
			ContextUsed:      contextUsed,
			ContextMax:       cw.ContextWindowSize,
			ContextPctServer: cw.UsedPercentage,
			TotalCostUSD:     p.Cost.TotalCostUSD,
			EffortLevel:      p.Effort.Level,
			ThinkingEnabled:  p.Thinking.Enabled,
			VimMode:          p.Vim.Mode,
			AgentName:        p.Agent.Name,
			WorktreeName:     p.Worktree.Name,
		}
	}

	return limits, session
}

// progressBar renders a fill bar `width` cells wide, colored from green at 0%
// to red at 100% via gradientEndColor.
func progressBar(percent float64, width int) string {
	if percent > 100 {
		percent = 100
	}
	if percent < 0 {
		percent = 0
	}
	prog := progress.New(
		progress.WithColors(colorGreen, lipgloss.Color(gradientEndColor(percent))),
		progress.WithWidth(width),
		progress.WithoutPercentage(),
	)
	return prog.ViewAs(percent / 100)
}

// renderRateLimit formats a rate-limit item (5h or 7d). When the bucket has
// no data yet (zero ResetsAt), it renders an empty bar with "--" and omits
// the reset timer.
func renderRateLimit(label string, b RateLimitBucket, barWidth int, showTimer bool, now time.Time) string {
	pending := b.ResetsAt.IsZero()
	pctLabel := labelStyle(b.Pct).Render(fmt.Sprintf("%d%%", int(b.Pct)))
	if pending {
		pctLabel = "--"
	}
	s := fmt.Sprintf("%s %s %s", label, progressBar(b.Pct, barWidth), pctLabel)
	if showTimer && !pending {
		s += " ⏱ " + formatDuration(b.ResetsAt.Sub(now))
	}
	return s
}

// renderSession formats the session item: model name + context bar, plus
// optional sub-fields (tokens, cost, effort, thinking) per `item`. When `s`
// is nil (no stdin data yet) it renders a placeholder.
func renderSession(s *Session, item StatusLineItem, barWidth int) string {
	if s == nil {
		return fmt.Sprintf("-- %s --", progressBar(0, barWidth))
	}

	ctxPct := s.ContextPct()
	name := s.DisplayName
	if name == "" {
		name = modelDisplayName(s.Model)
	}
	out := fmt.Sprintf("%s %s %s",
		styleBold.Render(name),
		progressBar(ctxPct, barWidth),
		labelStyle(ctxPct).Render(fmt.Sprintf("%d%%", int(ctxPct))),
	)
	if item.ShowTokens {
		out += fmt.Sprintf(" (%s/%s)", formatTokenCount(s.ContextUsed), formatTokenCount(s.ContextMax))
	}
	if item.ShowCost {
		if cost := formatCost(s.TotalCostUSD); cost != "" {
			out += " " + cost
		}
	}
	if item.ShowEffort && s.EffortLevel != "" {
		out += " " + s.EffortLevel
	}
	if item.ShowThinking && s.ThinkingEnabled {
		out += " thinking"
	}
	return out
}

// renderStatusLine joins each enabled item with a vertical separator.
// Items that have no data to show (e.g. agent name when not in an agent)
// are omitted entirely.
func renderStatusLine(limits *RateLimits, session *Session, cfg Config, now time.Time) string {
	barWidth := *cfg.BarWidth
	var parts []string

	for _, item := range cfg.StatusLine {
		var s string
		switch item.Name {
		case "five_hour":
			s = renderRateLimit("5h", limits.FiveHour, barWidth, item.ShowTimer, now)
		case "seven_day":
			s = renderRateLimit("7d", limits.SevenDay, barWidth, item.ShowTimer, now)
		case "session":
			s = renderSession(session, item, barWidth)
		case "agent":
			if session == nil || session.AgentName == "" {
				continue
			}
			s = "[" + session.AgentName + "]"
		case "worktree":
			if session == nil || session.WorktreeName == "" {
				continue
			}
			s = "wt:" + session.WorktreeName
		case "vim_mode":
			if session == nil || session.VimMode == "" {
				continue
			}
			s = session.VimMode
		default:
			continue
		}
		parts = append(parts, s)
	}

	return strings.Join(parts, " │ ")
}
