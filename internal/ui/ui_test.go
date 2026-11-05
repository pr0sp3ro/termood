package ui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pr0sp3ro/termood/internal/journal"
	"github.com/pr0sp3ro/termood/internal/settings"
)

func TestUnsavedEntryGuardAndTextInput(t *testing.T) {
	var store *journal.Store
	var err error
	store, err = journal.OpenStore(filepath.Join(t.TempDir(), "termood.db"))

	if err != nil {
		t.Fatal(err)
	}

	defer store.Database.Close()
	var config = settings.Config{Moods: []string{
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
	var form entryForm = newEntryForm(config, journal.Entry{Date: "2026-10-25", Mood: 3, Note: note})
	form.mood = 4

	if form.currentEntry().Note != note {
		t.Fatal("long notes must survive unrelated edits without truncation")
	}
}

func TestConfigurationChangesPreserveHistory(t *testing.T) {
	var store *journal.Store
	var err error
	store, err = journal.OpenStore(filepath.Join(t.TempDir(), "termood.db"))

	if err != nil {
		t.Fatal(err)
	}

	defer store.Database.Close()
	var config = settings.Config{
		Moods: []string{
			"Awful",
			"Bad",
			"Okay",
			"Good",
			"Great",
		},
		Categories: []settings.Category{{ID: "social", Name: "Social", Items: []settings.Item{
			{ID: "outings", Name: "Going out"},
		}}},
	}
	err = store.SyncConfig(config)

	if err != nil {
		t.Fatal(err)
	}

	err = store.SaveEntry(journal.Entry{Date: "2026-10-25", Mood: 5, Activities: []journal.Activity{{CategoryID: "social", ID: "outings"}}})

	if err != nil {
		t.Fatal(err)
	}

	config.Categories[0].Name = "Connections"
	config.Categories[0].Items[0].Name = "Outings"
	err = store.SyncConfig(config)

	if err != nil {
		t.Fatal(err)
	}

	var entries []journal.Entry
	entries, err = store.LoadEntries()

	if err != nil {
		t.Fatal(err)
	}

	var activity journal.Activity = entries[0].Activities[0]

	if activity.Name != "Outings" || activity.CategoryName != "Connections" || !activity.Active {
		t.Fatalf("renaming lost the activity link: %+v", activity)
	}

	config.Categories = nil
	err = store.SyncConfig(config)

	if err != nil {
		t.Fatal(err)
	}

	entries, err = store.LoadEntries()

	if err != nil {
		t.Fatal(err)
	}

	activity = entries[0].Activities[0]

	if activity.Name != "Outings" || activity.CategoryName != "Connections" || activity.Active {
		t.Fatalf("archiving lost historical labels: %+v", activity)
	}

	var form entryForm = newEntryForm(config, entries[0])

	if form.hasUnsavedChanges() || len(form.currentEntry().Activities) != 1 {
		t.Fatal("opening an archived entry must preserve its selections")
	}

	err = store.SaveEntry(form.currentEntry())

	if err != nil {
		t.Fatal(err)
	}

	if len(newEntryForm(config, journal.Entry{Date: "2026-10-26"}).groups) != 0 {
		t.Fatal("archived activities must not be offered on new days")
	}
}
