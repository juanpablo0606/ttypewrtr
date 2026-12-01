package ui

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/juanpablo0606/ttypewrtr/internal/config"
	"github.com/juanpablo0606/ttypewrtr/internal/editor"
)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func TestDefaultTheme(t *testing.T) {
	th := DefaultTheme()
	fields := []struct {
		name, value string
		ok          bool
	}{
		{"Text", th.Text, hexColor.MatchString(th.Text)},
		{"Muted", th.Muted, hexColor.MatchString(th.Muted)},
		{"Accent", th.Accent, hexColor.MatchString(th.Accent)},
		{"Border", th.Border, th.Border == "rounded"},
	}

	var rows [][]string
	var wrong []bool
	failed := false
	for _, f := range fields {
		rows = append(rows, []string{f.name, fmt.Sprintf("%q", f.value)})
		wrong = append(wrong, !f.ok)
		failed = failed || !f.ok
	}
	if failed {
		t.Errorf("colors must look like \"#a1b2c3\", and the default border is \"rounded\":%s",
			table([]string{"field", "value"}, rows, wrong))
	}
}

func TestBorderFor(t *testing.T) {
	tests := []struct {
		name string
		want lipgloss.Border
	}{
		{"rounded", lipgloss.RoundedBorder()},
		{"normal", lipgloss.NormalBorder()},
		{"thick", lipgloss.ThickBorder()},
		{"double", lipgloss.DoubleBorder()},
		{"hidden", lipgloss.HiddenBorder()},
		{"", lipgloss.RoundedBorder()},
		{"unknown", lipgloss.RoundedBorder()},
	}

	var rows [][]string
	var wrong []bool
	failed := false
	for _, tt := range tests {
		got := borderFor(tt.name)
		// a border is shown by its top-left corner: ╭ ┌ ┏ ╔ or a space
		rows = append(rows, []string{fmt.Sprintf("%q", tt.name), got.TopLeft, tt.want.TopLeft})
		wrong = append(wrong, got != tt.want)
		failed = failed || got != tt.want
	}
	if failed {
		t.Errorf("wrong border for some names:%s",
			table([]string{"name", "got corner", "want corner"}, rows, wrong))
	}
}

func TestThemeStyles(t *testing.T) {
	th := Theme{Text: "#111111", Muted: "#222222", Accent: "#333333", Border: "double"}
	box := th.boxStyle()
	title := th.titleStyle()

	checks := []struct {
		what      string
		got, want string
		ok        bool
	}{
		{"box border color", fmt.Sprint(box.GetBorderTopForeground()), fmt.Sprint(lipgloss.Color(th.Muted)),
			box.GetBorderTopForeground() == lipgloss.Color(th.Muted)},
		{"box border shape", box.GetBorderStyle().TopLeft, lipgloss.DoubleBorder().TopLeft,
			box.GetBorderStyle() == lipgloss.DoubleBorder()},
		{"box text color", fmt.Sprint(box.GetForeground()), fmt.Sprint(lipgloss.Color(th.Text)),
			box.GetForeground() == lipgloss.Color(th.Text)},
		{"title color", fmt.Sprint(title.GetForeground()), fmt.Sprint(lipgloss.Color(th.Accent)),
			title.GetForeground() == lipgloss.Color(th.Accent)},
		{"title is bold", fmt.Sprint(title.GetBold()), "true", title.GetBold()},
	}

	var rows [][]string
	var wrong []bool
	failed := false
	for _, c := range checks {
		rows = append(rows, []string{c.what, c.got, c.want})
		wrong = append(wrong, !c.ok)
		failed = failed || !c.ok
	}
	if failed {
		t.Errorf("styles do not follow the theme:%s", table([]string{"what", "got", "want"}, rows, wrong))
	}
}

// The screen is drawn with the theme the app was given.
func TestAppUsesTheTheme(t *testing.T) {
	th := Theme{Text: "#e8e1d3", Muted: "#5c564d", Accent: "#ff0000", Border: "double"}

	ed, err := editor.New(filepath.Join(t.TempDir(), "test.md"), config.Default().Keys)
	if err != nil {
		t.Fatal(err)
	}
	next, _ := New(ed, th).Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	screen := next.(App).View().Content

	checks := []struct {
		what string
		ok   bool
	}{
		{"double borders (╔)", strings.Contains(screen, "╔")},
		{"no rounded borders (╭)", !strings.Contains(screen, "╭")},
		{"title in the accent color (red)", strings.Contains(screen, "38;2;255;0;0")},
	}

	var rows [][]string
	var wrong []bool
	failed := false
	for _, c := range checks {
		rows = append(rows, []string{c.what, fmt.Sprint(c.ok)})
		wrong = append(wrong, !c.ok)
		failed = failed || !c.ok
	}
	if failed {
		t.Errorf("the screen does not use the theme:%s", table([]string{"check", "ok"}, rows, wrong))
	}
}
