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
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		l := computeLayout(msg.Height, msg.Width)
		a.layout = l
		msg.Height = l.Height - 2
		msg.Width = l.Width - 2
	}
	next, cmd := a.editor.Update(msg)
	a.editor = next.(editor.Model)

	return next, cmd

}

// View draws the five regions with the editor inside the page.
func (a App) View() tea.View {
	header := box(a.layout.HeaderHeight, a.layout.Width, "ttypewrtr")
	textArea := box(a.layout.BodyHeight, a.layout.PageWidth, "")
	body := ""
	if a.layout.SideWidth > 0 {
		side := box(a.layout.BodyHeight, a.layout.SideWidth, "")
		body = lipgloss.JoinHorizontal(lipgloss.Top, side, textArea, side)
	} else {
		body = textArea
	}
	footer := box(a.layout.FooterHeight, a.layout.PageWidth, "")

	page := lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
	return tea.NewView(page)

}

func box(w, h int, content string) string {
	return lipgloss.NewStyle().Width(w).Height(h).Border(lipgloss.RoundedBorder()).Render(content)
}
