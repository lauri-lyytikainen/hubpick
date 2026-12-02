package github

import (
	"time"

	"charm.land/bubbles/v2/list"
)

type Repository struct {
	FullName string    `json:"full_name"` // <user>/<repo>
	Name     string    `json:"name"`      // <repo>
	Desc     string    `json:"description"`
	Language string    `json:"language"`
	Stars    int       `json:"stargazers_count"`
	Private  bool      `json:"private"`
	Fork     bool      `json:"fork"`
	PushedAt time.Time `json:"pushed_at"`
	SSHURL   string    `json:"ssh_url"`
	CloneURL string    `json:"clone_url"`
	HTMLURL  string    `json:"html_url"`
	Owner    Owner     `json:"owner"`
}

type Owner struct {
	Login string `json:"login"`
}

func (r Repository) Title() string       { return r.FullName }
func (r Repository) Description() string { return r.Desc }
func (r Repository) FilterValue() string { return r.Name }

func ReposToItems(repos []Repository) []list.Item {
	items := make([]list.Item, len(repos))
	for i, r := range repos {
		items[i] = r
	}
	return items
}
