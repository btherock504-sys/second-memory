package main

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func TestGraphNearbyDepthAndFilters(t *testing.T) {
	ns := []Note{{Title: "Work/A", Text: "#focus"}, {Title: "Work/B", Text: "#research"}, {Title: "Study/C", Text: "#research/deep"}, {Title: "Study/D"}, {Title: "Orphan"}}
	edges := [][2]int{{0, 1}, {1, 2}, {2, 3}}
	opts := defaultGraphOptions()
	for depth, want := range map[int][]int{1: {0, 1}, 2: {0, 1, 2}, 3: {0, 1, 2, 3}} {
		opts.Depth = depth
		if got := graphSelection(ns, edges, 0, true, opts); !reflect.DeepEqual(got, want) {
			t.Fatal(depth, got)
		}
	}
	opts.Filter = "tag:research"
	if got := graphSelection(ns, edges, 0, false, opts); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatal(got)
	}
	opts.Filter = "path:work research"
	if got := graphSelection(ns, edges, 0, false, opts); !reflect.DeepEqual(got, []int{1}) {
		t.Fatal(got)
	}
	opts.Filter = ""
	opts.HideOrphans = true
	if got := graphSelection(ns, edges, 0, false, opts); len(got) != 4 {
		t.Fatal(got)
	}
	if got := graphSelection(ns, edges, -1, true, opts); len(got) != 0 {
		t.Fatal("nearby graph without a note is not local", got)
	}
}
func TestGraphInlineTagsAndColorGroups(t *testing.T) {
	n := Note{Title: "Projects/Research/Idea", Text: "# Heading\n#focus #research/deep #日本語 `#ignored`\n```\n#hidden\n```"}
	if got := noteTags(n.Text); !reflect.DeepEqual(got, []string{"focus", "research/deep", "日本語"}) {
		t.Fatal(got)
	}
	for mode, want := range map[string]string{"folder": "Projects", "tag": "#focus", "none": "All notes"} {
		if got := noteGroup(n, mode); got != want {
			t.Fatal(mode, got)
		}
	}
}
func TestGraphOptionsValidation(t *testing.T) {
	opts := sanitizeGraphOptions(graphOptions{ColorBy: "invalid", Depth: 50, NodeSize: -1, Filter: "path:Work", HideOrphans: true})
	if opts.ColorBy != "folder" || opts.Depth != 1 || opts.NodeSize != 100 || !opts.HideOrphans || opts.Filter != "path:Work" {
		t.Fatal(opts)
	}
}
func TestGraphDeduplicatesEdgesAndDegrees(t *testing.T) {
	f := newForceGraph([]Note{{Title: "A"}, {Title: "B"}, {Title: "C"}}, [][2]int{{0, 1}, {1, 0}, {1, 2}, {2, 2}, {-1, 0}, {1, 99}}, nil)
	if !reflect.DeepEqual(f.Edges, [][2]int{{0, 1}, {1, 2}}) || !reflect.DeepEqual(f.Degree, []int{1, 2, 1}) {
		t.Fatal(f)
	}
}
func graphFixture(n int) ([]Note, [][2]int) {
	ns := make([]Note, n)
	var edges [][2]int
	for j := range ns {
		ns[j] = Note{Title: fmt.Sprintf("Group%d/Note%04d", j/30, j)}
		if j%30 != 0 {
			edges = append(edges, [2]int{j, j - j%30})
		}
		if j > 0 && j%7 == 0 {
			edges = append(edges, [2]int{j, j - 1})
		}
	}
	return ns, edges
}
func TestGraphForceLayoutIsDeterministicAndFinite(t *testing.T) {
	ns, edges := graphFixture(160)
	a, b := newForceGraph(ns, edges, nil), newForceGraph(ns, edges, nil)
	for j := 0; j < 160; j++ {
		a.Step(-1)
		b.Step(-1)
	}
	if !reflect.DeepEqual(a.Positions, b.Positions) {
		t.Fatal("unstable layout for identical input")
	}
	for _, p := range a.Positions {
		if math.IsNaN(p.X) || math.IsInf(p.X, 0) || math.IsNaN(p.Y) || math.IsInf(p.Y, 0) || math.Abs(p.X) > 10000 || math.Abs(p.Y) > 10000 {
			t.Fatal(p)
		}
	}
}
func TestGraphPinnedNodesAndPreviousPositions(t *testing.T) {
	ns, edges := graphFixture(10)
	previous := map[string]graphVector{ns[0].Title: {X: 100, Y: 200}}
	f := newForceGraph(ns, edges, previous)
	for j := 0; j < 20; j++ {
		f.Step(0)
	}
	if f.Positions[0] != previous[ns[0].Title] {
		t.Fatal("dragged node moved while pinned")
	}
}
func TestGraphLargeDisconnectedAndCoincidentNodes(t *testing.T) {
	ns, _ := graphFixture(1200)
	f := newForceGraph(ns, nil, nil)
	for j := range f.Positions {
		if j < 50 {
			f.Positions[j] = graphVector{}
		}
	}
	for j := 0; j < 8; j++ {
		f.Step(-1)
	}
	for _, p := range f.Positions {
		if math.IsNaN(p.X) || math.IsInf(p.X, 0) || math.IsNaN(p.Y) || math.IsInf(p.Y, 0) {
			t.Fatal(p)
		}
	}
	if graphRadius(20, 100, 100) <= graphRadius(0, 100, 100) {
		t.Fatal("connected nodes should be larger")
	}
}
func TestGraphMainViewFitsDesktopWidths(t *testing.T) {
	for w := 680; w <= 2600; w++ {
		z := knowledgeWorkspaceLayout(w, 500)
		if z.MainW < 380 || z.MainX < z.Pad+z.Left || z.Bottom <= z.Top {
			t.Fatal(w, z)
		}
		end := z.MainX + z.MainW
		if z.Right > 0 {
			if z.RightX < end+z.Gap {
				t.Fatal("overlap", w, z)
			}
			end = z.RightX + z.Right
		}
		if end != w-z.Pad {
			t.Fatal("outside viewport", w, z)
		}
	}
}
func BenchmarkGraphForce1500(b *testing.B) {
	ns, edges := graphFixture(1500)
	f := newForceGraph(ns, edges, nil)
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		f.Step(-1)
	}
}
func BenchmarkGraphFilter1500(b *testing.B) {
	ns, edges := graphFixture(1500)
	o := defaultGraphOptions()
	o.Filter = "path:Group1"
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		graphSelection(ns, edges, -1, false, o)
	}
}
