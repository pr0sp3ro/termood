package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pr0sp3ro/termood/internal/journal"
	"github.com/pr0sp3ro/termood/internal/settings"
)

func Run() error {
	var configPath string
	var databasePath string
	var err error
	configPath, databasePath, err = settings.AppPaths()

	if err != nil {
		return err
	}

	var config settings.Config
	config, err = settings.LoadConfig(configPath)

	if err != nil {
		return err
	}

	var store *journal.Store
	store, err = journal.OpenStore(databasePath)

	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	defer store.Database.Close()
	err = store.SyncConfig(config)

	if err != nil {
		return fmt.Errorf("update activity labels: %w", err)
	}

	var application *appModel
	application, err = newAppModel(config, store)

	if err != nil {
		return err
	}

	var program *tea.Program = tea.NewProgram(application, tea.WithAltScreen())
	_, err = program.Run()

	return err
}
