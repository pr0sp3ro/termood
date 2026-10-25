package main

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	accentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("111")).Bold(true)
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	errorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	moodColors  = []lipgloss.Color{
		"196",
		"208",
		"220",
		"42",
		"39",
	}
)

func moodStyle(mood int) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(moodColors[max(0, min(4, mood-1))])
}

const helpText = `Termood keyboard help

Global
  [ / ]          Previous / next main view
  Tab/Shift+Tab  Next / previous section
  h j k l        Move within the active section (arrows also work)
  q / Ctrl+C     Quit, asking about unsaved changes
  ? / Esc        Close help

Entry
  Space/Enter    Choose mood, activity, or productivity
  1-5            Set mood or productivity in its section
  Ctrl+S         Save the complete entry
  Enter on date Open another date, without moving this entry
  t              Open today's entry
  Enter on note  Type a note (Esc stops typing)
  Ctrl+E         Edit the note in $EDITOR from the note section
  Tab            Leave note editing and focus the next section
  Not set        Leave productivity unspecified
  Rest day       Record intentional rest, separate from a score

History
  j/k, g/G       Next/previous, first/last entry or detail line
  Tab / h / l    Switch between list and details
  Enter          View details (full screen on narrow terminals)
  Esc            Return to the list
  e              Edit selected entry
  n              Open or add an entry by date
  / or f         Search notes and filter dates, mood, activities
  c              Clear all filters

Calendar
  h/l            Previous / next month
  k/j            Previous / next year
  t              Current month
  PgUp/PgDn      Scroll the calendar on short terminals
  day:mood       Day number and mood score, or - for no entry

Text fields accept normal typing instead of navigation shortcuts.
Configuration changes take effect after restarting Termood.
Help: j/k scroll, ? or Esc close.`

func (application *appModel) View() string {
	if (application.width < 40 || application.height < 12) && application.dialog == "" {
		return "Termood needs at least 40 columns and 12 rows.\nResize the terminal. Ctrl+C quits with a save prompt."
	}

	var width int = application.width - 4
	var height int = max(1, application.height-7)
	var tabs = []string{"Today", "History", "Calendar"}

	if application.form.date != todayDate() {
		tabs[0] = "Entry"
	}

	for index := range tabs {
		if index == application.view {
			tabs[index] = accentStyle.Underline(true).Render(tabs[index])
		}
	}

	var header string = accentStyle.Render("termood") + "   " + strings.Join(tabs, "   ")

	if application.form.hasUnsavedChanges() {
		header += "  *"
	}

	var content string

	switch {
	case application.dialog != "":
		content = application.renderDialog()
		// Keep the active field and errors visible even on short terminals.
		var lines []string = strings.Split(content, "\n")
		var offset int

		if application.dialog == "filter" {
			offset = max(0, 2+application.focusedInput*2-height+3)
		}

		if application.dialogError != "" {
			offset = max(offset, len(lines)-height)
		}

		content = clippedLines(content, offset, height)
	case application.help:
		var helpLineCount int = len(strings.Split(helpText, "\n"))
		var lastHelpOffset int = max(0, helpLineCount-height)
		var helpOffset int = min(application.helpOffset, lastHelpOffset)
		content = clippedLines(helpText, helpOffset, height)
	case application.view == viewEntry:
		var focus int
		content, focus = application.form.render(application.config, width)

		if focus < application.scroll {
			application.scroll = focus
		}

		if focus >= application.scroll+height {
			application.scroll = focus - height + 1
		}

		content = clippedLines(content, application.scroll, height)
	case application.view == viewHistory:
		content = application.renderHistory(width, height)
	case application.view == viewCalendar:
		content = renderCalendar(application.month, application.entries, application.config, todayDate(), width)
		content = clippedLines(content, application.scroll, height)
	}

	content = fitBlock(content, width, height)
	var status string = safeText(application.status)

	if application.statusIsError {
		status = errorStyle.Render(status)
	} else {
		status = mutedStyle.Render(status)
	}

	var footer string = "[/] views  Tab sections  ? help  q quit"

	if application.view == viewEntry {
		footer = "[/] views  Tab sections  hjkl move  Space select  Ctrl+S save  ? help"
	} else if application.view == viewHistory {
		footer = "j/k move  Enter details  e edit  n add  / filter  c clear"
	} else if application.view == viewCalendar {
		footer = "h/l month  k/j year  t current  PgUp/PgDn scroll  ? help"
	}

	var statusLine string = truncate(status, width)
	var footerLine string = mutedStyle.Render(truncate(footer, width))
	var screen string = header + "\n\n" + content + "\n" + statusLine + "\n" + footerLine

	return lipgloss.NewStyle().Padding(1, 2).Render(screen)
}

func safeText(text string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}

		if r == '\t' {
			return ' '
		}

		if unicode.IsControl(r) {
			return -1
		}

		return r
	}, text)
}

func truncate(text string, width int) string {
	return ansi.Truncate(text, max(1, width), "…")
}

func clippedLines(text string, offset, height int) string {
	var lines []string = strings.Split(text, "\n")
	offset = max(0, min(offset, max(0, len(lines)-height)))
	return strings.Join(lines[offset:min(len(lines), offset+height)], "\n")
}

func fitBlock(text string, width, height int) string {
	var lines []string = strings.Split(text, "\n")

	if len(lines) > height {
		lines = lines[:height]
	}

	for index := range lines {
		lines[index] = truncate(lines[index], width)
	}

	for len(lines) < height {
		lines = append(lines, "")
	}

	return strings.Join(lines, "\n")
}
