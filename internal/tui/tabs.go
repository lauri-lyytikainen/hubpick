package tui

import "charm.land/bubbles/v2/list"

type Tab int

const (
	OwnReposTab Tab = iota
	StarredReposTab
)

type Tabs struct {
	CurrentTab  Tab
	OwnList     list.Model
	StarredList list.Model
}

func (t *Tabs) SetWidth(w int) {
	t.OwnList.SetWidth(w)
	t.StarredList.SetWidth(w)
}

func (t *Tabs) SetHeight(w int) {
	t.OwnList.SetHeight(w)
	t.StarredList.SetHeight(w)
}
