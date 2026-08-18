package tui

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/bala/notes/internal/core"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	itemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	selectedStyle = lipgloss.NewStyle().
			PaddingLeft(2).
			Foreground(lipgloss.Color("#7D56F4")).
			Bold(true)

	statusBar = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A499D9")).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))
)

type keyMap struct {
	Edit   key.Binding
	Delete key.Binding
	New    key.Binding
	Search key.Binding
	Quit   key.Binding
}

var keys = keyMap{
	Edit:   key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
	Delete: key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
	New:    key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new note")),
	Search: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
	Quit:   key.NewBinding(key.WithKeys("q", "esc", "ctrl+c"), key.WithHelp("q", "quit")),
}

type noteItem struct {
	note core.Note
}

func (i noteItem) Title() string { return i.note.Title }
func (i noteItem) Description() string {
	tags := ""
	if i.note.Tags != "" {
		tags = " [" + i.note.Tags + "]"
	}
	return i.note.Slug + tags
}
func (i noteItem) FilterValue() string { return i.note.Title + " " + i.note.Tags }

type mode int

const (
	modeList mode = iota
	modeSearch
	modeNew
)

type model struct {
	store      *core.Store
	list       list.Model
	textInput  textinput.Model
	notes      []core.Note
	mode       mode
	editor     string
	err        error
	quitting   bool
}

func NewModel(store *core.Store, editor string) model {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = selectedStyle
	delegate.Styles.SelectedDesc = selectedStyle

	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "notes"
	l.SetShowHelp(true)
	l.KeyMap.Quit = keys.Quit

	ti := textinput.New()
	ti.Placeholder = "search notes..."
	ti.Focus()

	return model{
		store:     store,
		list:      l,
		textInput: ti,
		editor:    editor,
	}
}

func (m model) Init() tea.Cmd {
	return m.loadNotes
}

func (m model) loadNotes() tea.Msg {
	notes, err := m.store.ListNotes("")
	if err != nil {
		return errMsg{err}
	}
	return notesMsg{notes}
}

type notesMsg struct {
	notes []core.Note
}

type errMsg struct {
	err error
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(msg.Height - 4)
		return m, nil

	case notesMsg:
		m.notes = msg.notes
		items := make([]list.Item, len(msg.notes))
		for i, n := range msg.notes {
			items[i] = noteItem{note: n}
		}
		m.list.SetItems(items)
		return m, nil

	case errMsg:
		m.err = msg.err
		return m, tea.Quit

	case tea.KeyMsg:
		if m.mode == modeSearch {
			switch msg.Type {
			case tea.KeyEnter:
				query := m.textInput.Value()
				m.mode = modeList
				m.textInput.Blur()
				m.list.Title = "notes"
				if query == "" {
					return m, m.loadNotes
				}
				return m, func() tea.Msg {
					notes, err := m.store.SearchNotes(query)
					if err != nil {
						return errMsg{err}
					}
					return notesMsg{notes: notes}
				}
			case tea.KeyEsc:
				m.mode = modeList
				m.textInput.Blur()
				m.list.Title = "notes"
				return m, m.loadNotes
			}
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd
		}

		if m.mode == modeNew {
			switch msg.Type {
			case tea.KeyEnter:
				title := m.textInput.Value()
				m.mode = modeList
				m.textInput.Blur()
				m.list.Title = "notes"
				if title == "" {
					return m, nil
				}
				return m, func() tea.Msg {
					_, err := m.store.CreateNote(title, "", "")
					if err != nil {
						return errMsg{err}
					}
					notes, _ := m.store.ListNotes("")
					return notesMsg{notes: notes}
				}
			case tea.KeyEsc:
				m.mode = modeList
				m.textInput.Blur()
				m.list.Title = "notes"
				return m, nil
			}
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd
		}

		if msg.String() == "n" {
			m.mode = modeNew
			m.textInput.Reset()
			m.textInput.Placeholder = "note title..."
			m.textInput.Focus()
			m.list.Title = "new note"
			return m, textinput.Blink
		}

		if msg.String() == "/" {
			m.mode = modeSearch
			m.textInput.Reset()
			m.textInput.Placeholder = "search notes..."
			m.textInput.Focus()
			m.list.Title = "search"
			return m, textinput.Blink
		}

		if msg.String() == "e" {
			if i, ok := m.list.SelectedItem().(noteItem); ok {
				filePath := m.store.NoteFilePath(i.note.Slug)
				c := exec.Command(m.editor, filePath)
				return m, tea.ExecProcess(c, func(err error) tea.Msg {
					return editDoneMsg{}
				})
			}
		}

		if msg.String() == "d" {
			if i, ok := m.list.SelectedItem().(noteItem); ok {
				return m, func() tea.Msg {
					m.store.DeleteNote(i.note.Slug)
					notes, _ := m.store.ListNotes("")
					return notesMsg{notes: notes}
				}
			}
		}
	}

	if m.mode == modeList {
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	return m, nil
}

type editDoneMsg struct{}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	ws := m.store.CurrentWorkspace()
	b.WriteString(statusBar.Render(fmt.Sprintf(" workspace: %s", ws)))
	b.WriteString("\n")

	if m.mode == modeSearch || m.mode == modeNew {
		b.WriteString(m.textInput.View())
		b.WriteString("\n")
	} else {
		b.WriteString(m.list.View())
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("[n] new  [/] search  [e] edit  [d] delete  [q] quit"))
	b.WriteString("\n")

	return b.String()
}

func Run(store *core.Store, editor string) error {
	p := tea.NewProgram(
		NewModel(store, editor),
		tea.WithAltScreen(),
	)
	_, err := p.Run()
	return err
}
