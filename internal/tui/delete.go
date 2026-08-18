package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/bala/notes/internal/core"
)

type deleteModel struct {
	store     *core.Store
	textInput textinput.Model
	notes     []core.Note
	filtered  []core.Note
	cursor    int
	slug      string
	done      bool
	quit      bool
	err       error
}

func NewDeleteModel(store *core.Store) deleteModel {
	ti := textinput.New()
	ti.Placeholder = "filter..."
	ti.CharLimit = 100

	return deleteModel{
		store:     store,
		textInput: ti,
	}
}

func (m deleteModel) Init() tea.Cmd {
	return m.loadNotes
}

func (m deleteModel) loadNotes() tea.Msg {
	notes, err := m.store.ListNotes("")
	if err != nil {
		return deleteErrMsg{err}
	}
	return deleteNotesMsg{notes}
}

type deleteNotesMsg struct{ notes []core.Note }
type deleteErrMsg struct{ err error }
type deleteSelectedMsg struct{ slug string }

func (m deleteModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case deleteNotesMsg:
		m.notes = msg.notes
		m.filtered = msg.notes
		m.cursor = 0
		return m, nil

	case deleteErrMsg:
		m.err = msg.err
		return m, tea.Quit

	case deleteSelectedMsg:
		m.slug = msg.slug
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
			if len(m.filtered) == 0 {
				return m, nil
			}
			note := m.filtered[m.cursor]
			return m, func() tea.Msg {
				return deleteSelectedMsg{slug: note.Slug}
			}
		}
	}

	return m, nil
}

func (m *deleteModel) applyFilter() {
	query := strings.ToLower(m.textInput.Value())
	if query == "" {
		m.filtered = m.notes
	} else {
		var matched []core.Note
		for _, n := range m.notes {
			if fuzzyMatch(query, strings.ToLower(n.Title)) || fuzzyMatch(query, strings.ToLower(n.Tags)) {
				matched = append(matched, n)
			}
		}
		m.filtered = matched
	}
	m.cursor = 0
}

func (m deleteModel) View() string {
	if m.quit || m.done {
		return ""
	}

	var b strings.Builder

	b.WriteString(pickerActive.Render("  delete note"))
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
		note := m.filtered[i]
		cursor := "  "
		title := note.Title
		if i == m.cursor {
			cursor = pickerActive.Render("▸ ")
			title = pickerActive.Render(note.Title)
		}
		b.WriteString(fmt.Sprintf("%s%s\n", cursor, title))
	}

	if len(m.filtered) == 0 {
		b.WriteString(pickerDimmed.Render("  no matches"))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(pickerDimmed.Render("  [enter] delete  [/] filter  [q] quit"))
	b.WriteString("\n")

	return b.String()
}

func RunDelete(store *core.Store) (string, error) {
	p := tea.NewProgram(
		NewDeleteModel(store),
		tea.WithAltScreen(),
	)
	m, err := p.Run()
	if err != nil {
		return "", err
	}

	dm := m.(deleteModel)
	if dm.err != nil {
		return "", dm.err
	}
	if dm.done {
		return dm.slug, nil
	}
	return "", nil
}
