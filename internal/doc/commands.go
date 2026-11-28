package doc

import "slices"

// ToggleHeading makes paragraph i a heading of the given level. If it
// already is a heading of that level, it becomes a normal paragraph.
func (d Doc) ToggleHeading(i, level int) Doc {
	out := slices.Clone(d.Paras)
	if i >= len(out) || i < 0 {
		return d
	}
	if out[i].Kind == KindHeading && out[i].Level == level {
		out[i].Kind = KindBody
		out[i].Level = 0
	} else {
		out[i].Level = level
		out[i].Kind = KindHeading
	}

	return Doc{out}
}

// ToggleKind makes paragraph i of kind k (KindQuote or KindListItem). If it
// already is of that kind, it becomes a normal paragraph.
func (d Doc) ToggleKind(i int, k Kind) Doc {
	out := slices.Clone(d.Paras)
	if i >= len(d.Paras) || i < 0 {
		return d
	}
	if d.Paras[i].Kind == k {
		out[i].Kind = KindBody
	} else {
		out[i].Kind = k
		out[i].Level = 0
	}
	return Doc{out}
}

// ToggleAlign gives paragraph i the alignment a. If it already has it, it
// goes back to the document's default.
func (d Doc) ToggleAlign(i int, a Align) Doc {
	out := slices.Clone(d.Paras)
	if i >= len(out) || i < 0 {
		return d
	}
	if out[i].Align == a {
		out[i].Align = AlignDefault
	} else {
		out[i].Align = a
	}
	return Doc{out}
}
