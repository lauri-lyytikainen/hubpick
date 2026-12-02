package github

import (
	"charm.land/bubbles/v2/list"
)

type Repository struct {
	Name string `json:"name"`
	Url  string `json:"html_url"`
	Desc string `json:"description"`
}

func (r Repository) Title() string       { return r.Name }
func (r Repository) Description() string { return r.Desc }
func (r Repository) FilterValue() string { return r.Name }

func ReposToItems(repos []Repository) []list.Item {
	items := make([]list.Item, len(repos))
	for i, r := range repos {
		items[i] = r
	}
	return items
}
