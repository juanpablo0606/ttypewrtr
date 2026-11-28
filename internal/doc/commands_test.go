package doc

import (
	"reflect"
	"testing"
)

func TestParagraphCommands(t *testing.T) {
	heading1 := Para{Kind: KindHeading, Level: 1, Text: "a"}
	body := Para{Text: "a", Spans: []Span{{0, 1, Bold}}}

	tests := []struct {
		name string
		para Para
		do   func(Doc) Doc // the command, on paragraph 0
		want Para
	}{
		// headings
		{"body to heading", body,
			func(d Doc) Doc { return d.ToggleHeading(0, 2) },
			Para{Kind: KindHeading, Level: 2, Text: "a", Spans: []Span{{0, 1, Bold}}}},
		{"same heading level: back to body", heading1,
			func(d Doc) Doc { return d.ToggleHeading(0, 1) },
			Para{Text: "a"}},
		{"other heading level: change the level", heading1,
			func(d Doc) Doc { return d.ToggleHeading(0, 3) },
			Para{Kind: KindHeading, Level: 3, Text: "a"}},
		{"quote to heading", Para{Kind: KindQuote, Text: "a"},
			func(d Doc) Doc { return d.ToggleHeading(0, 1) },
			Para{Kind: KindHeading, Level: 1, Text: "a"}},

		// quotes and lists
		{"body to quote", body,
			func(d Doc) Doc { return d.ToggleKind(0, KindQuote) },
			Para{Kind: KindQuote, Text: "a", Spans: []Span{{0, 1, Bold}}}},
		{"quote to body", Para{Kind: KindQuote, Text: "a"},
			func(d Doc) Doc { return d.ToggleKind(0, KindQuote) },
			Para{Text: "a"}},
		{"quote to list item", Para{Kind: KindQuote, Text: "a"},
			func(d Doc) Doc { return d.ToggleKind(0, KindListItem) },
			Para{Kind: KindListItem, Text: "a"}},
		{"heading to list item: the level goes away", heading1,
			func(d Doc) Doc { return d.ToggleKind(0, KindListItem) },
			Para{Kind: KindListItem, Text: "a"}},

		// alignment
		{"set an alignment", body,
			func(d Doc) Doc { return d.ToggleAlign(0, AlignCenter) },
			Para{Align: AlignCenter, Text: "a", Spans: []Span{{0, 1, Bold}}}},
		{"same alignment: back to default", Para{Align: AlignRight, Text: "a"},
			func(d Doc) Doc { return d.ToggleAlign(0, AlignRight) },
			Para{Text: "a"}},
		{"other alignment: change it", Para{Align: AlignRight, Text: "a"},
			func(d Doc) Doc { return d.ToggleAlign(0, AlignJustify) },
			Para{Align: AlignJustify, Text: "a"}},
		{"alignment keeps the kind", heading1,
			func(d Doc) Doc { return d.ToggleAlign(0, AlignCenter) },
			Para{Kind: KindHeading, Level: 1, Align: AlignCenter, Text: "a"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Doc{Paras: []Para{tt.para}}
			got := tt.do(d)
			if len(got.Paras) != 1 || !reflect.DeepEqual(got.Paras[0], tt.want) {
				t.Error(report(
					[2]string{"before", describePara(tt.para)},
					[2]string{"got", describeParas(got.Paras)},
					[2]string{"want", describePara(tt.want)},
				))
			}
		})
	}
}

// A command only changes the paragraph it is given.
func TestParagraphCommandsTouchOneParagraph(t *testing.T) {
	d := Doc{Paras: []Para{{Text: "uno"}, {Text: "dos"}, {Text: "tres"}}}

	got := d.ToggleHeading(1, 1)
	want := []Para{{Text: "uno"}, {Kind: KindHeading, Level: 1, Text: "dos"}, {Text: "tres"}}
	if !reflect.DeepEqual(got.Paras, want) {
		t.Error(report(
			[2]string{"got", describeParas(got.Paras)},
			[2]string{"want", describeParas(want)},
		))
	}
}

// A command returns a new Doc and leaves the one it was called on as it
// was. Without this, an "undo" could never go back to the old version.
func TestParagraphCommandsDoNotChangeTheOriginal(t *testing.T) {
	commands := map[string]func(Doc) Doc{
		"ToggleHeading": func(d Doc) Doc { return d.ToggleHeading(0, 1) },
		"ToggleKind":    func(d Doc) Doc { return d.ToggleKind(0, KindQuote) },
		"ToggleAlign":   func(d Doc) Doc { return d.ToggleAlign(0, AlignCenter) },
	}

	for name, do := range commands {
		original := Doc{Paras: []Para{{Text: "hola"}}}
		do(original)
		if want := (Para{Text: "hola"}); !reflect.DeepEqual(original.Paras[0], want) {
			t.Error(report(
				[2]string{"command", name},
				[2]string{"original after", describePara(original.Paras[0])},
				[2]string{"want", describePara(want)},
				[2]string{"problem", "the command changed the Doc it was called on"},
			))
		}
	}
}

// A paragraph that does not exist leaves the document as it was.
func TestParagraphCommandsOutOfRange(t *testing.T) {
	d := Doc{Paras: []Para{{Text: "hola"}}}
	for _, i := range []int{-1, 1, 99} {
		results := []Doc{d.ToggleHeading(i, 1), d.ToggleKind(i, KindQuote), d.ToggleAlign(i, AlignCenter)}
		for _, got := range results {
			if !reflect.DeepEqual(got.Paras, d.Paras) {
				t.Errorf("paragraph %d does not exist, but the document changed: %s", i, describeParas(got.Paras))
			}
		}
	}
}
