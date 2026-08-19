package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/bala/notes/internal/core"
)

var (
	pickerActive = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")).
			Bold(true)

	pickerDimmed = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))
)

type pickerKeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Enter  key.Binding
	Esc    key.Binding
	Filter key.Binding
}

var pickerKeys = pickerKeyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k")),
	Down:   key.NewBinding(key.WithKeys("down", "j")),
	Enter:  key.NewBinding(key.WithKeys("enter", "l")),
	Esc:    key.NewBinding(key.WithKeys("esc", "q", "ctrl+c")),
	Filter: key.NewBinding(key.WithKeys("/")),
}

type pickerView int

const (
	pickerWorkspaces pickerView = iota
	pickerNotes
)

type pickerItem struct {
	title     string
	slug      string
	workspace string
	isNote    bool
}

type pickerModel struct {
	store          *core.Store
	textInput      textinput.Model
	view           pickerView
	workspaces     []string
	notes          []core.Note
	filtered       []pickerItem
	filteredNotes  []core.Note
	cursor         int
	selectedWS     string
	filePath       string
	quit           bool
	done           bool
	err            error
}

func NewPickerModel(store *core.Store) pickerModel {
	ti := textinput.New()
	ti.Placeholder = "filter..."
	ti.CharLimit = 100

	return pickerModel{
		store:     store,
		textInput: ti,
		selectedWS: store.CurrentWorkspace(),
	}
}

func (m pickerModel) Init() tea.Cmd {
	return m.LoadWorkspaces
}

func (m pickerModel) LoadWorkspaces() tea.Msg {
	ws, err := m.store.ListWorkspaces()
	if err != nil {
		return pickerErrMsg{err}
	}
	return pickerWorkspacesMsg{ws}
}

func (m pickerModel) LoadNotes(workspace string) tea.Cmd {
	return func() tea.Msg {
		notes, err := m.store.ListNotes(workspace)
		if err != nil {
			return pickerErrMsg{err}
		}
		return pickerNotesMsg{notes}
	}
}

type pickerWorkspacesMsg struct{ workspaces []string }
type pickerNotesMsg struct{ notes []core.Note }
type pickerErrMsg struct{ err error }
type pickerSelectedMsg struct {
	filePath string
}

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m, nil

	case pickerWorkspacesMsg:
		m.workspaces = msg.workspaces
		m.filtered = make([]pickerItem, len(msg.workspaces))
		for i, ws := range msg.workspaces {
			current := ""
			if ws == m.store.CurrentWorkspace() {
				current = " *"
			}
			m.filtered[i] = pickerItem{
				title:  ws + current,
				slug:   ws,
				isNote: false,
			}
		}
		m.cursor = 0
		return m, nil

	case pickerNotesMsg:
		m.notes = msg.notes
		m.filteredNotes = msg.notes
		m.filtered = make([]pickerItem, len(msg.notes))
		for i, n := range msg.notes {
			tags := ""
			if n.Tags != "" {
				tags = " [" + n.Tags + "]"
			}
			m.filtered[i] = pickerItem{
				title:     n.Title + tags,
				slug:      n.Slug,
				workspace: n.Workspace,
				isNote:    true,
			}
		}
		m.cursor = 0
		return m, nil

	case pickerErrMsg:
		m.err = msg.err
		return m, tea.Quit

	case pickerSelectedMsg:
		m.filePath = msg.filePath
		m.done = true
		return m, tea.Quit

	case tea.KeyMsg:
		if m.textInput.Focused() {
			switch msg.Type {
			case tea.KeyEsc:
				m.textInput.Blur()
				m.textInput.Reset()
				m.applyFilter()
				return m, nil
			case tea.KeyEnter:
				m.textInput.Blur()
				m.applyFilter()
				return m, nil
			}
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			m.applyFilter()
			return m, cmd
		}

		switch {
		case key.Matches(msg, pickerKeys.Esc):
			if m.view == pickerNotes {
				m.view = pickerWorkspaces
				m.textInput.Reset()
				return m, m.LoadWorkspaces
			}
			m.quit = true
			return m, tea.Quit

		case key.Matches(msg, pickerKeys.Filter):
			m.textInput.Focus()
			m.textInput.Reset()
			return m, textinput.Blink

		case key.Matches(msg, pickerKeys.Up):
			if m.cursor > 0 {
				m.cursor--
			}

		case key.Matches(msg, pickerKeys.Down):
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}

		case key.Matches(msg, pickerKeys.Enter):
			if m.view == pickerWorkspaces {
				if len(m.filtered) == 0 {
					return m, nil
				}
				m.selectedWS = m.filtered[m.cursor].slug
				m.view = pickerNotes
				m.textInput.Reset()
				return m, m.LoadNotes(m.selectedWS)
			}

			// notes view
			if len(m.filtered) == 0 {
				return m, nil
			}
			item := m.filtered[m.cursor]
			filePath := m.store.AbsPath(item.workspace + "/" + item.slug + ".md")
			return m, func() tea.Msg {
				return pickerSelectedMsg{filePath: filePath}
			}
		}
	}

	return m, nil
}

func (m *pickerModel) applyFilter() {
	query := strings.ToLower(m.textInput.Value())

	if m.view == pickerWorkspaces {
		if query == "" {
			m.filtered = make([]pickerItem, len(m.workspaces))
			for i, ws := range m.workspaces {
				m.filtered[i] = pickerItem{title: ws, slug: ws, isNote: false}
			}
		} else {
			var matched []pickerItem
			for _, ws := range m.workspaces {
				if fuzzyMatch(query, strings.ToLower(ws)) {
					matched = append(matched, pickerItem{title: ws, slug: ws, isNote: false})
				}
			}
			m.filtered = matched
		}
		m.cursor = 0
		return
	}

	// notes view
	var source []core.Note
	if query == "" {
		source = m.notes
	} else {
		for _, n := range m.notes {
			title := strings.ToLower(n.Title)
			if fuzzyMatch(query, title) {
				source = append(source, n)
			}
		}
	}
	m.filteredNotes = source
	m.filtered = make([]pickerItem, len(source))
	for i, n := range source {
		tags := ""
		if n.Tags != "" {
			tags = " [" + n.Tags + "]"
		}
		m.filtered[i] = pickerItem{
			title:     n.Title + tags,
			slug:      n.Slug,
			workspace: n.Workspace,
			isNote:    true,
		}
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = 0
	}
}

func fuzzyMatch(query, s string) bool {
	qi := 0
	for i := 0; i < len(s) && qi < len(query); i++ {
		if s[i] == query[qi] {
			qi++
		}
	}
	return qi == len(query)
}

func (m pickerModel) View() string {
	if m.quit || m.done {
		return ""
	}

	var b strings.Builder

	if m.view == pickerNotes {
		b.WriteString(pickerActive.Render("  notes " + pickerDimmed.Render("("+m.selectedWS+")")))
	} else {
		b.WriteString(pickerActive.Render("  workspaces"))
	}
	b.WriteString("\n\n")

	if m.textInput.Focused() {
		b.WriteString("  " + m.textInput.View())
		b.WriteString("\n\n")
	}

	maxShow := 20
	start := 0
	end := len(m.filtered)
	if end > maxShow {
		if m.cursor >= maxShow/2 {
			start = m.cursor - maxShow/2
		}
		end = start + maxShow
		if end > len(m.filtered) {
			end = len(m.filtered)
			start = end - maxShow
		}
	}

	for i := start; i < end; i++ {
		item := m.filtered[i]
		cursor := "  "
		title := item.title
		if i == m.cursor {
			cursor = pickerActive.Render("▸ ")
			title = pickerActive.Render(item.title)
		}
		b.WriteString(fmt.Sprintf("%s%s\n", cursor, title))
	}

	if len(m.filtered) == 0 {
		b.WriteString(pickerDimmed.Render("  no matches"))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	var hint string
	if m.view == pickerNotes {
		hint = "[enter] edit  [esc] back  [/] filter  [q] quit"
	} else {
		hint = "[enter] open workspace  [/] filter  [q] quit"
	}
	b.WriteString(pickerDimmed.Render("  " + hint))
	b.WriteString("\n")

	return b.String()
}

func RunPicker(store *core.Store) (string, error) {
	p := tea.NewProgram(
		NewPickerModel(store),
		tea.WithAltScreen(),
	)
	m, err := p.Run()
	if err != nil {
		return "", err
	}

	pm := m.(pickerModel)
	if pm.err != nil {
		return "", pm.err
	}
	if pm.done && pm.filePath != "" {
		return pm.filePath, nil
	}
	return "", nil
}