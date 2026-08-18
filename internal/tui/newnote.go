package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/bala/notes/internal/core"
)

type newNoteView int

const (
	newPickWorkspace newNoteView = iota
	newPickTemplate
	newEnterTitle
)

type newNoteModel struct {
	store       *core.Store
	textInput   textinput.Model
	view        newNoteView
	workspaces  []string
	templates   []string
	filteredWS  []string
	filteredTmpl []string
	cursor      int
	title       string
	workspace   string
	tmpl        string
	done        bool
	quit        bool
	err         error
}

func NewNoteModel(store *core.Store) newNoteModel {
	ti := textinput.New()
	ti.Placeholder = "filter..."
	ti.CharLimit = 100

	return newNoteModel{
		store:     store,
		textInput: ti,
		templates: []string{"task", "learning", "meeting", "quick", "project", "bug", "(none)"},
	}
}

func (m newNoteModel) Init() tea.Cmd {
	return m.loadWorkspaces
}

func (m newNoteModel) loadWorkspaces() tea.Msg {
	ws, err := m.store.ListWorkspaces()
	if err != nil {
		return newNoteErrMsg{err}
	}
	return newNoteWorkspacesMsg{ws}
}

type newNoteWorkspacesMsg struct{ workspaces []string }
type newNoteErrMsg struct{ err error }
type newNoteDoneMsg struct {
	title     string
	workspace string
	template  string
}

func (m newNoteModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case newNoteWorkspacesMsg:
		m.workspaces = msg.workspaces
		m.filteredWS = msg.workspaces
		m.cursor = 0
		return m, nil

	case newNoteErrMsg:
		m.err = msg.err
		return m, tea.Quit

	case newNoteDoneMsg:
		m.title = msg.title
		m.workspace = msg.workspace
		m.tmpl = msg.template
		m.done = true
		return m, tea.Quit

	case tea.KeyMsg:
		// handle filter mode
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
			if m.view == newPickTemplate {
				m.view = newPickWorkspace
				m.filteredWS = m.workspaces
				m.cursor = 0
				return m, nil
			}
			if m.view == newEnterTitle {
				m.view = newPickTemplate
				m.filteredTmpl = m.templates
				m.cursor = 0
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
			list := m.currentList()
			if m.cursor < len(list)-1 {
				m.cursor++
			}

		case key.Matches(msg, pickerKeys.Enter):
			list := m.currentList()
			if len(list) == 0 {
				return m, nil
			}
			selected := list[m.cursor]

			switch m.view {
			case newPickWorkspace:
				m.workspace = selected
				m.view = newPickTemplate
				m.filteredTmpl = m.templates
				m.cursor = 0
				m.textInput.Reset()
				return m, nil

			case newPickTemplate:
				m.tmpl = selected
				m.view = newEnterTitle
				m.textInput.Reset()
				m.textInput.Placeholder = "note title..."
				m.textInput.Focus()
				return m, textinput.Blink

			case newEnterTitle:
				// handled by Enter key below
			}
		}

		// title input mode - handle enter for final submission
		if m.view == newEnterTitle && !m.textInput.Focused() && msg.String() == "enter" {
			title := m.textInput.Value()
			if title == "" {
				title = "Untitled"
			}
			tmpl := m.tmpl
			if tmpl == "(none)" {
				tmpl = ""
			}
			return m, func() tea.Msg {
				return newNoteDoneMsg{title: title, workspace: m.workspace, template: tmpl}
			}
		}
	}

	return m, nil
}

func (m *newNoteModel) applyFilter() {
	query := strings.ToLower(m.textInput.Value())

	if m.view == newPickWorkspace {
		if query == "" {
			m.filteredWS = m.workspaces
		} else {
			var matched []string
			for _, ws := range m.workspaces {
				if fuzzyMatch(query, strings.ToLower(ws)) {
					matched = append(matched, ws)
				}
			}
			m.filteredWS = matched
		}
		m.cursor = 0
		return
	}

	if m.view == newPickTemplate {
		if query == "" {
			m.filteredTmpl = m.templates
		} else {
			var matched []string
			for _, t := range m.templates {
				if fuzzyMatch(query, strings.ToLower(t)) {
					matched = append(matched, t)
				}
			}
			m.filteredTmpl = matched
		}
		m.cursor = 0
		return
	}
}

func (m newNoteModel) currentList() []string {
	if m.view == newPickWorkspace {
		return m.filteredWS
	}
	return m.filteredTmpl
}

func (m newNoteModel) View() string {
	if m.quit || m.done {
		return ""
	}

	var b strings.Builder

	switch m.view {
	case newPickWorkspace:
		b.WriteString(pickerActive.Render("  workspace"))
		b.WriteString("\n\n")
		b.WriteString(m.renderList(m.filteredWS))

	case newPickTemplate:
		b.WriteString(pickerActive.Render("  template"))
		b.WriteString("\n\n")
		b.WriteString(m.renderList(m.filteredTmpl))

	case newEnterTitle:
		b.WriteString(pickerActive.Render("  title"))
		b.WriteString("\n\n")
		if m.textInput.Focused() {
			b.WriteString("  " + m.textInput.View())
		} else {
			b.WriteString("  " + m.textInput.Placeholder)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")

	hints := []string{}
	switch m.view {
	case newPickWorkspace:
		hints = []string{"[enter] select", "[/] filter", "[q] quit"}
	case newPickTemplate:
		hints = []string{"[enter] select", "[/] filter", "[esc] back", "[q] quit"}
	case newEnterTitle:
		hints = []string{"[enter] create", "[esc] back", "[q] quit"}
	}

	b.WriteString(pickerDimmed.Render("  " + strings.Join(hints, "  ")))
	b.WriteString("\n")

	return b.String()
}

func (m newNoteModel) renderList(items []string) string {
	var b strings.Builder
	maxShow := 15
	start := 0
	end := len(items)
	if end > maxShow {
		if m.cursor >= maxShow/2 {
			start = m.cursor - maxShow/2
		}
		end = start + maxShow
		if end > len(items) {
			end = len(items)
			start = end - maxShow
		}
	}

	for i := start; i < end; i++ {
		cursor := "  "
		item := items[i]
		if i == m.cursor {
			cursor = pickerActive.Render("▸ ")
			item = pickerActive.Render(item)
		}
		b.WriteString(fmt.Sprintf("%s%s\n", cursor, item))
	}

	if len(items) == 0 {
		b.WriteString(pickerDimmed.Render("  no matches"))
		b.WriteString("\n")
	}

	return b.String()
}

func RunNewNote(store *core.Store) (title, workspace, tmpl string, err error) {
	p := tea.NewProgram(
		NewNoteModel(store),
		tea.WithAltScreen(),
	)
	m, err := p.Run()
	if err != nil {
		return "", "", "", err
	}

	nm := m.(newNoteModel)
	if nm.err != nil {
		return "", "", "", nm.err
	}
	if nm.done {
		return nm.title, nm.workspace, nm.tmpl, nil
	}
	return "", "", "", nil
}
