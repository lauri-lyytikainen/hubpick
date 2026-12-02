package main

import (
	"log/slog"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/lauri-lyytikainen/hubpick/internal/config"
	"github.com/lauri-lyytikainen/hubpick/internal/github"
	"github.com/lauri-lyytikainen/hubpick/internal/logging"
	"github.com/lauri-lyytikainen/hubpick/internal/tui"
)

func main() {

	logging.SetupLogger()

	slog.Info("Start hubpick")

	var client *github.Client
	token, source, err := config.Token()
	if err != nil {
		slog.Warn("Failed to load GitHub token", "error", err)
	} else {
		slog.Info("Loaded GitHub token and created a client", "source", source)
		client = github.New(token)
	}

	if client == nil {
		slog.Warn("Client is nil")
	}


	model := tui.New(client)
	slog.Info("Created new model")

	p := tea.NewProgram(&model)
	slog.Info("Created new tea program")

	if _, err := p.Run(); err != nil {
		slog.Error("Failed to start hubpick", "error", err)
		os.Exit(1)
	}
}
