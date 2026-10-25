package main

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestUnsavedEntryGuardAndTextInput(t *testing.T) {
	var store *Store
	var err error
	store, err = openStore(filepath.Join(t.TempDir(), "termood.db"))

	if err != nil {
		t.Fatal(err)
	}

	defer store.database.Close()
	var config = Config{Moods: []string{
		"Awful",
		"Bad",
		"Okay",
		"Good",
		"Great",
	}}
	var application *appModel
	application, err = newAppModel(config, store)

	if err != nil {
		t.Fatal(err)
	}

	application.form.focusedSection = application.form.noteSection()
	application.handleFormKey("enter")
	application.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q?[]123hjkl")})

	if application.form.noteText != "q?[]123hjkl" || application.help || application.view != viewEntry {
		t.Fatal("typing must insert text instead of executing global shortcuts")
	}

	application.Update(tea.KeyMsg{Type: tea.KeyEsc})
	application.requestAction(action{kind: "view", view: viewHistory})

	if application.dialog != "confirm" || application.view != viewEntry {
		t.Fatal("leaving a dirty entry must ask for confirmation")
	}

	application.updateDialog(tea.KeyMsg{Type: tea.KeyEnter})

	if application.dialog != "confirm" || !application.form.hasUnsavedChanges() || application.dialogError == "" {
		t.Fatal("failed save must retain the form and pending action")
	}

	application.confirmIndex = confirmCancel
	application.updateDialog(tea.KeyMsg{Type: tea.KeyEnter})

	if application.dialog != "" || !application.form.hasUnsavedChanges() || application.view != viewEntry {
		t.Fatal("Cancel must preserve the draft")
	}

	application.requestAction(action{kind: "view", view: viewHistory})
	application.confirmIndex = confirmDiscard
	application.updateDialog(tea.KeyMsg{Type: tea.KeyEnter})

	if application.dialog != "" || application.form.hasUnsavedChanges() || application.view != viewHistory {
		t.Fatal("Discard must restore the saved form before switching views")
	}

	// Loading a long note must not silently truncate it when changing only mood.
	var note string = strings.Repeat("A line\n", 10001)
	var form entryForm = newEntryForm(config, Entry{Date: "2026-10-25", Mood: 3, Note: note})
	form.mood = 4

	if form.currentEntry().Note != note {
		t.Fatal("long notes must survive unrelated edits without truncation")
	}
}
