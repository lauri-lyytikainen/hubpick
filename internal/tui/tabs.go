package tui

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Tab int

const (
	OwnReposTab Tab = iota
	StarredReposTab
)

type Tabs struct {
	width              int
	height             int
	CurrentTab         Tab
	OwnList            list.Model
	StarredList        list.Model
	OwnListLoading     bool
	StarredListLoading bool
	spinner            spinner.Model
}

func (t *Tabs) SetWidth(w int) {
	t.width = w
	t.OwnList.SetWidth(w)
	t.StarredList.SetWidth(w)
}

func (t *Tabs) SetHeight(h int) {
	t.height = h
	t.OwnList.SetHeight(h)
	t.StarredList.SetHeight(h)
}

func DefaultTabs(styles styles) *Tabs {

	ownList := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	ownList.SetShowTitle(false)

	starredList := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	starredList.SetShowTitle(false)
	return &Tabs{
		CurrentTab:         OwnReposTab,
		OwnList:            ownList,
		StarredList:        starredList,
		OwnListLoading:     true,
		StarredListLoading: true,
		spinner: spinner.New(
			spinner.WithSpinner(spinner.Dot),
			spinner.WithStyle(styles.Spinner),
		),
	}
}

func (t *Tabs) Init() tea.Cmd {
	return t.spinner.Tick
}

func (t *Tabs) View() string {

	if t.CurrentTab == OwnReposTab {
		if t.OwnListLoading {
			return lipgloss.Place(t.width,
				t.height,
				lipgloss.Center,
				lipgloss.Center,
				t.spinner.View()+" Loading repos...",
			)
		}
		return t.OwnList.View()
	} else {
		if t.StarredListLoading {
			return lipgloss.Place(t.width,
				t.height,
				lipgloss.Center,
				lipgloss.Center,
				t.spinner.View()+" Loading repos...",
			)
		}
		return t.StarredList.View()
	}
}

func (t *Tabs) Update(msg tea.Msg) (*Tabs, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch t.CurrentTab {
	case OwnReposTab:
		t.OwnList, cmd = t.OwnList.Update(msg)
		cmds = append(cmds, cmd)
	case StarredReposTab:
		t.StarredList, cmd = t.StarredList.Update(msg)
		cmds = append(cmds, cmd)
	}
	t.spinner, cmd = t.spinner.Update(msg)
	cmds = append(cmds, cmd)
	return t, tea.Batch(cmds...)
}
