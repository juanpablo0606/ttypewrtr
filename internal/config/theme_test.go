package config

import (
	"fmt"
	"strings"
	"testing"
)

// table builds a small table for a failed test. The first row is the
// header. Columns are aligned, and rows marked as wrong get a ✗.
func table(header []string, rows [][]string, wrong []bool) string {
	widths := make([]int, len(header))
	for _, r := range append([][]string{header}, rows...) {
		for i, cell := range r {
			widths[i] = max(widths[i], len(cell))
		}
	}

	var b strings.Builder
	line := func(cells []string, mark string) {
		b.WriteString("    " + mark + " ")
		for i, cell := range cells {
			fmt.Fprintf(&b, "%-*s", widths[i], cell)
			if i < len(cells)-1 {
				b.WriteString(" │ ")
			}
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	line(header, " ")
	for i, r := range rows {
		mark := " "
		if wrong[i] {
			mark = "✗"
		}
		line(r, mark)
	}
	return b.String()
}

// themeTable shows got and want side by side, one field per row.
func themeTable(got, want Theme) string {
	fields := []struct{ name, got, want string }{
		{"Text", got.Text, want.Text},
		{"Muted", got.Muted, want.Muted},
		{"Accent", got.Accent, want.Accent},
		{"Border", got.Border, want.Border},
	}
	var rows [][]string
	var wrong []bool
	for _, f := range fields {
		rows = append(rows, []string{f.name, fmt.Sprintf("%q", f.got), fmt.Sprintf("%q", f.want)})
		wrong = append(wrong, f.got != f.want)
	}
	return table([]string{"field", "got", "want"}, rows, wrong)
}

var noir = Theme{Text: "#e8e1d3", Muted: "#5c564d", Accent: "#c4a76b", Border: "rounded"}

// --- Default ---

func TestDefaultTheme(t *testing.T) {
	if got := Default().Theme; got != noir {
		t.Errorf("Default().Theme is wrong:%s", themeTable(got, noir))
	}
}

// --- isHexColor ---

func TestIsHexColor(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"#5c564d", true},
		{"#C4A76B", true},
		{"#000000", true},
		{"5c564d", false},   // no #
		{"#5c564", false},   // too short
		{"#5c564d0", false}, // too long
		{"#5c564g", false},  // g is not hex
		{"#fff", false},     // short form not supported
		{"red", false},
		{"", false},
	}

	var rows [][]string
	var wrong []bool
	failed := false
	for _, tt := range tests {
		got := isHexColor(tt.in)
		rows = append(rows, []string{fmt.Sprintf("%q", tt.in), fmt.Sprint(got), fmt.Sprint(tt.want)})
		wrong = append(wrong, got != tt.want)
		failed = failed || got != tt.want
	}
	if failed {
		t.Errorf("isHexColor is wrong:%s", table([]string{"in", "got", "want"}, rows, wrong))
	}
}

// --- validate ---

func TestThemeValidate(t *testing.T) {
	with := func(change func(*Theme)) Theme {
		th := noir
		change(&th)
		return th
	}

	tests := []struct {
		name    string
		theme   Theme
		wantErr string // "" means no error; otherwise text the error must contain
	}{
		{"default theme", noir, ""},
		{"another border", with(func(t *Theme) { t.Border = "double" }), ""},
		{"bad text color", with(func(t *Theme) { t.Text = "white" }), "theme.text"},
		{"bad muted color", with(func(t *Theme) { t.Muted = "#12" }), "theme.muted"},
		{"bad accent color", with(func(t *Theme) { t.Accent = "" }), "theme.accent"},
		{"unknown border", with(func(t *Theme) { t.Border = "wavy" }), "theme.border"},
		{"border names are lowercase", with(func(t *Theme) { t.Border = "Rounded" }), "theme.border"},
	}

	var rows [][]string
	var wrong []bool
	failed := false
	for _, tt := range tests {
		err := tt.theme.validate()
		got := "<nil>"
		if err != nil {
			got = err.Error()
		}
		want := "<nil>"
		if tt.wantErr != "" {
			want = "error with " + tt.wantErr
		}
		bad := (tt.wantErr == "") != (err == nil) ||
			(err != nil && !strings.Contains(err.Error(), tt.wantErr))
		rows = append(rows, []string{tt.name, got, want})
		wrong = append(wrong, bad)
		failed = failed || bad
	}
	if failed {
		t.Errorf("validate is wrong:%s", table([]string{"case", "got", "want"}, rows, wrong))
	}
}

func TestEveryBorderNameIsValid(t *testing.T) {
	for _, name := range []string{"rounded", "normal", "thick", "double", "hidden"} {
		th := noir
		th.Border = name
		if err := th.validate(); err != nil {
			t.Errorf("border %q should be valid, got %v", name, err)
		}
	}
}

// --- Load ---

func TestLoadTheme(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    Theme
	}{
		{"no [theme]: the defaults", "", noir},
		{"only one color changed", "[theme]\naccent = \"#ff0000\"",
			Theme{Text: "#e8e1d3", Muted: "#5c564d", Accent: "#ff0000", Border: "rounded"}},
		{"everything changed", "[theme]\ntext = \"#ffffff\"\nmuted = \"#333333\"\naccent = \"#00ff00\"\nborder = \"double\"",
			Theme{Text: "#ffffff", Muted: "#333333", Accent: "#00ff00", Border: "double"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(writeConfig(t, tt.content))
			if err != nil {
				t.Fatalf("Load returned error: %v", err)
			}
			if cfg.Theme != tt.want {
				t.Errorf("Theme is wrong:%s", themeTable(cfg.Theme, tt.want))
			}
		})
	}
}

func TestLoadThemeErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string // text the error must contain, besides the path
	}{
		{"bad color", "[theme]\nmuted = \"grey\"", "theme.muted"},
		{"bad border", "[theme]\nborder = \"wavy\"", "theme.border"},
		{"misspelled setting", "[theme]\naccnet = \"#ffffff\"", "accnet"},
	}

	var rows [][]string
	var wrong []bool
	failed := false
	for _, tt := range tests {
		path := writeConfig(t, tt.content)
		_, err := Load(path)
		got := "<nil>"
		if err != nil {
			got = strings.ReplaceAll(err.Error(), path, "<path>")
		}
		bad := err == nil || !strings.Contains(err.Error(), tt.want) ||
			!strings.Contains(err.Error(), path)
		rows = append(rows, []string{tt.name, got, "<path> + " + tt.want})
		wrong = append(wrong, bad)
		failed = failed || bad
	}
	if failed {
		t.Errorf("Load should fail and name the file and the setting:%s",
			table([]string{"case", "got", "want"}, rows, wrong))
	}
}
