package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var err error
	err = run()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Termood:", err)
		os.Exit(1)
	}
}

func run() error {
	var configPath string
	var databasePath string
	var err error
	configPath, databasePath, err = appPaths()

	if err != nil {
		return err
	}

	var config Config
	config, err = loadConfig(configPath)

	if err != nil {
		return err
	}

	var store *Store
	store, err = openStore(databasePath)

	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	defer store.database.Close()
	err = store.syncConfig(config)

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
