package ui

import (
	"log/slog"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Model struct {
	width             int
	height            int
	styles            styles
	currentTab        int
	ownRepositoryList list.Model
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

	list := list.New(items, list.NewDefaultDelegate(), 0, 0)
	list.SetShowTitle(false)

	return Model{
		currentTab:        0,
		styles:            defaultStyles(),
		ownRepositoryList: list,
	}
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ownRepositoryList.SetWidth(m.width)
		m.ownRepositoryList.SetHeight(m.height - 4)
	case tea.KeyPressMsg:
		slog.Debug("Keypress", "key", msg.String())
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.currentTab = (m.currentTab + 1) % 2
		}
	}

	var cmd tea.Cmd
	if m.currentTab == 0 {
		m.ownRepositoryList, cmd = m.ownRepositoryList.Update(msg)
	}
	return m, cmd
}

func (m *Model) View() tea.View {
	var tabContent string
	if m.currentTab == 0 {
		tabContent = m.ownRepositoryList.View()
	} else {
		tabContent = "Starred page"
	}
	v := tea.NewView(
		lipgloss.JoinVertical(lipgloss.Top,
			ViewHeader(m.width, m.currentTab, m.styles),
			tabContent,
		),
	)
	v.AltScreen = true
	return v
}
