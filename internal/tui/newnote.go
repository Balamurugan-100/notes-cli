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
	newEnterTitle
)

type newNoteModel struct {
	store      *core.Store
	textInput  textinput.Model
	view       newNoteView
	workspaces []string
	filteredWS []string
	cursor     int
	title      string
	workspace  string
	done       bool
	quit       bool
	err        error
}

func NewNoteModel(store *core.Store) newNoteModel {
	ti := textinput.New()
	ti.Placeholder = "filter..."
	ti.CharLimit = 100

	return newNoteModel{
		store:     store,
		textInput: ti,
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
		m.done = true
		return m, tea.Quit

	case tea.KeyMsg:
		// handle filter/title mode input
		if m.textInput.Focused() {
			// title mode: Enter submits the note
			if m.view == newEnterTitle && msg.String() == "enter" {
				title := strings.TrimSpace(m.textInput.Value())
				if title == "" {
					return m, nil
				}
				m.textInput.Blur()
				return m, func() tea.Msg {
					return newNoteDoneMsg{title: title, workspace: m.workspace}
				}
			}

			switch msg.Type {
			case tea.KeyEsc:
				m.textInput.Blur()
				m.textInput.Reset()
				if m.view == newEnterTitle {
					m.view = newPickWorkspace
				}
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
			if m.view == newEnterTitle {
				m.view = newPickWorkspace
				m.filteredWS = m.workspaces
				m.cursor = 0
				m.textInput.Reset()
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
			if m.cursor < len(m.filteredWS)-1 {
				m.cursor++
			}

		case key.Matches(msg, pickerKeys.Enter):
			if m.view == newPickWorkspace {
				if len(m.filteredWS) == 0 {
					return m, nil
				}
				m.workspace = m.filteredWS[m.cursor]
				m.view = newEnterTitle
				m.textInput.Reset()
				m.textInput.Placeholder = "note title..."
				m.textInput.Focus()
				return m, textinput.Blink
			}
		}
	}

	return m, nil
}

func (m *newNoteModel) applyFilter() {
	if m.view != newPickWorkspace {
		return
	}
	query := strings.ToLower(m.textInput.Value())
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
		b.WriteString("\n")
		b.WriteString(pickerDimmed.Render("  [enter] select  [/] filter  [q] quit"))

	case newEnterTitle:
		b.WriteString(pickerActive.Render("  title"))
		b.WriteString("\n")
		b.WriteString(pickerDimmed.Render("  workspace: " + m.workspace))
		b.WriteString("\n\n")
		b.WriteString("  " + m.textInput.View())
		b.WriteString("\n\n")
		b.WriteString(pickerDimmed.Render("  [enter] create + edit  [esc] back  [q] quit"))
	}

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
		current := ""
		if m.view == newPickWorkspace && items[i] == m.store.CurrentWorkspace() {
			current = " *"
		}
		if i == m.cursor {
			cursor = pickerActive.Render("▸ ")
			item = pickerActive.Render(item + current)
		} else {
			item = item + current
		}
		b.WriteString(fmt.Sprintf("%s%s\n", cursor, item))
	}

	if len(items) == 0 {
		b.WriteString(pickerDimmed.Render("  no matches"))
		b.WriteString("\n")
	}

	return b.String()
}

func RunNewNote(store *core.Store) (title, workspace string, err error) {
	p := tea.NewProgram(
		NewNoteModel(store),
		tea.WithAltScreen(),
	)
	m, err := p.Run()
	if err != nil {
		return "", "", err
	}

	nm := m.(newNoteModel)
	if nm.err != nil {
		return "", "", nm.err
	}
	if nm.done {
		return nm.title, nm.workspace, nil
	}
	return "", "", nil
}