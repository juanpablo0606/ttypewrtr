package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/juanpablo0606/ttypewrtr/internal/editor"
)

// App is the whole screen: header, side bars, page and footer. The editor
// lives inside the page.
type App struct {
	editor editor.Model
	layout Layout
}

// New returns an App with ed inside its page.
func New(ed editor.Model) App {
	return App{
		editor: ed,
	}
}

// Init starts the editor.
func (a App) Init() tea.Cmd {
	return a.editor.Init()
}

// Update handles window size changes and passes every message to the editor.
func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		l := computeLayout(m.Height, m.Width)
		a.layout = l
		m.Height = l.BodyHeight - 2
		m.Width = l.PageWidth - 2
		msg = m
	}
	next, cmd := a.editor.Update(msg)
	a.editor = next.(editor.Model)

	return a, cmd

}

// View draws the five regions with the editor inside the page.
func (a App) View() tea.View {
	header := box(a.layout.Width, a.layout.HeaderHeight, "ttypewrtr")
	textArea := box(a.layout.PageWidth, a.layout.BodyHeight, a.editor.View().Content)
	body := ""
	if a.layout.SideWidth > 0 {
		side := box(a.layout.SideWidth, a.layout.BodyHeight, "")
		body = lipgloss.JoinHorizontal(lipgloss.Top, side, textArea, side)
	} else {
		body = textArea
	}
	footer := box(a.layout.Width, a.layout.FooterHeight, "")

	page := lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
	return tea.NewView(page)

}

func box(w, h int, content string) string {
	return lipgloss.NewStyle().Width(w).Height(h).Border(lipgloss.RoundedBorder()).Render(content)
}
