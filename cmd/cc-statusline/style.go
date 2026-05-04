package main

import (
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"
)

// Shared color palette used across statusline and subagent rendering.
var (
	colorGreen  = lipgloss.Color("#00ff00")
	colorYellow = lipgloss.Color("#ffff00")
	colorRed    = lipgloss.Color("#ff0000")
	colorGray   = lipgloss.Color("#888888")
)

// Reusable styles. Cached at package init since lipgloss styles are immutable
// after construction and rebuilding them per call is wasteful.
var (
	styleBold  = lipgloss.NewStyle().Bold(true)
	styleGreen = lipgloss.NewStyle().Foreground(colorGreen)
	styleRed   = lipgloss.NewStyle().Foreground(colorRed)
	styleGray  = lipgloss.NewStyle().Foreground(colorGray)
)

// gradientEndColor returns the hex color the progress bar fades to at the
// given percent: pure green at 0%, pure red at 100%, with linear interpolation.
func gradientEndColor(pct float64) string {
	t := pct / 100
	r := int(255 * t)
	g := int(255 * (1 - t))
	return fmt.Sprintf("#%02x%02x00", r, g)
}

// labelStyle returns the foreground style used for percentage labels:
// green below pctYellowThreshold, yellow up to pctRedThreshold, red above.
func labelStyle(percent float64) lipgloss.Style {
	var c color.Color
	switch {
	case percent < pctYellowThreshold:
		c = colorGreen
	case percent < pctRedThreshold:
		c = colorYellow
	default:
		c = colorRed
	}
	return lipgloss.NewStyle().Foreground(c)
}
