package ui

import lg "charm.land/lipgloss/v2"

func ViewHeader(width int, currentTab int) string {
	headerStyle := lg.NewStyle().
		Padding(1).
		Background(lg.Color("#0E1016")).
		BorderBottom(true).
		BorderForeground(lg.White).
		BorderStyle(lg.NormalBorder()).
		Width(width)
	nameStyle := lg.NewStyle().
		Background(lg.Color("#7AA2F7")).
		Foreground(lg.Color("#0E1016")).
		Padding(0, 1)
	tabStyle := lg.NewStyle().Padding(0, 1).Foreground(lg.Color("#8A92A6"))
	selectedTabStyle := lg.NewStyle().Padding(0, 1).Underline(true)

	var repoTab string
	var starredTab string
	if currentTab == 0 {
		repoTab = selectedTabStyle.Render("1 My repos")
		starredTab = tabStyle.Render("2 Starred")
	} else {
		repoTab = tabStyle.Render("1 My repos")
		starredTab = selectedTabStyle.Render("2 Starred")
	}

	return headerStyle.Render(
		lg.JoinVertical(
			lg.Top,
			lg.JoinHorizontal(
				lg.Left,
				nameStyle.Render("Hubpick"),
				repoTab,
				starredTab,
			),
		),
	)
}
