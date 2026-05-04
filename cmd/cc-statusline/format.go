package main

import (
	"fmt"
	"strings"
	"time"
)

// formatDuration renders a Duration as a compact "1h2m" / "1h" / "5m" string,
// or "now" when the duration is non-positive. Used for rate-limit reset countdowns.
func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "now"
	}
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	if hours > 0 && minutes > 0 {
		return fmt.Sprintf("%dh%dm", hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	} else if minutes > 0 {
		return fmt.Sprintf("%dm", minutes)
	}
	return "now"
}

// formatTokenCount renders an integer token count as a compact string with SI suffix:
// 999 → "999", 19_800 → "19.8k", 1_500_000 → "1.5M". Trailing zeros are trimmed.
func formatTokenCount(n int64) string {
	var v float64
	var suffix string
	switch {
	case n >= 1_000_000:
		v, suffix = float64(n)/1_000_000, "M"
	case n >= 1_000:
		v, suffix = float64(n)/1_000, "k"
	default:
		return fmt.Sprintf("%d", n)
	}
	s := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.1f", v), "0"), ".")
	return s + suffix
}

// formatCost renders a USD cost as "$0.0123" with trailing zeros trimmed.
// Returns the empty string for non-positive values so callers can omit the segment.
func formatCost(usd float64) string {
	if usd <= 0 {
		return ""
	}
	return "$" + strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", usd), "0"), ".")
}
