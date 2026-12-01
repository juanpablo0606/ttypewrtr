package ui

import "charm.land/lipgloss/v2"

type Theme struct {
	Text   string
	Muted  string
	Accent string
	Border string
}

func DefaultTheme() Theme {
	return Theme{
		Text:   "#e8e1d3",
		Muted:  "#5c564d",
		Accent: "#c4a76b",
		Border: "rounded",
	}
}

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

func (t Theme) boxStyle() lipgloss.Style {

	b := borderFor(t.Border)
	borderColor := lipgloss.Color(t.Muted)
	textColor := lipgloss.Color(t.Text)

	style := lipgloss.NewStyle()
	style = style.Border(b).
		BorderForeground(borderColor).
		Foreground(textColor)
	return style

}

func (t Theme) titleStyle() lipgloss.Style {
	titleColor := lipgloss.Color(t.Accent)

	return lipgloss.NewStyle().
		Bold(true).
		Foreground(titleColor)
}
