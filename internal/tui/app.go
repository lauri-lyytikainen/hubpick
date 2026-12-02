package tui

import (
	"context"
	"log/slog"
	"time"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/lauri-lyytikainen/hubpick/internal/github"
)

type Model struct {
	width  int
	height int
	client *github.Client
	styles styles
	tabs   Tabs
}

func fetchRepos(c *github.Client, t Tab) tea.Cmd {
	return func() tea.Msg {
		slog.Info("Fetching repos", "tab", t)

		ctx, cancel := context.WithTimeout(
			context.Background(),
			15*time.Second,
		)
		defer cancel()

		var repos []github.Repository
		var err error
		switch t {
		case OwnReposTab:
			repos, err = c.ListOwnRepos(ctx)
		case StarredReposTab:
			// TODO add the starred repos here
		}
		if err != nil {
			return errMsg{tab: t, err: err}
		}
		return reposLoadedMsg{tab: t, repos: repos}
	}
}

func New(client *github.Client) Model {

	ownList := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	ownList.SetShowTitle(false)

	starredList := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	starredList.SetShowTitle(false)

	return Model{
		tabs: Tabs{
			CurrentTab:  OwnReposTab,
			OwnList:     ownList,
			StarredList: starredList,
		},
		styles: defaultStyles(),
		client: client,
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		fetchRepos(m.client, OwnReposTab),
		fetchRepos(m.client, StarredReposTab),
	)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.tabs.SetWidth(m.width)
		m.tabs.SetHeight(m.height - 4)
	case tea.KeyPressMsg:
		slog.Debug("Keypress", "key", msg.String())
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.tabs.CurrentTab = (m.tabs.CurrentTab + 1) % 2
		}

	case reposLoadedMsg:
		slog.Debug("Repos Loaded", "tab", msg.tab, "len", len(msg.repos))
		switch msg.tab {
		case OwnReposTab:
			m.tabs.OwnList.SetItems(github.ReposToItems(msg.repos))
		}

	case errMsg:
		slog.Error("Error while fetching repos", "tab", msg.tab, "error", msg.err)
	}

	var cmd tea.Cmd
	if m.tabs.CurrentTab == OwnReposTab {
		m.tabs.OwnList, cmd = m.tabs.OwnList.Update(msg)
	}
	return m, cmd
}

func (m *Model) View() tea.View {
	var tabContent string
	if m.tabs.CurrentTab == OwnReposTab {
		tabContent = m.tabs.OwnList.View()
	} else {
		tabContent = m.tabs.StarredList.View()
	}
	v := tea.NewView(
		lipgloss.JoinVertical(lipgloss.Top,
			ViewHeader(m.width, m.tabs.CurrentTab, m.styles),
			tabContent,
		),
	)
	v.AltScreen = true
	return v
}
