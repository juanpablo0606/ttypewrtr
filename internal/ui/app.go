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
	theme  Theme
}

// New returns an App with ed inside its page.
func New(ed editor.Model, th Theme) App {
	return App{
		editor: ed,
		theme:  th,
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
		l := computeLayout(m.Width, m.Height)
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
	headerText := a.theme.titleStyle()
	header := a.box(a.layout.Width, a.layout.HeaderHeight, headerText.Render("ttypewrtr"))
	screen := a.box(a.layout.PageWidth, a.layout.BodyHeight, a.editor.View().Content)
	body := screen
	if a.layout.SideWidth > 0 {
		side := a.box(a.layout.SideWidth, a.layout.BodyHeight, "")
		body = lipgloss.JoinHorizontal(lipgloss.Top, side, screen, side)
	}

	footer := a.box(a.layout.Width, a.layout.FooterHeight, "")

	page := lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
	return tea.NewView(page)

}

func (a App) box(w, h int, content string) string {
	return a.theme.boxStyle().Width(w).Height(h).Render(content)
}
