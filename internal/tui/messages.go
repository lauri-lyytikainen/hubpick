package tui

import (
	"github.com/lauri-lyytikainen/hubpick/internal/github"
)

type reposLoadedMsg struct {
	tab   Tab
	repos []github.Repository
}

type errMsg struct {
	tab Tab
	err error
}

func (e errMsg) Error() string { return e.err.Error() }
