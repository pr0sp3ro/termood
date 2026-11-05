package journal

import (
	"path/filepath"
	"testing"

	"github.com/pr0sp3ro/termood/internal/settings"
)

func TestEntrySaveAndUpdate(t *testing.T) {
	var store *Store
	var err error
	store, err = OpenStore(filepath.Join(t.TempDir(), "termood.db"))

	if err != nil {
		t.Fatal(err)
	}

	defer store.Database.Close()
	var config settings.Config
	config, err = settings.LoadConfig(filepath.Join(t.TempDir(), "config.toml"))

	if err != nil {
		t.Fatal(err)
	}

	err = store.SyncConfig(config)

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
		err = store.SaveEntry(entry)

		if err != nil {
			t.Fatal(err)
		}

		var entries []Entry
		var err error
		entries, err = store.LoadEntries()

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
	err = store.SaveEntry(entry)

	if err == nil {
		t.Fatal("expected the invalid activity to fail")
	}

	var entries []Entry
	entries, err = store.LoadEntries()

	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Note != "A good day" || len(entries[0].Activities) != 1 {
		t.Fatalf("failed save changed the original entry: %+v", entries)
	}

	entry.Activities = nil
	entry.Note = "Updated note"
	err = store.SaveEntry(entry)

	if err != nil {
		t.Fatal(err)
	}

	entries, err = store.LoadEntries()

	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Note != entry.Note || len(entries[0].Activities) != 0 {
		t.Fatalf("deselected activities were retained: %+v", entries)
	}
}

func intPointer(value int) *int {
	return &value
}
