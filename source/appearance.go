package main

// Logical pixel geometry, independent of Windows for regression testing.
type workspaceGeometry struct {
	Pad, Gap, Top, Bottom, Left, MainX, MainW, Right, RightX int
	Graph, MiniGraph                                         bool
}

func workspaceLayout(w, h int, home, focus bool) workspaceGeometry {
	// Two quiet panes by default. The optional graph must never squeeze writing.
	p, gap, top := 16, 14, 68
	left := bound(w*22/100, 202, 272)
	right := 0
	if !home && !focus && w >= 1160 {
		right = bound(w*24/100, 260, 340)
	}
	x := p + left + gap
	mid := w - p - x
	if right > 0 {
		mid -= right + gap
	}
	return workspaceGeometry{p, gap, top, h - 32, left, x, mid, right, x + mid + gap, right > 0, false}
}

func bound(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func dashboardColumns(w int) (main, side, cols int) {
	main = w
	cols = 1
	if w >= 650 {
		side = 232
		main = w - side - 14
	}
	if main >= 340 {
		cols = 2
	}
	return
}

func knowledgeWorkspaceLayout(w, h int) workspaceGeometry {
	z := workspaceLayout(w, h, false, true)
	if w >= 1050 {
		z.Right = 236
		z.MainW -= z.Right + z.Gap
		z.RightX = z.MainX + z.MainW + z.Gap
	}
	return z
}
