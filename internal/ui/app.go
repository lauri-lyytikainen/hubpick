package ui

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

type Model struct {
	width          int
	height         int
	keys           keyMap
	repositoryList list.Model
}

func New() Model {
	items := []list.Item{
		Repository{
			name: "test repo 1",
			link: "test link 1",
			desc: "test desc 1",
		},
		Repository{
			name: "test repo 2",
			link: "test link 2",
			desc: "test desc 2",
		},
	}

	return Model{
		keys:           defaultKeyMap(),
		repositoryList: list.New(items, list.NewDefaultDelegate(), 0, 0),
	}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.repositoryList.SetWidth(m.width)
		m.repositoryList.SetHeight(m.height)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.repositoryList, cmd = m.repositoryList.Update(msg)
	return m, cmd
}

func (m Model) View() tea.View {
	v := tea.NewView(m.repositoryList.View())
	v.AltScreen = true
	return v
}
