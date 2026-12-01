package ui

type Repository struct {
	name string
	link string
	desc string
}

func (r Repository) Title() string       { return r.name }
func (r Repository) Description() string { return r.desc }
func (r Repository) FilterValue() string { return r.name }

func renderList(width int) {

}
