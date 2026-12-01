package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/juanpablo0606/ttypewrtr/internal/config"
	"github.com/juanpablo0606/ttypewrtr/internal/editor"
)

// newTestApp creates an App with an empty file and a terminal of w × h.
func newTestApp(t *testing.T, w, h int) App {
	t.Helper()

	ed, err := editor.New(filepath.Join(t.TempDir(), "test.md"), config.Default().Keys)
	if err != nil {
		t.Fatal(err)
	}
	next, _ := New(ed, DefaultTheme()).Update(tea.WindowSizeMsg{Width: w, Height: h})
	app, ok := next.(App)
	if !ok {
		t.Fatalf("Update returned %T, want ui.App", next)
	}
	return app
}

// The drawn screen is exactly as big as the terminal.
func TestAppFillsTheTerminal(t *testing.T) {
	sizes := [][2]int{{120, 40}, {88, 30}, {80, 24}, {60, 20}, {200, 50}}

	var rows [][]string
	var wrong []bool
	for _, s := range sizes {
		screen := newTestApp(t, s[0], s[1]).View().Content
		gotW, gotH := lipgloss.Width(screen), lipgloss.Height(screen)
		rows = append(rows, []string{
			fmt.Sprintf("%d × %d", s[0], s[1]),
			fmt.Sprintf("%d × %d", gotW, gotH),
		})
		wrong = append(wrong, gotW != s[0] || gotH != s[1])
	}

	for _, w := range wrong {
		if w {
			t.Errorf("the screen is not the size of the terminal:%s",
				table([]string{"terminal", "screen drawn"}, rows, wrong))
			break
		}
	}
}

// The side bars are drawn only when the layout has room for them.
func TestAppSideBars(t *testing.T) {
	tests := []struct {
		w, h      int
		wantSides bool
	}{
		{120, 40, true},
		{80, 24, false},
	}

	var rows [][]string
	var wrong []bool
	for _, tt := range tests {
		screen := newTestApp(t, tt.w, tt.h).View().Content
		// The body row starts with the left bar's corner and, after the left
		// bar, the page's corner: two boxes side by side.
		bodyTop := strings.Split(screen, "\n")[headerHeight]
		gotSides := strings.Count(bodyTop, "╭") == 3
		rows = append(rows, []string{
			fmt.Sprintf("%d × %d", tt.w, tt.h),
			fmt.Sprint(gotSides),
			fmt.Sprint(tt.wantSides),
		})
		wrong = append(wrong, gotSides != tt.wantSides)
	}

	for _, w := range wrong {
		if w {
			t.Errorf("side bars shown or hidden at the wrong size:%s",
				table([]string{"terminal", "sides drawn", "want"}, rows, wrong))
			break
		}
	}
}

// Keys reach the editor: what you type shows up on the page.
func TestAppSendsKeysToTheEditor(t *testing.T) {
	app := newTestApp(t, 120, 40)
	for _, r := range "hola" {
		next, _ := app.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		app = next.(App)
	}

	if screen := app.View().Content; !strings.Contains(screen, "hola") {
		t.Errorf("typed \"hola\", but it is not on the screen:\n%s", screen)
	}
}
