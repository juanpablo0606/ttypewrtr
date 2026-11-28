package doc

import (
	"fmt"
	"slices"
	"testing"
)

// Each case is written as a text before and after one edit, so it reads
// like what the writer does. The edit itself comes from diff.
func TestShiftSpans(t *testing.T) {
	tests := []struct {
		name          string
		before, after string
		spans         []Span // over before
		want          []Span // over after
	}{
		{"no change", "hola mundo", "hola mundo",
			[]Span{{5, 10, Bold}}, []Span{{5, 10, Bold}}},

		// typing
		{"type before the span: it moves", "hola mundo", "hola, mundo",
			[]Span{{5, 10, Bold}}, []Span{{6, 11, Bold}}},
		{"type after the span: it stays", "hola mundo ya", "hola mundo, ya",
			[]Span{{5, 10, Bold}}, []Span{{5, 10, Bold}}},
		{"type inside the span: it grows", "hola mundo", "hola munddo",
			[]Span{{5, 10, Bold}}, []Span{{5, 11, Bold}}},
		{"type right after the span: it does not grow", "hola mundo", "hola mundos",
			[]Span{{5, 10, Bold}}, []Span{{5, 10, Bold}}},
		{"type right before the span: it does not grow", "hola mundo", "hola xmundo",
			[]Span{{5, 10, Bold}}, []Span{{6, 11, Bold}}},

		// deleting
		{"delete before the span: it moves", "hola, mundo", "hola mundo",
			[]Span{{6, 11, Bold}}, []Span{{5, 10, Bold}}},
		{"delete inside the span: it shrinks", "hola mundo", "hola mndo",
			[]Span{{5, 10, Bold}}, []Span{{5, 9, Bold}}},
		{"delete the whole span: it disappears", "hola mundo ya", "hola  ya",
			[]Span{{5, 10, Bold}}, nil},
		{"delete over the start of the span", "hola mundo", "holndo",
			[]Span{{5, 10, Bold}}, []Span{{3, 6, Bold}}},
		{"delete over the end of the span", "hola mundo ya", "hola mundya",
			[]Span{{5, 10, Bold}}, []Span{{5, 9, Bold}}},
		{"delete what separates two equal spans: they merge", "a b", "ab",
			[]Span{{0, 1, Bold}, {2, 3, Bold}}, []Span{{0, 2, Bold}}},

		// replacing (typing over a selection)
		{"replace inside the span: it changes size", "hola mundo", "hola mundial",
			[]Span{{5, 10, Bold}}, []Span{{5, 12, Bold}}},

		// several spans
		{"only spans after the edit move", "a b c", "a xb c",
			[]Span{{0, 1, Bold}, {2, 3, Italic}, {4, 5, Code}},
			[]Span{{0, 1, Bold}, {3, 4, Italic}, {5, 6, Code}}},

		// positions are bytes: "¡" takes 2
		{"accents", "canción ñandú", "¡canción ñandú",
			[]Span{{9, 16, Bold}}, []Span{{11, 18, Bold}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := diff(tt.before, tt.after)
			got := shiftSpans(tt.spans, e)
			if !slices.Equal(got, tt.want) {
				t.Error(report(
					[2]string{"before", describe(tt.before, tt.spans)},
					[2]string{"edit", fmt.Sprintf("%+v", e)},
					[2]string{"after", fmt.Sprintf("%q", tt.after)},
					[2]string{"got", describe(tt.after, got)},
					[2]string{"want", describe(tt.after, tt.want)},
				))
			}
		})
	}
}
