package main

import (
	"path/filepath"
	"testing"
)

func TestEntrySaveAndUpdate(t *testing.T) {
	var store *Store
	var err error
	store, err = openStore(filepath.Join(t.TempDir(), "termood.db"))

	if err != nil {
		t.Fatal(err)
	}

	defer store.database.Close()
	var config Config
	config, err = loadConfig(filepath.Join(t.TempDir(), "config.toml"))

	if err != nil {
		t.Fatal(err)
	}

	err = store.syncConfig(config)

	if err != nil {
		t.Fatal(err)
	}

	var activity = Activity{CategoryID: "health", ID: "walk"}
	var entry = Entry{
		Date:       "2026-10-25",
		Mood:       4,
		Note:       "A good day",
		Activities: []Activity{activity},
	}

	for _, productivity := range []*int{nil, intPointer(0), intPointer(5)} {
		entry.Productivity = productivity
		err = store.saveEntry(entry)

		if err != nil {
			t.Fatal(err)
		}

		var entries []Entry
		var err error
		entries, err = store.loadEntries()

		if err != nil {
			t.Fatal(err)
		}

		if len(entries) != 1 || entries[0].Note != entry.Note || entries[0].Mood != 4 || len(entries[0].Activities) != 1 {
			t.Fatalf("expected a single complete updated entry, actualProductivity %+v", entries)
		}

		var actualProductivity *int = entries[0].Productivity

		if (actualProductivity == nil) != (productivity == nil) || actualProductivity != nil && *actualProductivity != *productivity {
			t.Fatalf("productivity changed: actualProductivity %v, want %v", actualProductivity, productivity)
		}
	}

	// A failure after updating the day must roll back the entire transaction.
	entry.Note = "This must not be saved"
	entry.Activities = []Activity{{CategoryID: "missing", ID: "missing"}}
	err = store.saveEntry(entry)

	if err == nil {
		t.Fatal("expected the invalid activity to fail")
	}

	var entries []Entry
	entries, err = store.loadEntries()

	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Note != "A good day" || len(entries[0].Activities) != 1 {
		t.Fatalf("failed save changed the original entry: %+v", entries)
	}

	entry.Activities = nil
	entry.Note = "Updated note"
	err = store.saveEntry(entry)

	if err != nil {
		t.Fatal(err)
	}

	entries, err = store.loadEntries()

	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Note != entry.Note || len(entries[0].Activities) != 0 {
		t.Fatalf("deselected activities were retained: %+v", entries)
	}
}

func TestConfigurationChangesPreserveHistory(t *testing.T) {
	var store *Store
	var err error
	store, err = openStore(filepath.Join(t.TempDir(), "termood.db"))

	if err != nil {
		t.Fatal(err)
	}

	defer store.database.Close()
	var config = Config{
		Moods: []string{
			"Awful",
			"Bad",
			"Okay",
			"Good",
			"Great",
		},
		Categories: []Category{{ID: "social", Name: "Social", Items: []Item{
			{ID: "outings", Name: "Going out"},
		}}},
	}
	err = store.syncConfig(config)

	if err != nil {
		t.Fatal(err)
	}

	err = store.saveEntry(Entry{Date: "2026-10-25", Mood: 5, Activities: []Activity{{CategoryID: "social", ID: "outings"}}})

	if err != nil {
		t.Fatal(err)
	}

	config.Categories[0].Name = "Connections"
	config.Categories[0].Items[0].Name = "Outings"
	err = store.syncConfig(config)

	if err != nil {
		t.Fatal(err)
	}

	var entries []Entry
	entries, err = store.loadEntries()

	if err != nil {
		t.Fatal(err)
	}

	var activity Activity = entries[0].Activities[0]

	if activity.Name != "Outings" || activity.CategoryName != "Connections" || !activity.Active {
		t.Fatalf("renaming lost the activity link: %+v", activity)
	}

	config.Categories = nil
	err = store.syncConfig(config)

	if err != nil {
		t.Fatal(err)
	}

	entries, err = store.loadEntries()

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

	err = store.saveEntry(form.currentEntry())

	if err != nil {
		t.Fatal(err)
	}

	if len(newEntryForm(config, Entry{Date: "2026-10-26"}).groups) != 0 {
		t.Fatal("archived activities must not be offered on new days")
	}
}

func intPointer(value int) *int {
	return &value
}
