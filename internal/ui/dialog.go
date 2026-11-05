package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pr0sp3ro/termood/internal/journal"
)

func (application *appModel) beginDate() tea.Cmd {
	var input textinput.Model = textinput.New()
	input.Prompt = "Date: "
	input.Placeholder = "YYYY-MM-DD"
	input.CharLimit = 10
	input.Width = 14
	input.SetValue(application.form.date)
	input.CursorEnd()
	application.dialogInputs = []textinput.Model{input}
	application.focusedInput = 0
	application.dialog = "date"
	application.dialogError = ""
	return application.dialogInputs[0].Focus()
}

func (application *appModel) beginFilters() tea.Cmd {
	var labels = []string{
		"Note contains: ",
		"From (YYYY-MM-DD): ",
		"To (YYYY-MM-DD): ",
		"Mood (1-5, empty for all): ",
		"Activity name or category/id: ",
	}
	var mood string

	if application.filter.Mood != 0 {
		mood = strconv.Itoa(application.filter.Mood)
	}

	var values = []string{
		application.filter.Note,
		application.filter.From,
		application.filter.To,
		mood,
		application.filter.Activity,
	}
	application.dialogInputs = make([]textinput.Model, len(labels))

	for index, label := range labels {
		var input textinput.Model = textinput.New()
		input.Prompt = label
		input.SetValue(values[index])
		input.CharLimit = 0
		input.Width = max(5, application.width-lipgloss.Width(label)-6)
		application.dialogInputs[index] = input
	}

	application.focusedInput = 0
	application.dialog = "filter"
	application.dialogError = ""
	return application.dialogInputs[0].Focus()
}

func (application *appModel) applyFilters() error {
	var err error
	var filter = historyFilter{
		Note: application.dialogInputs[0].Value(), From: strings.TrimSpace(application.dialogInputs[1].Value()),
		To: strings.TrimSpace(application.dialogInputs[2].Value()), Activity: strings.TrimSpace(application.dialogInputs[4].Value()),
	}

	for _, date := range []string{filter.From, filter.To} {
		if date != "" {
			err = journal.ValidateDate(date)

			if err != nil {
				return err
			}
		}
	}

	if filter.From != "" && filter.To != "" && filter.From > filter.To {
		return fmt.Errorf("From must not be later than To")
	}

	var moodInput string = strings.TrimSpace(application.dialogInputs[3].Value())

	if moodInput != "" {
		var mood int
		mood, err = strconv.Atoi(moodInput)

		if err != nil || mood < 1 || mood > 5 {
			return fmt.Errorf("mood must be 1-5 or empty")
		}

		filter.Mood = mood
	}

	application.filter = filter
	application.historyIndex = 0
	application.detailOffset = 0
	return nil
}

func (application *appModel) updateDialog(message tea.Msg) tea.Cmd {
	var err error
	var key tea.KeyMsg
	var isKey bool
	key, isKey = message.(tea.KeyMsg)

	if isKey && key.String() == "esc" {
		application.dialog = ""
		application.dialogError = ""
		return nil
	}

	if application.dialog == "confirm" {
		if !isKey {
			return nil
		}

		switch key.String() {
		case "tab", "l", "right":
			application.confirmIndex = (application.confirmIndex + 1) % confirmOptionCount
		case "shift+tab", "h", "left":
			application.confirmIndex = (application.confirmIndex + confirmOptionCount - 1) % confirmOptionCount
		case "enter":
			if application.confirmIndex == confirmCancel {
				application.dialog = ""
				return nil
			}

			if application.confirmIndex == confirmSave {
				err = application.saveCurrentEntry()

				if err != nil {
					application.dialogError = err.Error()
					application.setStatusMessage(err.Error(), true)
					return nil
				}
			}

			if application.confirmIndex == confirmDiscard {
				application.form = newEntryForm(application.config, application.form.savedEntry)
				application.form.noteEditor.SetWidth(max(1, application.width-6))
				application.form.noteEditor.SetHeight(min(6, max(2, application.height-10)))
				application.setStatusMessage("Changes discarded", false)
			}

			application.dialog = ""
			return application.performAction(application.pendingAction)
		}

		return nil
	}

	if isKey {
		if key.String() != "enter" {
			application.dialogError = ""
		}

		switch key.String() {
		case "tab", "shift+tab":
			application.dialogInputs[application.focusedInput].Blur()
			var delta int = 1

			if key.String() == "shift+tab" {
				delta = len(application.dialogInputs) - 1
			}

			application.focusedInput = (application.focusedInput + delta) % len(application.dialogInputs)
			return application.dialogInputs[application.focusedInput].Focus()
		case "enter":
			if application.dialog == "date" {
				var date string = application.dialogInputs[0].Value()
				err = journal.ValidateDate(date)

				if err != nil {
					application.dialogError = err.Error()
					return nil
				}

				application.dialog = ""
				return application.requestAction(action{kind: "date", date: date})
			}

			err = application.applyFilters()

			if err != nil {
				application.dialogError = err.Error()
				return nil
			}

			application.dialog = ""
			return nil
		}
	}

	var command tea.Cmd
	application.dialogInputs[application.focusedInput], command = application.dialogInputs[application.focusedInput].Update(message)
	return command
}

func (application *appModel) renderDialog() string {
	var output strings.Builder

	switch application.dialog {
	case "confirm":
		output.WriteString(accentStyle.Render("Unsaved changes") + "\n\nSave this entry before leaving?\n\n")

		for index, label := range []string{"Save", "Discard", "Cancel"} {
			var style lipgloss.Style = lipgloss.NewStyle()

			if index == application.confirmIndex {
				style = style.Reverse(true)
			}

			output.WriteString(style.Render(" "+label+" ") + "  ")
		}

		output.WriteString("\n\nTab / h / l choose   Enter confirm   Esc cancel")
	case "date":
		output.WriteString(accentStyle.Render("Open or add a day") + "\n\n")
		output.WriteString(application.dialogInputs[0].View() + "\n\nEnter open   Esc cancel")
	case "filter":
		output.WriteString(accentStyle.Render("History filters") + "\n\n")

		for _, input := range application.dialogInputs {
			output.WriteString(input.View() + "\n\n")
		}

		output.WriteString("Filters are combined. Leave fields empty for any value.\nActivity matches names, categories, or an exact category/id.\n\nTab next field   Enter apply   Esc cancel")
	}

	if application.dialogError != "" {
		output.WriteString("\n\n" + errorStyle.Render(safeText(application.dialogError)))
	}

	return output.String()
}
