package doc

import (
	"reflect"
	"testing"
)

func TestEscapeText(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"plain text", "hola mundo", "hola mundo"},
		{"accents", "¿Qué? canción ñandú", "¿Qué? canción ñandú"},

		// characters that mean something anywhere in a line
		{"star", "a*b", `a\*b`},
		{"underscore", "a_b", `a\_b`},
		{"backslash", `a\b`, `a\\b`},
		{"backtick", "`x`", "\\`x\\`"},
		{"brackets", "[x]", `\[x\]`},
		{"less than", "a <b> c", `a \<b> c`},
		{"ampersand", "a & b", "a &amp; b"},

		// characters that only mean something at the start of a line
		{"heading", "# no", `\# no`},
		{"quote", "> no", `\> no`},
		{"dash list", "- no", `\- no`},
		{"plus list", "+ no", `\+ no`},
		{"alignment line", "::: center", `\::: center`},
		{"hash in the middle", "a # b", "a # b"},
		{"dash in the middle", "a - b", "a - b"},
		{"greater than in the middle", "a > b", "a > b"},

		// numbered lists: digits, then . or ), then a space or the end
		{"numbered list", "1. no", `1\. no`},
		{"numbered list with )", "12) no", `12\) no`},
		{"number alone with a dot", "2026.", `2026\.`},
		{"decimal number is fine", "1.5 kilos", "1.5 kilos"},
		{"number in the middle is fine", "año 1. ok", "año 1. ok"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := escapeText(tt.text); got != tt.want {
				t.Errorf("escapeText(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

// The real test: whatever the writer types, saving it escaped and loading
// it back must give exactly the same text, as a normal paragraph.
func TestEscapeRoundTrip(t *testing.T) {
	texts := []string{
		"hola", "a*b", "**no es negrita**", "_tampoco_", `a\b`, "`x`",
		"[link](url)", "<b>html</b>", "a & b", "&amp;", "&nbsp;",
		"# no", "## no", "> no", "- no", "+ no", "* no", "---", "***",
		"1. no", "12) no", "2026.", "1.5 kilos",
		"::: center", ":::", "¿Qué? canción ñandú", "a # b - c > d",
	}

	for _, text := range texts {
		src := escapeText(text)
		got := Load([]byte(src)).Paras
		want := []Para{{Text: text}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("text %q, escaped as %q, loads as %+v", text, src, got)
		}
	}
}
