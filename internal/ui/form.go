package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pr0sp3ro/termood/internal/journal"
	"github.com/pr0sp3ro/termood/internal/settings"
)

const (
	dateSection = iota
	moodSection
	firstActivitySection
)

type activityGroup struct {
	Name    string
	Options []journal.Activity
}

type entryForm struct {
	savedEntry     journal.Entry
	date           string
	mood           int
	productivity   *int
	groups         []activityGroup
	selected       map[string]bool
	optionIndexes  []int
	focusedSection int
	editingNote    bool
	noteEditor     textarea.Model
	noteText       string
}

func newEntryForm(config settings.Config, entry journal.Entry) entryForm {
	var noteEditor textarea.Model = textarea.New()
	noteEditor.Prompt = ""
	noteEditor.ShowLineNumbers = false
	noteEditor.CharLimit = 0
	noteEditor.MaxHeight = 10000
	noteEditor.MaxWidth = 0
	noteEditor.SetHeight(6)
	noteEditor.SetWidth(60)
	noteEditor.SetValue(entry.Note)
	noteEditor.Blur()
	var form = entryForm{
		savedEntry:   entry,
		date:         entry.Date,
		mood:         entry.Mood,
		productivity: entry.Productivity,
		selected:     make(map[string]bool),
		noteEditor:   noteEditor,
		noteText:     entry.Note,
	}
	var configuredActivities = make(map[string]bool)

	for _, category := range config.Categories {
		var group = activityGroup{Name: category.Name}

		for _, item := range category.Items {
			var activity = journal.Activity{
				CategoryID:   category.ID,
				CategoryName: category.Name,
				ID:           item.ID,
				Name:         item.Name,
				Active:       true,
			}
			group.Options = append(group.Options, activity)
			configuredActivities[activity.Key()] = true
		}

		form.groups = append(form.groups, group)
	}

	var archived = activityGroup{Name: "Archived activities (retained from this entry)"}

	for _, activity := range entry.Activities {
		form.selected[activity.Key()] = true

		if !configuredActivities[activity.Key()] {
			activity.Active = false
			archived.Options = append(archived.Options, activity)
		}
	}

	if len(archived.Options) > 0 {
		form.groups = append(form.groups, archived)
	}

	form.optionIndexes = make([]int, form.sectionCount())

	if form.mood > 0 {
		form.optionIndexes[moodSection] = form.mood - 1
	}

	if form.productivity != nil {
		form.optionIndexes[form.productivitySection()] = *form.productivity + 1
	}

	return form
}

func (form entryForm) sectionCount() int {
	return form.noteSection() + 1
}

func (form entryForm) productivitySection() int {
	return firstActivitySection + len(form.groups)
}

func (form entryForm) noteSection() int {
	return form.productivitySection() + 1
}

func (form entryForm) currentEntry() journal.Entry {
	var entry = journal.Entry{
		Date:         form.date,
		Mood:         form.mood,
		Productivity: form.productivity,
		Note:         form.noteText,
	}

	for _, group := range form.groups {
		for _, activity := range group.Options {
			if form.selected[activity.Key()] {
				entry.Activities = append(entry.Activities, activity)
			}
		}
	}

	return entry
}

func (form entryForm) hasUnsavedChanges() bool {
	var entry journal.Entry = form.currentEntry()

	if entry.Date != form.savedEntry.Date || entry.Mood != form.savedEntry.Mood || entry.Note != form.savedEntry.Note {
		return true
	}

	if (entry.Productivity == nil) != (form.savedEntry.Productivity == nil) {
		return true
	}

	if entry.Productivity != nil && *entry.Productivity != *form.savedEntry.Productivity {
		return true
	}

	return !slices.Equal(entry.ActivityKeys(), form.savedEntry.ActivityKeys())
}

func (form entryForm) optionCount() int {
	switch {
	case form.focusedSection == moodSection:
		return 5
	case form.focusedSection == form.productivitySection():
		return 7
	case form.focusedSection >= firstActivitySection && form.focusedSection < form.productivitySection():
		return len(form.groups[form.focusedSection-firstActivitySection].Options)
	}

	return 0
}

func (form *entryForm) move(delta int) {
	var count int = form.optionCount()

	if count > 0 {
		form.optionIndexes[form.focusedSection] = (form.optionIndexes[form.focusedSection] + delta + count) % count
	}
}

func (form *entryForm) choose() {
	var index int = form.optionIndexes[form.focusedSection]

	switch {
	case form.focusedSection == moodSection:
		form.mood = index + 1
	case form.focusedSection == form.productivitySection():
		if index == 0 {
			form.productivity = nil
		} else {
			var value int = index - 1
			form.productivity = &value
		}
	case form.focusedSection >= firstActivitySection && form.focusedSection < form.productivitySection():
		var options []journal.Activity = form.groups[form.focusedSection-firstActivitySection].Options

		if len(options) > 0 {
			var key string = options[index].Key()
			form.selected[key] = !form.selected[key]
		}
	}
}

// formOption keeps a label, selection, and optional mood color together.
type formOption struct {
	label    string
	selected bool
	mood     int
}

// render returns the complete form and the line that must remain visible.
func (form entryForm) render(config settings.Config, width int) (content string, focusedLine int) {
	var lines []string
	var dateLabel string = formatEntryDate(form.date) + "  (Enter to change date)"

	if form.focusedSection == dateSection {
		dateLabel = accentStyle.Render("> " + dateLabel)
	} else {
		dateLabel = "  " + dateLabel
	}

	lines = append(lines, dateLabel, "")

	var options []formOption

	for index, name := range config.Moods {
		options = append(options, formOption{
			label:    fmt.Sprintf("%d %s", index+1, name),
			selected: form.mood == index+1,
			mood:     index + 1,
		})
	}

	var sectionLines []string
	var sectionFocusedLine int
	sectionLines, sectionFocusedLine = form.renderOptions(moodSection, "Mood", options, width)

	if sectionFocusedLine >= 0 {
		focusedLine = len(lines) + sectionFocusedLine
	}

	lines = append(lines, sectionLines...)

	for index, group := range form.groups {
		options = nil

		for _, activity := range group.Options {
			var label string = activity.Name

			if !activity.Active {
				label = activity.CategoryName + ": " + label
			}

			options = append(options, formOption{
				label:    label,
				selected: form.selected[activity.Key()],
			})
		}

		sectionLines, sectionFocusedLine = form.renderOptions(firstActivitySection+index, group.Name, options, width)

		if sectionFocusedLine >= 0 {
			focusedLine = len(lines) + sectionFocusedLine
		}

		lines = append(lines, sectionLines...)
	}

	options = []formOption{
		{label: "Not set", selected: form.productivity == nil},
		{label: "Rest day", selected: form.productivity != nil && *form.productivity == 0},
	}

	for score := 1; score <= 5; score++ {
		options = append(options, formOption{
			label:    strconv.Itoa(score),
			selected: form.productivity != nil && *form.productivity == score,
		})
	}

	sectionLines, sectionFocusedLine = form.renderOptions(form.productivitySection(), "Productivity", options, width)

	if sectionFocusedLine >= 0 {
		focusedLine = len(lines) + sectionFocusedLine
	}

	lines = append(lines, sectionLines...)

	var noteLabel string = "  Note (Enter to type, Ctrl+E for $EDITOR)"

	if form.focusedSection == form.noteSection() {
		focusedLine = len(lines)
		noteLabel = accentStyle.Render("> Note (Enter to type, Ctrl+E for $EDITOR)")
	}

	lines = append(lines, noteLabel)

	if form.editingNote {
		lines = append(lines, strings.Split(form.noteEditor.View(), "\n")...)
		focusedLine = len(lines) - 1
	} else {
		var noteText string = safeText(form.noteText)

		if noteText == "" {
			noteText = "No note"
		}

		var wrappedNote string = lipgloss.NewStyle().Width(max(1, width-2)).Render(noteText)
		var previewLines []string = strings.Split(wrappedNote, "\n")

		if len(previewLines) > 6 {
			previewLines = append(previewLines[:5], "... (Enter to edit the full note)")
		}

		lines = append(lines, previewLines...)
	}

	return strings.Join(lines, "\n"), focusedLine
}

// renderOptions returns section lines and a focused line relative to that section.
// A focusedLine of -1 means this section does not have focus.
func (form entryForm) renderOptions(sectionIndex int, name string, options []formOption, width int) (lines []string, focusedLine int) {
	var prefix string = "  "
	focusedLine = -1

	if form.focusedSection == sectionIndex {
		prefix = "> "
		focusedLine = 0
	}

	lines = append(lines, accentStyle.Render(prefix+name))

	var line string = "  "

	for index, option := range options {
		var mark string = " "

		if option.selected {
			mark = "x"
		}

		var label string = "[" + mark + "] " + option.label
		var style lipgloss.Style = lipgloss.NewStyle()
		var isFocusedOption bool = form.focusedSection == sectionIndex && index == form.optionIndexes[sectionIndex]

		if option.mood > 0 {
			style = moodStyle(option.mood)
		}

		if isFocusedOption {
			style = style.Reverse(true)
		}

		var optionWidth int = lipgloss.Width(label)
		var lineWidth int = lipgloss.Width(line)

		if lineWidth+optionWidth+2 > width && lineWidth > 2 {
			lines = append(lines, line)
			line = "  "
		}

		if isFocusedOption {
			focusedLine = len(lines)
		}

		label = style.MaxWidth(max(1, width-2)).Render(label)
		line += label + "  "
	}

	if len(options) == 0 {
		line += mutedStyle.Render("No activities configured")
	}

	lines = append(lines, line, "")

	return lines, focusedLine
}

func (application *appModel) handleFormKey(key string) tea.Cmd {
	var form *entryForm = &application.form

	switch key {
	case "tab", "shift+tab":
		var delta int = 1

		if key == "shift+tab" {
			delta = form.sectionCount() - 1
		}

		form.focusedSection = (form.focusedSection + delta) % form.sectionCount()
	case "h", "k", "left", "up":
		form.move(-1)
	case "j", "l", "down", "right":
		form.move(1)
	case " ":
		form.choose()
	case "enter":
		switch form.focusedSection {
		case dateSection:
			return application.beginDate()
		case form.noteSection():
			if strings.Count(form.noteText, "\n") >= 10000 {
				application.setStatusMessage("This note exceeds the inline editor's 10,000-line limit. Use Ctrl+E ($EDITOR).", true)
				return nil
			}

			form.editingNote = true
			return form.noteEditor.Focus()
		default:
			form.choose()
		}
	case "ctrl+e":
		if form.focusedSection == form.noteSection() {
			return application.openExternalEditor()
		}
	case "1", "2", "3", "4", "5":
		var value int
		value, _ = strconv.Atoi(key)

		if form.focusedSection == moodSection {
			form.mood = value
			form.optionIndexes[moodSection] = value - 1
		} else if form.focusedSection == form.productivitySection() {
			form.productivity = &value
			form.optionIndexes[form.focusedSection] = value + 1
		}
	case "t":
		return application.requestAction(action{kind: "date", date: todayDate()})
	}

	return nil
}
