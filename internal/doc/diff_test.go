package doc

import (
	"fmt"
	"testing"
	"unicode/utf8"
)

// apply does what an Edit says, so tests can check that it is right.
func apply(text string, e Edit) string {
	return text[:e.Pos] + e.Added + text[e.Pos+e.Removed:]
}

func TestDiff(t *testing.T) {
	tests := []struct {
		name          string
		before, after string
		want          Edit
	}{
		{"no change", "hola", "hola", Edit{Pos: 4}},
		{"both empty", "", "", Edit{}},

		{"type in the middle", "hola mundo", "hola, mundo", Edit{Pos: 4, Added: ","}},
		{"type at the start", "hola", "¡hola", Edit{Pos: 0, Added: "¡"}},
		{"type at the end", "hola", "hola!", Edit{Pos: 4, Added: "!"}},
		{"type in an empty text", "", "a", Edit{Pos: 0, Added: "a"}},

		{"delete in the middle", "hola, mundo", "hola mundo", Edit{Pos: 4, Removed: 1}},
		{"delete everything", "hola", "", Edit{Pos: 0, Removed: 4}},
		{"replace a letter", "gato", "pato", Edit{Pos: 0, Removed: 1, Added: "p"}},
		// the edit is as small as possible: "gato" and "perro" share the final "o"
		{"replace a word", "un gato negro", "un perro negro", Edit{Pos: 3, Removed: 3, Added: "perr"}},

		{"Enter splits a line", "unodos", "uno\ndos", Edit{Pos: 3, Added: "\n"}},
		{"Backspace joins two lines", "uno\ndos", "unodos", Edit{Pos: 3, Removed: 1}},

		// when it could be in several places, the edit goes as far right as possible
		{"repeated letters", "aa", "aaa", Edit{Pos: 2, Added: "a"}},

		// positions are bytes, and never cut a letter in half
		{"after an accent", "café", "cafés", Edit{Pos: 5, Added: "s"}},
		{"replace an accented letter", "té", "tá", Edit{Pos: 1, Removed: 2, Added: "á"}},
		{"type before an ñ", "ña", "ñña", Edit{Pos: 2, Added: "ñ"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := diff(tt.before, tt.after)
			if got != tt.want {
				t.Error(report(
					[2]string{"before", fmt.Sprintf("%q", tt.before)},
					[2]string{"after", fmt.Sprintf("%q", tt.after)},
					[2]string{"got", fmt.Sprintf("%+v", got)},
					[2]string{"want", fmt.Sprintf("%+v", tt.want)},
				))
			}
		})
	}
}

// For any two texts, the edit must turn the first into the second, and it
// must start and end on whole letters.
func TestDiffAlwaysWorks(t *testing.T) {
	pairs := [][2]string{
		{"", ""}, {"", "hola"}, {"hola", ""}, {"hola", "hola"},
		{"hola mundo", "hola querido mundo"}, {"abc", "xyz"},
		{"canción", "canciones"}, {"té", "tá"}, {"ñandú", "ñandúes"},
		{"uno\ndos\ntres", "uno\ntres"}, {"aaaa", "aa"}, {"abab", "ab"},
		{"áéí", "áí"}, {"😀😃", "😀😄"},
	}

	for _, p := range pairs {
		before, after := p[0], p[1]
		e := diff(before, after)

		ok := e.Pos >= 0 && e.Removed >= 0 && e.Pos+e.Removed <= len(before)
		if ok {
			ok = apply(before, e) == after &&
				utf8.ValidString(before[:e.Pos]) &&
				utf8.ValidString(before[e.Pos:e.Pos+e.Removed]) &&
				utf8.ValidString(e.Added)
		}
		if !ok {
			t.Error(report(
				[2]string{"before", fmt.Sprintf("%q", before)},
				[2]string{"after", fmt.Sprintf("%q", after)},
				[2]string{"edit", fmt.Sprintf("%+v", e)},
				[2]string{"problem", "the edit does not turn before into after, or cuts a letter in half"},
			))
		}
	}
}
