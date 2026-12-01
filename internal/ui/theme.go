package ui

import (
	"charm.land/lipgloss/v2"
	"github.com/juanpablo0606/ttypewrtr/internal/config"
)

// Theme holds the colors and the border shape of the whole screen.
// Colors are hex strings like "#e8e1d3".
type Theme struct {
	Text   string
	Muted  string
	Accent string
	Border string
}

// DefaultTheme returns the noir theme: warm paper text, grey borders
// and a gold accent.
func DefaultTheme() Theme {
	return Theme(config.Default().Theme)
}

// borderFor returns the border called name ("normal", "thick", "double",
// "hidden" or "rounded"). Unknown names give the rounded border.
func borderFor(name string) lipgloss.Border {
	switch name {
	case "normal":
		return lipgloss.NormalBorder()
	case "thick":
		return lipgloss.ThickBorder()
	case "double":
		return lipgloss.DoubleBorder()
	case "hidden":
		return lipgloss.HiddenBorder()
	default:
		return lipgloss.RoundedBorder()
	}
}

// boxStyle is the style of every region: border in Muted, text in Text.
func (t Theme) boxStyle() lipgloss.Style {

	b := borderFor(t.Border)
	borderColor := lipgloss.Color(t.Muted)
	textColor := lipgloss.Color(t.Text)

	style := lipgloss.NewStyle().
		Border(b).
		BorderForeground(borderColor).
		Foreground(textColor)
	return style
}

// titleStyle is the style of the app title: bold, in Accent.
func (t Theme) titleStyle() lipgloss.Style {
	titleColor := lipgloss.Color(t.Accent)

	return lipgloss.NewStyle().
		Bold(true).
		Foreground(titleColor)
}
