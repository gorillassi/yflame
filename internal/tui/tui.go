package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"yflame/internal/flame"
)

type rect struct {
	frame *flame.Frame
	x, y  int
	w     int
}

type Model struct {
	root      *flame.Frame
	viewRoot  *flame.Frame
	zoomStack []*flame.Frame
	cursor    *flame.Frame

	rects    []rect
	byDepth  map[int][]rect
	maxDepth int

	width  int
	height int
	scroll int

	searching bool
	input     textinput.Model
	query     string
	matches   []*flame.Frame
	matchIdx  int
	matchSet  map[*flame.Frame]bool
}

func New(root *flame.Frame) Model {
	ti := textinput.New()
	ti.Placeholder = "search function..."
	ti.CharLimit = 128

	return Model{
		root:     root,
		viewRoot: root,
		cursor:   root,
		byDepth:  make(map[int][]rect),
		input:    ti,
		matchSet: make(map[*flame.Frame]bool),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.rebuild()
		m.ensureVisible()
		return m, nil
	case tea.KeyMsg:
		if m.searching {
			return m.handleSearch(msg)
		}
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		m.move(0, -1)
	case "down", "j":
		m.move(0, 1)
	case "left", "h":
		m.move(-1, 0)
	case "right", "l":
		m.move(1, 0)
	case "enter":
		if m.cursor != nil && m.cursor != m.viewRoot && len(m.cursor.Children) > 0 {
			m.zoomStack = append(m.zoomStack, m.viewRoot)
			m.viewRoot = m.cursor
			m.scroll = 0
			m.rebuild()
		}
	case "esc", "backspace":
		if len(m.zoomStack) > 0 {
			m.viewRoot = m.zoomStack[len(m.zoomStack)-1]
			m.zoomStack = m.zoomStack[:len(m.zoomStack)-1]
			m.scroll = 0
			m.rebuild()
			m.ensureVisible()
		}
	case "r":
		m.zoomStack = nil
		m.viewRoot = m.root
		m.cursor = m.root
		m.scroll = 0
		m.rebuild()
	case "/":
		m.searching = true
		m.input.SetValue("")
		m.input.Focus()
	case "n":
		m.nextMatch(1)
	case "N":
		m.nextMatch(-1)
	case "c":
		m.query = ""
		m.matches = nil
		m.matchSet = make(map[*flame.Frame]bool)
	}
	return m, nil
}

func (m Model) handleSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		q := m.input.Value()
		m.searching = false
		m.input.Blur()
		if q != "" {
			m.query = q
			m.matches = flame.Search(m.viewRoot, q)
			m.matchSet = make(map[*flame.Frame]bool)
			for _, f := range m.matches {
				m.matchSet[f] = true
			}
			m.matchIdx = 0
			if len(m.matches) > 0 {
				m.cursor = m.matches[0]
				m.ensureVisible()
			}
		}
		return m, nil
	case "esc":
		m.searching = false
		m.input.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) nextMatch(dir int) {
	if len(m.matches) == 0 {
		return
	}
	m.matchIdx = (m.matchIdx + dir + len(m.matches)) % len(m.matches)
	m.cursor = m.matches[m.matchIdx]
	m.ensureVisible()
}

func (m *Model) rebuild() {
	m.rects = nil
	m.byDepth = make(map[int][]rect)
	m.maxDepth = 0

	if m.width < 1 || m.viewRoot.Total == 0 {
		return
	}

	var build func(f *flame.Frame, x, y, w int)
	build = func(f *flame.Frame, x, y, w int) {
		if w < 1 {
			return
		}
		r := rect{frame: f, x: x, y: y, w: w}
		m.rects = append(m.rects, r)
		m.byDepth[y] = append(m.byDepth[y], r)
		if y > m.maxDepth {
			m.maxDepth = y
		}

		cx := x
		var cum float64
		total := float64(f.Total)
		for _, child := range f.Children {
			if child.Total == 0 {
				continue
			}
			cum += float64(child.Total) / total
			endX := x + int(cum*float64(w))
			cw := endX - cx
			if cw < 1 {
				cw = 1
				endX = cx + 1
			}
			if endX > x+w {
				cw = x + w - cx
				endX = x + w
			}
			if cw > 0 {
				build(child, cx, y+1, cw)
			}
			cx = endX
			if cx >= x+w {
				break
			}
		}
	}

	build(m.viewRoot, 0, 0, m.width)

	found := false
	for i := range m.rects {
		if m.rects[i].frame == m.cursor {
			found = true
			break
		}
	}
	if !found {
		m.cursor = m.viewRoot
	}
}

func (m *Model) move(dx, dy int) {
	if m.cursor == nil || len(m.rects) == 0 {
		return
	}

	var cur *rect
	for i := range m.rects {
		if m.rects[i].frame == m.cursor {
			cur = &m.rects[i]
			break
		}
	}
	if cur == nil {
		m.cursor = m.viewRoot
		return
	}

	if dy != 0 {
		ty := cur.y + dy
		row := m.byDepth[ty]
		if len(row) == 0 {
			return
		}
		mid := cur.x + cur.w/2
		best := &row[0]
		bestDist := iabs(row[0].x + row[0].w/2 - mid)
		for i := 1; i < len(row); i++ {
			d := iabs(row[i].x + row[i].w/2 - mid)
			if d < bestDist {
				best = &row[i]
				bestDist = d
			}
		}
		m.cursor = best.frame
	} else if dx != 0 {
		row := m.byDepth[cur.y]
		idx := -1
		for i := range row {
			if row[i].frame == m.cursor {
				idx = i
				break
			}
		}
		if idx < 0 {
			return
		}
		ni := idx + dx
		if ni >= 0 && ni < len(row) {
			m.cursor = row[ni].frame
		}
	}
	m.ensureVisible()
}

func (m *Model) ensureVisible() {
	if m.cursor == nil {
		return
	}
	for i := range m.rects {
		if m.rects[i].frame == m.cursor {
			gh := m.graphH()
			y := m.rects[i].y
			if y < m.scroll {
				m.scroll = y
			} else if y >= m.scroll+gh {
				m.scroll = y - gh + 1
			}
			return
		}
	}
}

func (m Model) graphH() int {
	h := m.height - 4
	if m.searching {
		h--
	}
	if h < 1 {
		h = 1
	}
	return h
}

// ── View ────────────────────────────────────────────────────

func (m Model) View() string {
	if m.width == 0 {
		return ""
	}

	var b strings.Builder

	title := "🔥 yflame — Interactive Flame Graph"
	b.WriteString(hdrStyle.Width(m.width).Render(title))
	b.WriteByte('\n')

	b.WriteString(sepStyle.Render(strings.Repeat("-", m.width)))
	b.WriteByte('\n')

	gh := m.graphH()
	for row := 0; row < gh; row++ {
		y := row + m.scroll
		b.WriteString(m.renderRow(y))
		b.WriteByte('\n')
	}

	b.WriteString(m.statusBar())
	b.WriteByte('\n')

	if m.searching {
		b.WriteString(accentStyle.Render("/") + " " + m.input.View())
	} else {
		b.WriteString(helpStyle.Render(
			"hjkl/arrows Navigate | Enter Zoom | Esc Back | r Reset | / Search | n/N Match | c Clear | q Quit"))
	}

	return b.String()
}

func (m Model) renderRow(y int) string {
	row := m.byDepth[y]
	if len(row) == 0 {
		return strings.Repeat(" ", m.width)
	}

	var b strings.Builder
	cx := 0

	for i := range row {
		r := &row[i]
		if r.x > cx {
			b.WriteString(strings.Repeat(" ", r.x-cx))
			cx = r.x
		}

		isCur := m.cursor == r.frame
		isMatch := m.matchSet[r.frame]

		var bg, fg lipgloss.Color
		switch {
		case isCur:
			bg = lipgloss.Color("#5f00ff")
			fg = lipgloss.Color("#ffffff")
		case isMatch:
			bg = lipgloss.Color("#00d787")
			fg = lipgloss.Color("#000000")
		default:
			bg = frameColor(r.frame.Name)
			fg = lipgloss.Color("#111111")
		}

		s := lipgloss.NewStyle().Background(bg).Foreground(fg).Bold(isCur)
		label := fitLabel(r.frame.Name, r.w)
		b.WriteString(s.Render(label))
		cx = r.x + r.w
	}

	if cx < m.width {
		b.WriteString(strings.Repeat(" ", m.width-cx))
	}

	return b.String()
}

func (m Model) statusBar() string {
	if m.cursor == nil {
		return statStyle.Width(m.width).Render("")
	}
	f := m.cursor
	pct := 0.0
	selfPct := 0.0
	if m.viewRoot.Total > 0 {
		pct = float64(f.Total) / float64(m.viewRoot.Total) * 100
		selfPct = float64(f.Self) / float64(m.viewRoot.Total) * 100
	}
	s := fmt.Sprintf(" %s | total: %d (%.1f%%) | self: %d (%.1f%%)",
		f.Name, f.Total, pct, f.Self, selfPct)
	if len(m.matches) > 0 {
		s += fmt.Sprintf(" | match %d/%d", m.matchIdx+1, len(m.matches))
	}
	if len(m.zoomStack) > 0 {
		s += " | zoomed"
	}
	return statStyle.Width(m.width).Render(s)
}

// ── Styles ──────────────────────────────────────────────────

var (
	hdrStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ff6633")).Background(lipgloss.Color("#1a1a1a"))
	sepStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#555555"))
	statStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#eeeeee")).Background(lipgloss.Color("#333333"))
	helpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#777777"))
	accentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff6633")).Bold(true)
)

var warmPalette = []string{
	"#e25303", "#d94e09", "#e06010", "#e87218",
	"#f08420", "#f89628", "#e0a830", "#c84e10",
	"#d05a18", "#d86620", "#e07228", "#e87e30",
	"#c04010", "#c84c18", "#d05820", "#d86428",
	"#f06030", "#e85028", "#f07038", "#e86040",
}

func frameColor(name string) lipgloss.Color {
	return lipgloss.Color(warmPalette[fnv32a(name)%uint32(len(warmPalette))])
}

func fnv32a(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

// ── Helpers ─────────────────────────────────────────────────

func fitLabel(name string, w int) string {
	if w <= 0 {
		return ""
	}
	if w <= 2 {
		return strings.Repeat(" ", w)
	}
	inner := w - 2
	var label string
	if len(name) <= inner {
		label = name
	} else if inner > 3 {
		label = name[:inner-2] + ".."
	} else {
		label = name[:inner]
	}
	total := w - len(label)
	left := total / 2
	right := total - left
	return strings.Repeat(" ", left) + label + strings.Repeat(" ", right)
}

func iabs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
