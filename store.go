package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	_ "modernc.org/sqlite"
)

type Activity struct {
	CategoryID   string
	CategoryName string
	ID           string
	Name         string
	Active       bool
}

func (activity Activity) key() string {
	return activity.CategoryID + "/" + activity.ID
}

type Entry struct {
	Date         string
	Mood         int
	Productivity *int // nil means unspecified, zero means Rest day.
	Note         string
	Activities   []Activity
}

type Store struct {
	database *sql.DB
}

func openStore(path string) (*Store, error) {
	var err error
	err = os.MkdirAll(filepath.Dir(path), 0700)

	if err != nil {
		return nil, err
	}

	var file *os.File
	file, err = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)

	if err != nil {
		return nil, err
	}

	err = file.Close()

	if err != nil {
		return nil, err
	}

	err = os.Chmod(path, 0600)

	if err != nil {
		return nil, err
	}

	var database *sql.DB
	database, err = sql.Open("sqlite", path)

	if err != nil {
		return nil, err
	}

	database.SetMaxOpenConns(1)
	_, err = database.Exec(`
PRAGMA foreign_keys = ON;
PRAGMA busy_timeout = 3000;
CREATE TABLE IF NOT EXISTS categories (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    position INTEGER NOT NULL,
    active INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS activities (
    category_id TEXT NOT NULL REFERENCES categories(id),
    id TEXT NOT NULL,
    name TEXT NOT NULL,
    position INTEGER NOT NULL,
    active INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (category_id, id)
);
CREATE TABLE IF NOT EXISTS entries (
    date TEXT PRIMARY KEY,
    mood INTEGER NOT NULL CHECK (mood BETWEEN 1 AND 5),
    productivity INTEGER CHECK (productivity BETWEEN 0 AND 5),
    note TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS entry_activities (
    date TEXT NOT NULL REFERENCES entries(date) ON DELETE CASCADE,
    category_id TEXT NOT NULL,
    activity_id TEXT NOT NULL,
    PRIMARY KEY (date, category_id, activity_id),
    FOREIGN KEY (category_id, activity_id) REFERENCES activities(category_id, id)
);`)

	if err != nil {
		database.Close()
		return nil, err
	}

	return &Store{database: database}, nil
}

// syncConfig keeps archived labels so removing configuration never loses history.
func (store *Store) syncConfig(config Config) error {
	var err error
	err = config.validate()

	if err != nil {
		return err
	}

	var transaction *sql.Tx
	transaction, err = store.database.Begin()

	if err != nil {
		return err
	}

	defer transaction.Rollback()
	_, err = transaction.Exec("UPDATE categories SET active = 0")

	if err != nil {
		return err
	}

	_, err = transaction.Exec("UPDATE activities SET active = 0")

	if err != nil {
		return err
	}

	for position, category := range config.Categories {
		_, err = transaction.Exec(`INSERT INTO categories (id, name, position, active) VALUES (?, ?, ?, 1)
ON CONFLICT(id) DO UPDATE SET name = excluded.name, position = excluded.position, active = 1`, category.ID, category.Name, position)

		if err != nil {
			return err
		}

		for itemPosition, item := range category.Items {
			_, err = transaction.Exec(`INSERT INTO activities (category_id, id, name, position, active) VALUES (?, ?, ?, ?, 1)
ON CONFLICT(category_id, id) DO UPDATE SET name = excluded.name, position = excluded.position, active = 1`, category.ID, item.ID, item.Name, itemPosition)

			if err != nil {
				return err
			}
		}
	}

	return transaction.Commit()
}

func validateDate(date string) error {
	var parsed time.Time
	var err error
	parsed, err = time.Parse("2006-01-02", date)

	if err != nil || parsed.Format("2006-01-02") != date {
		return errors.New("enter a valid date in YYYY-MM-DD format")
	}

	return nil
}

func (store *Store) saveEntry(entry Entry) error {
	var err error
	err = validateDate(entry.Date)

	if err != nil {
		return err
	}

	if entry.Mood < 1 || entry.Mood > 5 {
		return errors.New("choose a mood from 1 to 5 before saving")
	}

	if entry.Productivity != nil && (*entry.Productivity < 0 || *entry.Productivity > 5) {
		return errors.New("productivity must be 1-5, Rest day, or unspecified")
	}

	var transaction *sql.Tx
	transaction, err = store.database.Begin()

	if err != nil {
		return err
	}

	defer transaction.Rollback()
	_, err = transaction.Exec(`INSERT INTO entries (date, mood, productivity, note) VALUES (?, ?, ?, ?)
ON CONFLICT(date) DO UPDATE SET mood = excluded.mood, productivity = excluded.productivity, note = excluded.note`,
		entry.Date, entry.Mood, entry.Productivity, entry.Note)

	if err != nil {
		return err
	}

	_, err = transaction.Exec("DELETE FROM entry_activities WHERE date = ?", entry.Date)

	if err != nil {
		return err
	}

	for _, activity := range entry.Activities {
		_, err = transaction.Exec("INSERT INTO entry_activities (date, category_id, activity_id) VALUES (?, ?, ?)", entry.Date, activity.CategoryID, activity.ID)

		if err != nil {
			return err
		}
	}

	return transaction.Commit()
}

func (store *Store) loadEntries() ([]Entry, error) {
	var rows *sql.Rows
	var err error
	rows, err = store.database.Query("SELECT date, mood, productivity, note FROM entries ORDER BY date DESC")

	if err != nil {
		return nil, err
	}

	var entries []Entry
	var indices = make(map[string]int)

	for rows.Next() {
		var entry Entry
		var productivity sql.NullInt64
		err = rows.Scan(&entry.Date, &entry.Mood, &productivity, &entry.Note)

		if err != nil {
			rows.Close()
			return nil, err
		}

		if productivity.Valid {
			var value int = int(productivity.Int64)
			entry.Productivity = &value
		}

		indices[entry.Date] = len(entries)
		entries = append(entries, entry)
	}

	var readErr error = rows.Err()
	var closeErr error = rows.Close()
	err = errors.Join(readErr, closeErr)

	if err != nil {
		return nil, err
	}

	rows, err = store.database.Query(`
SELECT
    entry_activities.date,
    categories.id,
    categories.name,
    activities.id,
    activities.name,
    (categories.active AND activities.active)
FROM entry_activities
JOIN categories ON categories.id = entry_activities.category_id
JOIN activities ON activities.category_id = entry_activities.category_id
    AND activities.id = entry_activities.activity_id
ORDER BY categories.position, categories.id, activities.position, activities.id
`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var date string
		var activity Activity
		err = rows.Scan(&date, &activity.CategoryID, &activity.CategoryName, &activity.ID, &activity.Name, &activity.Active)

		if err != nil {
			return nil, err
		}

		var entryIndex int
		var entryExists bool
		entryIndex, entryExists = indices[date]

		if entryExists {
			entries[entryIndex].Activities = append(entries[entryIndex].Activities, activity)
		}
	}

	return entries, rows.Err()
}

func (entry Entry) activityKeys() []string {
	var keys = make([]string, 0, len(entry.Activities))

	for _, activity := range entry.Activities {
		keys = append(keys, activity.key())
	}

	sort.Strings(keys)
	return keys
}

func productivityLabel(value *int) string {
	if value == nil {
		return "Not set"
	}

	if *value == 0 {
		return "Rest day"
	}

	return fmt.Sprint(*value)
}

func sortEntries(entries []Entry) {
	sort.Slice(entries, func(leftIndex, rightIndex int) bool {
		return entries[leftIndex].Date > entries[rightIndex].Date
	})
}
