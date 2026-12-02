package tui

import lg "charm.land/lipgloss/v2"

func ViewHeader(width int, currentTab Tab, styles styles) string {

	var repoTab string
	var starredTab string
	if currentTab == OwnReposTab {
		repoTab = styles.TabActive.Render("1 My repos")
		starredTab = styles.TabInactive.Render("2 Starred")
	} else {
		repoTab = styles.TabInactive.Render("1 My repos")
		starredTab = styles.TabActive.Render("2 Starred")
	}

	return lg.JoinVertical(
		lg.Top,
		lg.JoinHorizontal(
			lg.Left,
			styles.Logo.Render("Hubpick"),
			repoTab,
			starredTab,
		),
	)
}
