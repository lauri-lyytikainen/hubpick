package tui

import (
	"context"
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/lauri-lyytikainen/hubpick/internal/github"
)

type Model struct {
	width  int
	height int
	client *github.Client
	styles styles
	tabs   *Tabs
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
	styles := defaultStyles()

	return Model{
		tabs:   DefaultTabs(styles),
		styles: styles,
		client: client,
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		fetchRepos(m.client, OwnReposTab),
		fetchRepos(m.client, StarredReposTab),
		m.tabs.Init(),
	)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	// Message Handling ---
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
			cmds = append(cmds, tea.Quit)
		case "tab":
			m.tabs.CurrentTab = (m.tabs.CurrentTab + 1) % 2
		}

	case reposLoadedMsg:
		slog.Debug("Repos Loaded", "tab", msg.tab, "len", len(msg.repos))
		switch msg.tab {
		case OwnReposTab:
			m.tabs.OwnList.SetItems(github.ReposToItems(msg.repos))
			m.tabs.OwnListLoading = false
		}

	case errMsg:
		slog.Error("Error while fetching repos", "tab", msg.tab, "error", msg.err)
	}

	// Update ---
	m.tabs, cmd = m.tabs.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *Model) View() tea.View {
	v := tea.NewView(
		lipgloss.JoinVertical(lipgloss.Top,
			ViewHeader(m.width, m.tabs.CurrentTab, m.styles),
			m.tabs.View(),
		),
	)
	v.AltScreen = true
	return v
}
