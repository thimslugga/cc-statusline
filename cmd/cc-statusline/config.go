package main

import (
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
)

// Tunable defaults applied when the YAML config doesn't set them explicitly.
const (
	barWidthDefault         = 10 // progress-bar width in characters
	pctYellowThreshold      = 70 // %: at or above this, label turns yellow
	pctRedThreshold         = 90 // %: at or above this, label turns red
	taskDescriptionMaxRunes = 50 // max display width of a subagent task description
)

// StatusLineItem describes one entry in the primary status line. The Name
// field selects which logical group from the Claude Code stdin schema
// the entry renders, and the Show* fields toggle that entry's sub-fields.
//
// Supported names and their relevant sub-options:
//
//	five_hour   — 5-hour usage window        (show_timer)
//	seven_day   — 7-day usage window         (show_timer)
//	session     — model + context bar        (show_tokens, show_cost, show_effort, show_thinking)
//	agent       — agent name (hidden when absent)
//	worktree    — worktree name (hidden when absent)
//	vim_mode    — vim mode indicator (hidden when absent)
type StatusLineItem struct {
	Name         string `yaml:"name"`
	ShowTimer    bool   `yaml:"show_timer"`    // five_hour, seven_day: append reset countdown
	ShowTokens   bool   `yaml:"show_tokens"`   // session: append raw token counts
	ShowCost     bool   `yaml:"show_cost"`     // session: append total_cost_usd
	ShowEffort   bool   `yaml:"show_effort"`   // session: append effort level
	ShowThinking bool   `yaml:"show_thinking"` // session: append thinking indicator
}

// SubagentRowOptions controls what each row in the subagent panel shows.
type SubagentRowOptions struct {
	ShowDescription bool `yaml:"show_description"`
	ShowTokens      bool `yaml:"show_tokens"`
	ShowElapsed     bool `yaml:"show_elapsed"`
}

// Config is the full runtime configuration.
type Config struct {
	BarWidth           *int                `yaml:"bar_width"`
	StatusLine         []StatusLineItem    `yaml:"status_line"`
	SubagentStatusLine *SubagentRowOptions `yaml:"subagent_status_line"`
}

func defaultStatusLineItems() []StatusLineItem {
	return []StatusLineItem{
		{Name: "five_hour", ShowTimer: true},
		{Name: "seven_day", ShowTimer: true},
		{Name: "session", ShowTokens: true},
		{Name: "agent"},
		{Name: "worktree"},
		{Name: "vim_mode"},
	}
}

func defaultSubagentRowOptions() *SubagentRowOptions {
	return &SubagentRowOptions{
		ShowDescription: true,
		ShowTokens:      true,
		ShowElapsed:     true,
	}
}

func configDefaults() Config {
	w := barWidthDefault
	return Config{
		BarWidth:           &w,
		StatusLine:         defaultStatusLineItems(),
		SubagentStatusLine: defaultSubagentRowOptions(),
	}
}

// merge applies non-nil / non-empty fields from override onto base.
// StatusLine and SubagentStatusLine replace entirely when the override specifies them.
func merge(base, override Config) Config {
	if len(override.StatusLine) > 0 {
		base.StatusLine = override.StatusLine
	}
	if override.SubagentStatusLine != nil {
		base.SubagentStatusLine = override.SubagentStatusLine
	}
	if override.BarWidth != nil {
		base.BarWidth = override.BarWidth
	}
	return base
}

func readConfigFile(dir, base string) (Config, bool) {
	for _, ext := range []string{".yaml", ".yml"} {
		data, err := os.ReadFile(filepath.Join(dir, base+ext))
		if err != nil {
			continue
		}
		var cfg Config
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			continue
		}
		return cfg, true
	}
	return Config{}, false
}

// loadConfig builds the effective config by layering:
//  1. built-in defaults
//  2. global config at ~/.claude/cc-statusline.{yaml,yml}
//  3. per-project config at <cwd>/.claude/cc-statusline.{yaml,yml}
func loadConfig(cwd string) Config {
	cfg := configDefaults()

	home, err := os.UserHomeDir()
	if err == nil {
		if global, ok := readConfigFile(filepath.Join(home, ".claude"), "cc-statusline"); ok {
			cfg = merge(cfg, global)
		}
	}

	if project, ok := readConfigFile(filepath.Join(cwd, ".claude"), "cc-statusline"); ok {
		cfg = merge(cfg, project)
	}

	return cfg
}
