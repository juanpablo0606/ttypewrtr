package ui

import (
	"fmt"
	"strings"
	"testing"
)

// layoutTable shows got and want side by side, one field per row, and
// marks the fields that are different.
func layoutTable(got, want Layout) string {
	fields := []struct {
		name      string
		got, want int
	}{
		{"Width", got.Width, want.Width},
		{"Height", got.Height, want.Height},
		{"HeaderHeight", got.HeaderHeight, want.HeaderHeight},
		{"FooterHeight", got.FooterHeight, want.FooterHeight},
		{"BodyHeight", got.BodyHeight, want.BodyHeight},
		{"SideWidth", got.SideWidth, want.SideWidth},
		{"PageWidth", got.PageWidth, want.PageWidth},
	}

	var rows [][]string
	var wrong []bool
	for _, f := range fields {
		rows = append(rows, []string{f.name, fmt.Sprint(f.got), fmt.Sprint(f.want)})
		wrong = append(wrong, f.got != f.want)
	}
	return table([]string{"field", "got", "want"}, rows, wrong)
}

func TestComputeLayout(t *testing.T) {
	tests := []struct {
		name string
		w, h int
		want Layout
	}{
		{"wide terminal: sides and page", 120, 40, Layout{
			Width: 120, Height: 40,
			HeaderHeight: 3, FooterHeight: 3, BodyHeight: 34,
			SideWidth: 24, PageWidth: 72,
		}},
		{"just wide enough for the sides", 88, 30, Layout{
			Width: 88, Height: 30,
			HeaderHeight: 3, FooterHeight: 3, BodyHeight: 24,
			SideWidth: 24, PageWidth: 40,
		}},
		{"too narrow: the sides are hidden", 80, 24, Layout{
			Width: 80, Height: 24,
			HeaderHeight: 3, FooterHeight: 3, BodyHeight: 18,
			SideWidth: 0, PageWidth: 80,
		}},
		{"too short: the body gets no rows", 100, 4, Layout{
			Width: 100, Height: 4,
			HeaderHeight: 3, FooterHeight: 3, BodyHeight: 0,
			SideWidth: 24, PageWidth: 52,
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := computeLayout(tt.w, tt.h)
			if got != tt.want {
				t.Errorf("terminal %d × %d%s", tt.w, tt.h, layoutTable(got, tt.want))
			}
		})
	}
}

// The regions always fill the width exactly, and the height whenever it
// is enough for the header and the footer.
func TestComputeLayoutFillsTheScreen(t *testing.T) {
	var rows [][]string
	var wrong []bool

	for w := 20; w <= 200; w += 7 {
		for h := 6; h <= 60; h += 5 {
			l := computeLayout(w, h)
			across := 2*l.SideWidth + l.PageWidth
			down := l.HeaderHeight + l.BodyHeight + l.FooterHeight
			if across != w || down != h {
				rows = append(rows, []string{
					fmt.Sprintf("%d × %d", w, h),
					fmt.Sprintf("2×%d + %d = %d", l.SideWidth, l.PageWidth, across),
					fmt.Sprintf("%d + %d + %d = %d", l.HeaderHeight, l.BodyHeight, l.FooterHeight, down),
				})
				wrong = append(wrong, true)
			}
		}
	}

	if len(rows) > 0 {
		t.Errorf("the regions do not add up to the terminal size:%s",
			table([]string{"terminal", "width (sides + page)", "height (header + body + footer)"}, rows, wrong))
	}
}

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
