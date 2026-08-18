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
	pickerBorder = lipgloss.NormalBorder()
	pickerBox    = lipgloss.NewStyle().
			Border(pickerBorder).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(1, 2)

	pickerActive = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")).
			Bold(true)

	pickerDimmed = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))

	pickerMatch = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Bold(true)
)

type pickerKeyMap struct {
	Up     key.Binding
	Down   key.Binding
	Enter  key.Binding
	Esc    key.Binding
	Tab    key.Binding
	Filter key.Binding
}

var pickerKeys = pickerKeyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k")),
	Down:   key.NewBinding(key.WithKeys("down", "j")),
	Enter:  key.NewBinding(key.WithKeys("enter", "l")),
	Esc:    key.NewBinding(key.WithKeys("esc", "q", "ctrl+c")),
	Tab:    key.NewBinding(key.WithKeys("tab")),
	Filter: key.NewBinding(key.WithKeys("/")),
}

type pickerItem struct {
	title    string
	slug     string
	filePath string
	isNote   bool
}

func (i pickerItem) Title() string       { return i.title }
func (i pickerItem) Description() string { return i.slug }
func (i pickerItem) FilterValue() string { return i.title + " " + i.slug }

type pickerView int

const (
	pickerWorkspaces pickerView = iota
	pickerNotes
)

type pickerModel struct {
	store       *core.Store
	textInput   textinput.Model
	view        pickerView
	workspaces  []string
	notes       []core.Note
	filtered    []pickerItem
	cursor      int
	selected    string
	filePath    string
	editor      string
	quit        bool
	done        bool
	err         error
}

func NewPickerModel(store *core.Store, editor string) pickerModel {
	ti := textinput.New()
	ti.Placeholder = "filter..."
	ti.CharLimit = 100

	return pickerModel{
		store:     store,
		textInput: ti,
		editor:    editor,
	}
}

func (m pickerModel) Init() tea.Cmd {
	return m.loadWorkspaces
}

func (m pickerModel) loadWorkspaces() tea.Msg {
	ws, err := m.store.ListWorkspaces()
	if err != nil {
		return pickerErrMsg{err}
	}
	return pickerWorkspacesMsg{ws}
}

func (m pickerModel) loadNotes(workspace string) tea.Cmd {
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
		m.filtered = make([]pickerItem, len(msg.notes))
		for i, n := range msg.notes {
			tags := ""
			if n.Tags != "" {
				tags = " [" + n.Tags + "]"
			}
			m.filtered[i] = pickerItem{
				title:    n.Title + tags,
				slug:     n.Slug,
				filePath: n.FilePath,
				isNote:   true,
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
				m.loadWorkspaces()
				return m, nil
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

		case key.Matches(msg, pickerKeys.Tab):
			if m.view == pickerWorkspaces && len(m.filtered) > 0 {
				ws := m.filtered[m.cursor].slug
				m.store.UseWorkspace(ws)
				m.view = pickerNotes
				m.textInput.Reset()
				return m, m.loadNotes(ws)
			}

		case key.Matches(msg, pickerKeys.Enter):
			if len(m.filtered) == 0 {
				return m, nil
			}
			item := m.filtered[m.cursor]

			if m.view == pickerWorkspaces {
				m.store.UseWorkspace(item.slug)
				m.view = pickerNotes
				m.textInput.Reset()
				return m, m.loadNotes(item.slug)
			}

			filePath := m.store.NoteFilePath(item.slug)
			return m, func() tea.Msg {
				return pickerSelectedMsg{filePath: filePath}
			}
		}
	}

	return m, nil
}

func (m *pickerModel) applyFilter() {
	query := strings.ToLower(m.textInput.Value())
	var source []pickerItem

	if m.view == pickerWorkspaces {
		source = make([]pickerItem, len(m.workspaces))
		for i, ws := range m.workspaces {
			current := ""
			if ws == m.store.CurrentWorkspace() {
				current = " *"
			}
			source[i] = pickerItem{title: ws + current, slug: ws, isNote: false}
		}
	} else {
		source = make([]pickerItem, len(m.notes))
		for i, n := range m.notes {
			tags := ""
			if n.Tags != "" {
				tags = " [" + n.Tags + "]"
			}
			source[i] = pickerItem{title: n.Title + tags, slug: n.Slug, filePath: n.FilePath, isNote: true}
		}
	}

	if query == "" {
		m.filtered = source
		m.cursor = 0
		return
	}

	var matched []pickerItem
	for _, item := range source {
		if fuzzyMatch(query, strings.ToLower(item.title)) {
			matched = append(matched, item)
		}
	}
	m.filtered = matched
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

	title := "workspaces"
	hint := "[tab] switch  [enter] select  [q] quit"
	if m.view == pickerNotes {
		title = "notes"
		hint = "[enter] edit  [tab/esc] back  [q] quit"
	}

	b.WriteString(pickerActive.Render("  " + title))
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
		if i == m.cursor {
			cursor = pickerActive.Render("▸ ")
		}

		title := item.title
		if i == m.cursor {
			title = pickerActive.Render(item.title)
		}

		b.WriteString(fmt.Sprintf("%s%s\n", cursor, title))
	}

	if len(m.filtered) == 0 {
		b.WriteString(pickerDimmed.Render("  no matches"))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(pickerDimmed.Render("  "+hint))
	b.WriteString("\n")

	return b.String()
}

func RunPicker(store *core.Store, editor string) (string, error) {
	p := tea.NewProgram(
		NewPickerModel(store, editor),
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
