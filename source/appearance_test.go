package main

import "testing"

func TestAdaptiveWorkspace(t *testing.T) {
	for _, w := range []int{600, 660, 740, 899, 900, 980, 1320, 1920} {
		for _, home := range []bool{true, false} {
			for _, focus := range []bool{true, false} {
				g := workspaceLayout(w, 700, home, focus)
				if g.MainW < 300 || g.MainX < g.Pad+g.Left || g.Bottom <= g.Top {
					t.Fatal(w, g)
				}
				end := g.MainX + g.MainW
				if g.Graph {
					if home || focus || g.RightX < end {
						t.Fatal(g)
					}
					end = g.RightX + g.Right
				}
				if end != w-g.Pad {
					t.Fatal(w, g)
				}
				if g.MiniGraph && (!home || w < 740) {
					t.Fatal(g)
				}
			}
		}
	}
}
func TestDashboardColumns(t *testing.T) {
	for _, w := range []int{300, 340, 649, 650, 1000} {
		m, s, c := dashboardColumns(w)
		if s > 0 && m+s+14 != w {
			t.Fatal(w, m, s)
		}
		if m < 300 || c < 1 || c > 2 || (c == 2 && m < 340) {
			t.Fatal(w, m, c)
		}
	}
}
