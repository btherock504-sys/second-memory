package main

import (
	"hash/fnv"
	"math"
	"regexp"
	"sort"
	"strings"
)

type graphOptions struct {
	Filter      string `json:"filter,omitempty"`
	HideOrphans bool   `json:"hide_orphans,omitempty"`
	ShowLabels  bool   `json:"show_labels"`
	ColorBy     string `json:"color_by"`
	Depth       int    `json:"depth"`
	NodeSize    int    `json:"node_size"`
}

func defaultGraphOptions() graphOptions {
	return graphOptions{ShowLabels: true, ColorBy: "folder", Depth: 1, NodeSize: 100}
}
func sanitizeGraphOptions(o graphOptions) graphOptions {
	if o.ColorBy != "folder" && o.ColorBy != "tag" && o.ColorBy != "none" {
		o.ColorBy = "folder"
	}
	if o.Depth < 1 || o.Depth > 3 {
		o.Depth = 1
	}
	if o.NodeSize < 60 || o.NodeSize > 180 {
		o.NodeSize = 100
	}
	return o
}

var inlineTag = regexp.MustCompile(`(?:^|[\s(])#([\pL\pN_][\pL\pN_/-]*)`)

func noteTags(body string) []string {
	seen := map[string]bool{}
	for _, tag := range frontmatterTags(body) {
		seen[tag] = true
	}
	for _, m := range inlineTag.FindAllStringSubmatch(maskNoteCode(body), -1) {
		seen[strings.ToLower(m[1])] = true
	}
	out := make([]string, 0, len(seen))
	for tag := range seen {
		out = append(out, tag)
	}
	sort.Strings(out)
	return out
}
func noteGroup(n Note, mode string) string {
	if mode == "none" {
		return "All notes"
	}
	if mode == "tag" {
		tags := noteTags(n.Text)
		if len(tags) > 0 {
			return "#" + tags[0]
		}
		return "Untagged"
	}
	title := strings.ReplaceAll(n.Title, `\`, "/")
	if k := strings.IndexByte(title, '/'); k >= 0 {
		return title[:k]
	}
	return "Notes"
}
func stableHash(s string) uint32 { h := fnv.New32a(); _, _ = h.Write([]byte(s)); return h.Sum32() }
func graphQueryMatches(n Note, query string, tags []string) bool {
	for _, term := range strings.Fields(strings.ToLower(query)) {
		switch {
		case strings.HasPrefix(term, "path:"):
			if !strings.Contains(strings.ToLower(n.Title), strings.TrimPrefix(term, "path:")) {
				return false
			}
		case strings.HasPrefix(term, "tag:") || strings.HasPrefix(term, "#"):
			target := strings.TrimPrefix(strings.TrimPrefix(term, "tag:"), "#")
			found := false
			for _, t := range tags {
				if t == target || strings.HasPrefix(t, target+"/") {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		default:
			if !strings.Contains(strings.ToLower(n.Title+"\n"+n.Text), term) {
				return false
			}
		}
	}
	return true
}
func graphSelection(ns []Note, edges [][2]int, root int, local bool, options graphOptions) []int {
	options = sanitizeGraphOptions(options)
	degree := make([]int, len(ns))
	adj := make([][]int, len(ns))
	for _, e := range edges {
		if e[0] < 0 || e[1] < 0 || e[0] >= len(ns) || e[1] >= len(ns) || e[0] == e[1] {
			continue
		}
		degree[e[0]]++
		degree[e[1]]++
		adj[e[0]] = append(adj[e[0]], e[1])
		adj[e[1]] = append(adj[e[1]], e[0])
	}
	allowed := make([]bool, len(ns))
	if local {
		if root < 0 || root >= len(ns) {
			return nil
		}
		allowed[root] = true
		front := []int{root}
		for depth := 0; depth < options.Depth; depth++ {
			var next []int
			for _, j := range front {
				for _, k := range adj[j] {
					if !allowed[k] {
						allowed[k] = true
						next = append(next, k)
					}
				}
			}
			front = next
		}
	} else {
		for j := range allowed {
			allowed[j] = true
		}
	}
	var out []int
	for j, n := range ns {
		if allowed[j] && (!options.HideOrphans || degree[j] > 0) && graphQueryMatches(n, options.Filter, noteTags(n.Text)) {
			out = append(out, j)
		}
	}
	return out
}

type graphVector struct{ X, Y float64 }
type forceGraph struct {
	Positions, Velocity []graphVector
	Edges               [][2]int
	Degree              []int
	Steps               int
}

func newForceGraph(ns []Note, edges [][2]int, previous map[string]graphVector) *forceGraph {
	f := &forceGraph{Positions: make([]graphVector, len(ns)), Velocity: make([]graphVector, len(ns)), Degree: make([]int, len(ns))}
	used := map[[2]int]bool{}
	for _, e := range edges {
		a, b := e[0], e[1]
		if a < 0 || b < 0 || a >= len(ns) || b >= len(ns) || a == b {
			continue
		}
		if a > b {
			a, b = b, a
		}
		edge := [2]int{a, b}
		if !used[edge] {
			f.Edges = append(f.Edges, edge)
			f.Degree[a]++
			f.Degree[b]++
			used[edge] = true
		}
	}
	radius := math.Max(60, math.Sqrt(float64(len(ns)))*16)
	for j, n := range ns {
		if p, ok := previous[n.Title]; ok && !math.IsNaN(p.X) && !math.IsInf(p.X, 0) && !math.IsNaN(p.Y) && !math.IsInf(p.Y, 0) {
			f.Positions[j] = p
			continue
		}
		h := stableHash(n.Title)
		angle := float64(h%100003) / 100003 * math.Pi * 2
		r := radius * math.Sqrt(float64((h>>8)%10001+1)/10002)
		f.Positions[j] = graphVector{math.Cos(angle) * r, math.Sin(angle) * r}
	}
	return f
}

type forceQuad struct {
	cx, cy, half, mass, mx, my float64
	index                      int
	child                      [4]*forceQuad
}

func (q *forceQuad) insert(index int, pos []graphVector, depth int) {
	p := pos[index]
	mass := q.mass
	q.mass++
	q.mx = (q.mx*mass + p.X) / q.mass
	q.my = (q.my*mass + p.Y) / q.mass
	if mass == 0 {
		q.index = index
		return
	}
	if depth >= 20 || q.half < .001 {
		q.index = -1
		return
	}
	if q.child[0] == nil {
		h := q.half / 2
		for j := 0; j < 4; j++ {
			x, y := q.cx-h, q.cy-h
			if j&1 != 0 {
				x = q.cx + h
			}
			if j&2 != 0 {
				y = q.cy + h
			}
			q.child[j] = &forceQuad{cx: x, cy: y, half: h, index: -1}
		}
		if q.index >= 0 {
			old := q.index
			q.index = -1
			q.insertChild(old, pos, depth)
		}
	}
	q.insertChild(index, pos, depth)
}
func (q *forceQuad) insertChild(j int, pos []graphVector, depth int) {
	k := 0
	if pos[j].X >= q.cx {
		k |= 1
	}
	if pos[j].Y >= q.cy {
		k |= 2
	}
	q.child[k].insert(j, pos, depth+1)
}
func (q *forceQuad) repulsion(j int, pos graphVector) (fx, fy float64) {
	if q == nil || q.mass == 0 || (q.index == j && q.mass == 1) {
		return
	}
	dx, dy := pos.X-q.mx, pos.Y-q.my
	d2 := dx*dx + dy*dy + 25
	inside := math.Abs(pos.X-q.cx) <= q.half && math.Abs(pos.Y-q.cy) <= q.half
	if q.child[0] == nil || (!inside && q.half*2/math.Sqrt(d2) < .75) {
		mass := q.mass
		if inside && mass > 1 {
			mass--
		}
		force := 1700 * mass / (d2 * math.Sqrt(d2))
		return dx * force, dy * force
	}
	for _, c := range q.child {
		x, y := c.repulsion(j, pos)
		fx += x
		fy += y
	}
	return
}
func (f *forceGraph) Step(pinned int) float64 {
	if len(f.Positions) < 2 {
		f.Steps++
		return 0
	}
	maxCoord := 1.0
	for _, p := range f.Positions {
		maxCoord = math.Max(maxCoord, math.Max(math.Abs(p.X), math.Abs(p.Y)))
	}
	quad := &forceQuad{half: maxCoord + 1, index: -1}
	for j := range f.Positions {
		quad.insert(j, f.Positions, 0)
	}
	force := make([]graphVector, len(f.Positions))
	cooling := math.Max(.12, 1-float64(f.Steps)/280)
	for j, p := range f.Positions {
		x, y := quad.repulsion(j, p)
		force[j] = graphVector{x - p.X*.0018, y - p.Y*.0018}
	}
	for _, e := range f.Edges {
		a, b := f.Positions[e[0]], f.Positions[e[1]]
		dx, dy := b.X-a.X, b.Y-a.Y
		dist := math.Max(.1, math.Hypot(dx, dy))
		strength := (dist - 64) * .012 / dist
		force[e[0]].X += dx * strength
		force[e[0]].Y += dy * strength
		force[e[1]].X -= dx * strength
		force[e[1]].Y -= dy * strength
	}
	energy := 0.0
	for j := range f.Positions {
		if j == pinned {
			f.Velocity[j] = graphVector{}
			continue
		}
		v := &f.Velocity[j]
		v.X = (v.X + force[j].X*cooling) * .76
		v.Y = (v.Y + force[j].Y*cooling) * .76
		speed := math.Hypot(v.X, v.Y)
		if speed > 9 {
			v.X *= 9 / speed
			v.Y *= 9 / speed
		}
		f.Positions[j].X += v.X
		f.Positions[j].Y += v.Y
		energy += v.X*v.X + v.Y*v.Y
	}
	f.Steps++
	return energy / float64(len(f.Positions))
}
func graphBounds(pos []graphVector, ids []int) (minX, minY, maxX, maxY float64) {
	minX, minY, maxX, maxY = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, j := range ids {
		if j < 0 || j >= len(pos) {
			continue
		}
		p := pos[j]
		minX = math.Min(minX, p.X)
		minY = math.Min(minY, p.Y)
		maxX = math.Max(maxX, p.X)
		maxY = math.Max(maxY, p.Y)
	}
	if math.IsInf(minX, 0) {
		return -1, -1, 1, 1
	}
	return
}
func graphRadius(degree, count, size int) float64 {
	radius := 3.0 + math.Min(7, math.Log2(float64(degree)+1)*1.05)
	if count < 60 {
		radius += 1.3
	}
	return radius * float64(size) / 100
}
