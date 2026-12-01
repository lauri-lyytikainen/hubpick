package ui

import "charm.land/lipgloss/v2"

// Palette, taken from the design canvas.
var (
	colAccent = lipgloss.Color("#7AA2F7") // logo, selection, matches
	colText   = lipgloss.Color("#D4D8E2")
	colDim    = lipgloss.Color("#8A92A6") // descriptions, hints
	colStar   = lipgloss.Color("#E5B567") // stars, "private"
	colOK     = lipgloss.Color("#9ECE6A") // ✓ local, success
	colError  = lipgloss.Color("#F08C8C")
	colSelBg  = lipgloss.Color("#1A1F2C") // selected row
	colRule   = lipgloss.Color("#262B38") // separators
	colBg     = lipgloss.Color("#0E1016")
)

type styles struct {
	Logo        lipgloss.Style
	TabActive   lipgloss.Style
	TabInactive lipgloss.Style
	Rule        lipgloss.Style
	Dim         lipgloss.Style
	Selected    lipgloss.Style
	Star        lipgloss.Style
	Local       lipgloss.Style
	Error       lipgloss.Style
}

func defaultStyles() styles {
	return styles{
		Logo: lipgloss.NewStyle().
			Foreground(colBg).Background(colAccent).
			Bold(true).Padding(0, 1),
		TabActive: lipgloss.NewStyle().
			Foreground(colText).Bold(true).
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(colAccent),
		TabInactive: lipgloss.NewStyle().Foreground(colDim),
		Rule:        lipgloss.NewStyle().Foreground(colRule),
		Dim:         lipgloss.NewStyle().Foreground(colDim),
		Selected:    lipgloss.NewStyle().Foreground(colAccent).Bold(true),
		Star:        lipgloss.NewStyle().Foreground(colStar),
		Local:       lipgloss.NewStyle().Foreground(colOK),
		Error:       lipgloss.NewStyle().Foreground(colError),
	}
}
