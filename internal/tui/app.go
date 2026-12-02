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

type Tab int

const (
	OwnReposTab Tab = iota
	StarredReposTab
)

type Model struct {
	width             int
	height            int
	client            *github.Client
	styles            styles
	currentTab        Tab
	ownRepositoryList list.Model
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

	list := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	list.SetShowTitle(false)

	return Model{
		currentTab:        0,
		styles:            defaultStyles(),
		ownRepositoryList: list,
		client:            client,
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		fetchRepos(m.client, OwnReposTab),
		//TODO: fetchRepos(m.client, StarredReposTab),
	)
}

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

	case reposLoadedMsg:
		slog.Debug("Repos Loaded", "tab", msg.tab, "len", len(msg.repos),)
		switch msg.tab {
		case OwnReposTab:
			m.ownRepositoryList.SetItems(github.ReposToItems(msg.repos))
		}

	case errMsg:
		slog.Error("Error while fetching repos", "tab", msg.tab, "error", msg.err,)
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
