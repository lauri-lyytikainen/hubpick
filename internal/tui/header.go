package ui

import lg "charm.land/lipgloss/v2"

func ViewHeader(width int, currentTab int, styles styles) string {
	headerStyle := lg.NewStyle().
		Padding(1).
		PaddingBottom(0).
		Background(lg.Color("#0E1016")).
		BorderBottom(true).
		BorderForeground(lg.White).
		BorderStyle(lg.NormalBorder()).
		Width(width)

	var repoTab string
	var starredTab string
	if currentTab == 0 {
		repoTab = styles.TabActive.Render("1 My repos")
		starredTab = styles.TabInactive.Render("2 Starred")
	} else {
		repoTab = styles.TabInactive.Render("1 My repos")
		starredTab = styles.TabActive.Render("2 Starred")
	}

	return headerStyle.Render(
		lg.JoinVertical(
			lg.Top,
			lg.JoinHorizontal(
				lg.Left,
				styles.Logo.Render("Hubpick"),
				repoTab,
				starredTab,
			),
		),
	)
}
