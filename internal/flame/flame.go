package flame

import (
	"bufio"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Frame represents a single node in the flame tree.
type Frame struct {
	Name     string
	Self     int
	Total    int
	Children []*Frame
	Parent   *Frame
	Depth    int
}

// ParseCollapsed reads collapsed/folded stack traces and builds a flame tree.
// Input format: func_a;func_b;func_c <count>
func ParseCollapsed(r io.Reader) (*Frame, error) {
	root := &Frame{Name: "all"}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1<<20), 1<<20)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line[0] == '#' {
			continue
		}

		idx := strings.LastIndexByte(line, ' ')
		if idx < 0 {
			continue
		}

		count, err := strconv.Atoi(strings.TrimSpace(line[idx+1:]))
		if err != nil {
			continue
		}

		parts := strings.Split(line[:idx], ";")
		node := root
		for i, name := range parts {
			var child *Frame
			for _, c := range node.Children {
				if c.Name == name {
					child = c
					break
				}
			}
			if child == nil {
				child = &Frame{
					Name:   name,
					Parent: node,
					Depth:  i + 1,
				}
				node.Children = append(node.Children, child)
			}
			node = child
		}
		node.Self += count
	}

	computeTotals(root)
	sortByTotal(root)

	return root, scanner.Err()
}

func computeTotals(f *Frame) int {
	f.Total = f.Self
	for _, c := range f.Children {
		f.Total += computeTotals(c)
	}
	return f.Total
}

func sortByTotal(f *Frame) {
	sort.Slice(f.Children, func(i, j int) bool {
		return f.Children[i].Total > f.Children[j].Total
	})
	for _, c := range f.Children {
		sortByTotal(c)
	}
}

// MaxDepth returns the maximum depth in the tree.
func MaxDepth(f *Frame) int {
	d := f.Depth
	for _, c := range f.Children {
		if cd := MaxDepth(c); cd > d {
			d = cd
		}
	}
	return d
}

// Search returns all frames whose name contains query (case-insensitive).
func Search(root *Frame, query string) []*Frame {
	var out []*Frame
	q := strings.ToLower(query)
	var walk func(*Frame)
	walk = func(f *Frame) {
		if strings.Contains(strings.ToLower(f.Name), q) {
			out = append(out, f)
		}
		for _, c := range f.Children {
			walk(c)
		}
	}
	walk(root)
	return out
}
