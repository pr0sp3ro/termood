// Package ui runs the Bubble Tea interface.
package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pr0sp3ro/termood/internal/journal"
	"github.com/pr0sp3ro/termood/internal/settings"
)

const (
	viewEntry = iota
	viewHistory
	viewCalendar
	viewCount
)

const (
	historyListSection = iota
	historyDetailsSection
)

const (
	confirmSave = iota
	confirmDiscard
	confirmCancel
	confirmOptionCount
)

type action struct {
	kind string
	view int
	date string
}

type appModel struct {
	config         settings.Config
	store          *journal.Store
	entries        []journal.Entry
	form           entryForm
	view           int
	width          int
	height         int
	scroll         int
	month          time.Time
	status         string
	statusIsError  bool
	help           bool
	helpOffset     int
	dialog         string
	dialogError    string
	dialogInputs   []textinput.Model
	focusedInput   int
	confirmIndex   int
	pendingAction  action
	filter         historyFilter
	historyIndex   int
	historySection int
	historyDetail  bool
	detailOffset   int
}

func todayDate() string {
	return time.Now().Format("2006-01-02")
}

func newAppModel(config settings.Config, store *journal.Store) (*appModel, error) {
	var entries []journal.Entry
	var err error
	entries, err = store.LoadEntries()

	if err != nil {
		return nil, fmt.Errorf("load entries: %w", err)
	}

	var application = &appModel{
		config:  config,
		store:   store,
		entries: entries,
		width:   80,
		height:  24,
		month:   startOfMonth(time.Now()),
	}
	application.openEntryForDate(todayDate())
	return application, nil
}

func (application *appModel) Init() tea.Cmd {
	return nil
}

func (application *appModel) openEntryForDate(date string) {
	var entry = journal.Entry{Date: date}

	for _, saved := range application.entries {
		if saved.Date == date {
			entry = saved
			break
		}
	}

	application.form = newEntryForm(application.config, entry)
	application.form.noteEditor.SetWidth(max(1, application.width-6))
	application.form.noteEditor.SetHeight(min(6, max(2, application.height-10)))
	application.view = viewEntry
	application.scroll = 0
}

func (application *appModel) setStatusMessage(text string, isError bool) {
	application.status = text
	application.statusIsError = isError
}

func (application *appModel) saveCurrentEntry() error {
	var entry journal.Entry = application.form.currentEntry()
	var err error = application.store.SaveEntry(entry)

	if err != nil {
		return fmt.Errorf("could not save: %w", err)
	}

	application.form.savedEntry = entry
	// Update the in-memory views only after the transaction has committed.
	var found bool

	for index := range application.entries {
		if application.entries[index].Date == entry.Date {
			application.entries[index] = entry
			found = true
			break
		}
	}

	if !found {
		application.entries = append(application.entries, entry)
	}

	// Dates are ISO formatted, so lexical order is chronological order.
	sortEntries(application.entries)
	application.setStatusMessage("Saved "+entry.Date, false)
	return nil
}

func (application *appModel) performAction(next action) tea.Cmd {
	switch next.kind {
	case "quit":
		return tea.Quit
	case "view":
		application.view = next.view
		application.scroll = 0
		application.form.editingNote = false
		application.form.noteEditor.Blur()
	case "date":
		application.openEntryForDate(next.date)
	}

	return nil
}

func (application *appModel) requestAction(next action) tea.Cmd {
	if application.form.hasUnsavedChanges() {
		application.dialog = "confirm"
		application.dialogError = ""
		application.confirmIndex = confirmSave
		application.pendingAction = next
		return nil
	}

	return application.performAction(next)
}

func (application *appModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		application.width, application.height = message.Width, message.Height
		application.form.noteEditor.SetWidth(max(1, application.width-6))
		application.form.noteEditor.SetHeight(min(6, max(2, application.height-10)))

		for index := range application.dialogInputs {
			application.dialogInputs[index].Width = max(5, application.width-lipgloss.Width(application.dialogInputs[index].Prompt)-6)
		}

		return application, nil
	case editorResult:
		if message.err != nil {
			application.setStatusMessage("Editor failed. Note unchanged: "+message.err.Error(), true)
		} else {
			application.form.noteEditor.SetValue(message.noteText)
			application.form.noteText = message.noteText
			application.setStatusMessage("Note updated in the form. Ctrl+S to save.", false)
		}

		return application, nil
	case tea.KeyMsg:
		if message.String() == "ctrl+c" {
			if application.dialog != "confirm" {
				application.dialog = ""
				return application, application.requestAction(action{kind: "quit"})
			}

			return application, nil
		}
	}

	if application.dialog != "" {
		return application, application.updateDialog(message)
	}

	var key tea.KeyMsg
	var isKey bool
	key, isKey = message.(tea.KeyMsg)

	if application.help {
		if isKey {
			switch key.String() {
			case "?", "esc", "q":
				application.help = false
			case "j", "down":
				var limit int = max(0, len(strings.Split(helpText, "\n"))-max(1, application.height-7))
				application.helpOffset = min(limit, application.helpOffset+1)
			case "k", "up":
				application.helpOffset = max(0, application.helpOffset-1)
			}
		}

		return application, nil
	}

	if isKey && key.String() == "ctrl+s" && application.view == viewEntry {
		var err error = application.saveCurrentEntry()

		if err != nil {
			application.setStatusMessage(err.Error(), true)
		}

		return application, nil
	}

	if application.view == viewEntry && application.form.editingNote {
		if isKey && key.String() == "esc" {
			application.form.editingNote = false
			application.form.noteEditor.Blur()
			return application, nil
		}

		if isKey && (key.String() == "tab" || key.String() == "shift+tab") {
			application.form.editingNote = false
			application.form.noteEditor.Blur()
			return application, application.handleFormKey(key.String())
		}

		if isKey && key.String() == "ctrl+e" {
			return application, application.openExternalEditor()
		}

		var command tea.Cmd
		var previous string = application.form.noteEditor.Value()
		application.form.noteEditor, command = application.form.noteEditor.Update(message)
		var updatedNote string = application.form.noteEditor.Value()

		if updatedNote != previous {
			application.form.noteText = updatedNote
		}

		return application, command
	}

	if !isKey {
		return application, nil
	}

	switch key.String() {
	case "q":
		return application, application.requestAction(action{kind: "quit"})
	case "?":
		application.help = true
		application.helpOffset = 0
		return application, nil
	case "[", "]":
		var delta int = 1

		if key.String() == "[" {
			delta = viewCount - 1
		}

		return application, application.requestAction(action{kind: "view", view: (application.view + delta) % viewCount})
	}

	switch application.view {
	case viewEntry:
		return application, application.handleFormKey(key.String())
	case viewHistory:
		return application, application.handleHistoryKey(key.String())
	case viewCalendar:
		return application, application.handleCalendarKey(key.String())
	}

	return application, nil
}

func sortEntries(entries []journal.Entry) {
	sort.Slice(entries, func(leftIndex, rightIndex int) bool {
		return entries[leftIndex].Date > entries[rightIndex].Date
	})
}
