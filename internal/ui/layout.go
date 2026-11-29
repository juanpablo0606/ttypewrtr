package ui

// Sizes used by the layout, borders included.
const (
	headerHeight = 3 // one line of text and its two borders
	footerHeight = 3
	sideWidth    = 24 // each side bar
	minPageWidth = 40 // narrower than this, the side bars are hidden
)

// Layout holds the size of every region of the screen, borders included.
type Layout struct {
	Width, Height int // the whole terminal
	HeaderHeight  int
	FooterHeight  int
	BodyHeight    int // the height of the side bars and the page
	SideWidth     int // the width of each side bar; 0 when they are hidden
	PageWidth     int
}

// computeLayout decides the size of every region for a terminal of w × h.
func computeLayout(w, h int) Layout {
	bodyH := h - headerHeight - footerHeight
	if bodyH < 0 {
		bodyH = 0
	}
	sideW := sideWidth
	if w-sideW*2 < minPageWidth {
		sideW = 0
	}

	pageW := w - (sideW * 2)

	return Layout{
		Width:        w,
		Height:       h,
		HeaderHeight: headerHeight,
		FooterHeight: footerHeight,
		BodyHeight:   bodyH,
		SideWidth:    sideW,
		PageWidth:    pageW,
	}
}
