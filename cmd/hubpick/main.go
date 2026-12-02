package main

import (
	"log/slog"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/lauri-lyytikainen/hubpick/internal/logging"
	"github.com/lauri-lyytikainen/hubpick/internal/tui"
)

func main() {

	logging.SetupLogger()

	slog.Info("Start hubpick")

	slog.Info("Create new model")
	model := ui.New()

	slog.Info("Create new tea program")
	p := tea.NewProgram(&model)
	if _, err := p.Run(); err != nil {
		slog.Error("Failed to start hubpick", "error", err)
		os.Exit(1)
	}
}
