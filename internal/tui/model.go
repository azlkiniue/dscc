package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/azlkiniue/dscc/internal/docker"
	"github.com/azlkiniue/dscc/internal/stale"
	"github.com/azlkiniue/dscc/pkg"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	table "github.com/charmbracelet/lipgloss/table"
	"github.com/dustin/go-humanize"
)

type Model struct {
	ctx       context.Context
	api       docker.DockerAPI
	minAge    time.Duration
	list      []pkg.ContainerSummary
	cursor    int
	selected  map[string]bool
	status    string
	confirm   bool
	quitting  bool
	width     int
	height    int
	scrollPos int
}

func NewModel(ctx context.Context, api docker.DockerAPI, minAge time.Duration, initial []pkg.ContainerSummary) *Model {
	return &Model{
		ctx:      ctx,
		api:      api,
		minAge:   minAge,
		list:     initial,
		cursor:   0,
		selected: make(map[string]bool),
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

// deleteResultMsg is sent when an asynchronous delete operation completes.
type deleteResultMsg struct {
	Removed []string
	Err     error
}

// deleteCmd returns a tea.Cmd that removes the provided ids via the API and
// returns a deleteResultMsg when finished.
func deleteCmd(ctx context.Context, api docker.DockerAPI, ids []string, removeVolumes bool) tea.Cmd {
	return func() tea.Msg {
		var removed []string
		for _, id := range ids {
			if err := api.RemoveContainer(ctx, id, removeVolumes); err == nil {
				removed = append(removed, id)
			}
			// small sleep to allow events to settle (keeps behavior similar to before)
			time.Sleep(100 * time.Millisecond)
		}
		return deleteResultMsg{Removed: removed, Err: nil}
	}
}

func (m *Model) Refresh() error {
	l, err := stale.FetchNonRunning(m.ctx, m.api, m.minAge)
	if err != nil {
		m.status = fmt.Sprintf("refresh error: %v", err)
		return err
	}
	m.list = l
	// clear selections that no longer exist
	for id := range m.selected {
		found := false
		for _, c := range l {
			if c.ID == id {
				found = true
				break
			}
		}
		if !found {
			delete(m.selected, id)
		}
	}
	if m.cursor >= len(m.list) {
		m.cursor = 0
	}
	m.status = fmt.Sprintf("refreshed %d containers", len(l))
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		k := msg.String()
		switch k {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "j", "down":
			if len(m.list) == 0 {
				return m, nil
			}
			if m.cursor < len(m.list)-1 {
				m.cursor++
			}
			// handle scrolling
			avail := max(m.height-7, 1)
			if m.cursor >= m.scrollPos+avail {
				m.scrollPos++
			}
		case "k", "up":
			if len(m.list) == 0 {
				return m, nil
			}
			if m.cursor > 0 {
				m.cursor--
			}
			if m.cursor < m.scrollPos {
				m.scrollPos--
			}
		case " ":
			if len(m.list) == 0 {
				return m, nil
			}
			id := m.list[m.cursor].ID
			if m.selected[id] {
				delete(m.selected, id)
			} else {
				m.selected[id] = true
			}
		case "a":
			if len(m.selected) == len(m.list) {
				m.selected = make(map[string]bool)
			} else {
				for _, c := range m.list {
					m.selected[c.ID] = true
				}
			}
		case "r":
			_ = m.Refresh()
		case "d":
			if len(m.selected) == 0 {
				m.status = "no containers selected"
			} else {
				m.confirm = true
			}
		case "D":
			for _, c := range m.list {
				m.selected[c.ID] = true
			}
			if len(m.selected) > 0 {
				m.confirm = true
			}
		case "y":
			if m.confirm {
				// collect ids to delete and run as a tea.Cmd so Update receives a completion message
				ids := make([]string, 0, len(m.selected))
				for id := range m.selected {
					ids = append(ids, id)
				}
				m.status = "deleting..."
				return m, deleteCmd(m.ctx, m.api, ids, false)
			}
		case "n":
			if m.confirm {
				m.confirm = false
				m.status = "delete cancelled"
			}
		case "enter":
			if len(m.list) > 0 {
				c := m.list[m.cursor]
				m.status = fmt.Sprintf("%s %s %s", c.Name, c.ID[:12], c.Image)
			}
		}
	}
	// handle async delete completion
	switch msg := msg.(type) {
	case deleteResultMsg:
		// refresh view, clear selections and show completion
		_ = m.Refresh()
		m.selected = make(map[string]bool)
		m.confirm = false
		if msg.Err != nil {
			m.status = fmt.Sprintf("delete errors: %v", msg.Err)
		} else {
			m.status = "delete complete"
		}
		return m, nil
	}
	return m, nil
}

func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	var b strings.Builder

	headerStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("51")).Bold(true).Align(lipgloss.Center)
	cellStyle := lipgloss.NewStyle().Padding(0, 1)
	oddRowStyle := cellStyle.Foreground(lipgloss.Color("244"))
	evenRowStyle := cellStyle.Foreground(lipgloss.Color("250"))
	// style for the currently focused (cursor) row
	highlightStyle := cellStyle.Background(lipgloss.Color("51")).Foreground(lipgloss.Color("0")).Bold(true)
	// style for selected rows (when space/selected)
	selectedStyle := cellStyle.Foreground(lipgloss.Color("1")).Bold(true)

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("51"))).
		StyleFunc(func(row, col int) lipgloss.Style {
			// header
			if row == table.HeaderRow {
				return headerStyle
			}
			// map the table row back to the index in m.list.
			idx := m.scrollPos + row
			// bounds check (defensive)
			if idx < 0 || idx >= len(m.list) {
				if row%2 == 0 {
					return evenRowStyle
				}
				return oddRowStyle
			}
			// focused row gets the highlight style
			if idx == m.cursor {
				return highlightStyle
			}
			// selected rows get their own style
			if m.selected[m.list[idx].ID] {
				return selectedStyle
			}
			// fall back to alternating row colors
			if row%2 == 0 {
				return evenRowStyle
			}
			return oddRowStyle
		}).
		Headers("#", "AGE", "NAME", "CONTAINER", "IMAGE")

	// calculate available height
	avail := max(m.height-7, 1)
	end := min(m.scrollPos+avail, len(m.list))
	for i := m.scrollPos; i < end; i++ {
		c := m.list[i]
		var age string
		if !c.FinishedAt.IsZero() {
			age = humanize.Time(c.FinishedAt)
		} else if !c.CreatedAt.IsZero() {
			age = humanize.Time(c.CreatedAt)
		} else {
			age = c.Age.String()
		}
		name := c.Name
		id := c.ID
		if len(id) > 12 {
			id = id[:12]
		}
		image := c.Image
		if len(image) > 40 {
			image = image[:37] + "..."
		}
		sel := " "
		if m.selected[c.ID] {
			sel = "x"
		}
		t.Row(fmt.Sprintf("%d. [%s]", i+1, sel), age, name, id, image)
	}

	b.WriteString(t.Render())
	b.WriteString("\n")
	if len(m.list) > avail {
		scrollInfo := fmt.Sprintf("(%d-%d of %d) Use ↑↓ to scroll", m.scrollPos+1, end, len(m.list))
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("243")).Render(scrollInfo))
		b.WriteString("\n")
	}

	switch {
	case m.confirm:
		fmt.Fprintf(&b, "CONFIRM delete %d containers? (y/n)\n", len(m.selected))
	default:
		b.WriteString("controls: j/k down/up • space select • a select-all • d delete selected • D delete all • r refresh • q quit\n")
	}
	if m.status != "" {
		b.WriteString("status: " + m.status + "\n")
	}
	return b.String()
}
