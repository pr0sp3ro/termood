package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pr0sp3ro/termood/internal/journal"
	"github.com/pr0sp3ro/termood/internal/settings"
)

type historyFilter struct {
	Note     string
	From     string
	To       string
	Mood     int
	Activity string
}

func (filter historyFilter) matches(entry journal.Entry) bool {
	if filter.From != "" && entry.Date < filter.From {
		return false
	}

	if filter.To != "" && entry.Date > filter.To {
		return false
	}

	if filter.Mood != 0 && entry.Mood != filter.Mood {
		return false
	}

	if !strings.Contains(strings.ToLower(entry.Note), strings.ToLower(filter.Note)) {
		return false
	}

	if filter.Activity == "" {
		return true
	}

	var activityQuery string = strings.ToLower(filter.Activity)

	for _, activity := range entry.Activities {
		var activityLabel string = strings.ToLower(activity.CategoryName + ": " + activity.Name)

		if strings.Contains(activityLabel, activityQuery) {
			return true
		}

		if strings.EqualFold(activity.Key(), filter.Activity) {
			return true
		}
	}

	return false
}

func (filter historyFilter) summary() string {
	var parts []string

	if filter.Note != "" {
		parts = append(parts, "note="+filter.Note)
	}

	if filter.From != "" {
		parts = append(parts, "from="+filter.From)
	}

	if filter.To != "" {
		parts = append(parts, "to="+filter.To)
	}

	if filter.Mood != 0 {
		parts = append(parts, "mood="+strconv.Itoa(filter.Mood))
	}

	if filter.Activity != "" {
		parts = append(parts, "activity="+filter.Activity)
	}

	if len(parts) == 0 {
		return "All entries"
	}

	return strings.Join(parts, "  ")
}

func (application *appModel) filteredEntries() []journal.Entry {
	var entries []journal.Entry

	for _, entry := range application.entries {
		if application.filter.matches(entry) {
			entries = append(entries, entry)
		}
	}

	return entries
}

func activitySummary(entry journal.Entry) string {
	var names []string

	for _, activity := range entry.Activities {
		var name string = activity.Name

		if !activity.Active {
			name += " (archived)"
		}

		names = append(names, name)
	}

	if len(names) == 0 {
		return "No activities"
	}

	return strings.Join(names, " · ")
}

func renderEntryDetails(entry journal.Entry, config settings.Config, width int) string {
	var lines []string
	lines = append(lines, accentStyle.Render(formatEntryDate(entry.Date)),
		moodStyle(entry.Mood).Render(fmt.Sprintf("%d %s", entry.Mood, config.Moods[entry.Mood-1])),
		"Productivity: "+productivityLabel(entry.Productivity), "")
	var lastCategory string

	for _, activity := range entry.Activities {
		if activity.CategoryID != lastCategory {
			lines = append(lines, accentStyle.Render(activity.CategoryName))
			lastCategory = activity.CategoryID
		}

		var name string = "  " + activity.Name

		if !activity.Active {
			name += " (archived)"
		}

		lines = append(lines, name)
	}

	lines = append(lines, "", accentStyle.Render("Note"))
	var note string = safeText(entry.Note)

	if note == "" {
		note = "No note"
	}

	lines = append(lines, note)
	return lipgloss.NewStyle().Width(max(1, width)).Render(strings.Join(lines, "\n"))
}

func (application *appModel) renderHistory(width, height int) string {
	var entries []journal.Entry = application.filteredEntries()
	var heading string = mutedStyle.Render(application.filter.summary()) + "\n\n"

	if len(entries) == 0 {
		return heading + "No matching entries. Press n to add a day, or f to change filters."
	}

	var index int = min(application.historyIndex, len(entries)-1)
	var wide bool = width >= 100

	if !wide && application.historyDetail {
		var content string = renderEntryDetails(entries[index], application.config, width)
		return heading + clippedLines(content, application.detailOffset, max(1, height-3))
	}

	var listWidth int = width

	if wide {
		listWidth = width*45/100 - 2
	}

	var capacity int = max(1, (height-3)/5)
	var start int = max(0, index-capacity+1)
	var end int = min(len(entries), start+capacity)
	var rows []string

	for entryIndex := start; entryIndex < end; entryIndex++ {
		var entry journal.Entry = entries[entryIndex]
		var prefix string = "  "

		if entryIndex == index {
			prefix = "> "
		}

		var date string = prefix + entry.Date + "  " + fmt.Sprintf("%d %s", entry.Mood, application.config.Moods[entry.Mood-1])
		var style lipgloss.Style = moodStyle(entry.Mood)

		if entryIndex == index && application.historySection == historyListSection {
			style = style.Reverse(true)
		}

		var notePreview string = strings.Join(strings.Fields(safeText(entry.Note)), " ")
		var productivityText string = "  Productivity: " + productivityLabel(entry.Productivity)
		var activityText string = "  " + activitySummary(entry)
		var noteText string = mutedStyle.Render(truncate("  "+notePreview, listWidth))

		rows = append(rows,
			style.MaxWidth(listWidth).Render(date),
			truncate(productivityText, listWidth),
			truncate(activityText, listWidth),
			noteText,
			"",
		)
	}

	var list string = strings.Join(rows, "\n")

	if wide {
		var detailWidth int = width - listWidth - 3
		var detail string = renderEntryDetails(entries[index], application.config, detailWidth)
		var label string = "  Details"

		if application.historySection == historyDetailsSection {
			label = "> Details"
		}

		detail = accentStyle.Render(label) + "\n" + clippedLines(detail, application.detailOffset, max(1, height-4))
		list = lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().Width(listWidth).Render(list), " │ ",
			lipgloss.NewStyle().Width(detailWidth).Render(detail))
	}

	return heading + list
}

func (application *appModel) handleHistoryKey(key string) tea.Cmd {
	var entries []journal.Entry = application.filteredEntries()

	switch key {
	case "/", "f":
		return application.beginFilters()
	case "c":
		application.filter = historyFilter{}
		application.historyIndex, application.detailOffset = 0, 0
	case "n":
		return application.beginDate()
	case "e":
		if len(entries) > 0 {
			return application.requestAction(action{kind: "date", date: entries[min(application.historyIndex, len(entries)-1)].Date})
		}
	case "enter":
		if len(entries) > 0 {
			application.historyDetail = true
			application.historySection = historyDetailsSection
		}
	case "esc", "h", "left":
		application.historyDetail = false
		application.historySection = historyListSection
	case "tab", "shift+tab", "l", "right":
		application.historySection = (application.historySection + 1) % 2
		application.historyDetail = application.historySection == historyDetailsSection
	case "j", "down", "k", "up", "g", "G":
		var delta int = 1

		if key == "k" || key == "up" {
			delta = -1
		}

		if application.historySection == historyDetailsSection && len(entries) > 0 {
			var entry journal.Entry = entries[min(application.historyIndex, len(entries)-1)]
			var width int = application.width - 4
			var visibleLines int = max(1, application.height-10)

			if width >= 100 {
				width -= width*45/100 + 1
				visibleLines = max(1, application.height-11)
			}

			var lineCount int = len(strings.Split(renderEntryDetails(entry, application.config, width), "\n"))
			var limit int = max(0, lineCount-visibleLines)
			application.detailOffset = max(0, min(limit, application.detailOffset+delta))

			if key == "g" {
				application.detailOffset = 0
			} else if key == "G" {
				application.detailOffset = limit
			}
		} else {
			application.historyIndex = max(0, min(len(entries)-1, application.historyIndex+delta))

			if key == "g" {
				application.historyIndex = 0
			} else if key == "G" {
				application.historyIndex = max(0, len(entries)-1)
			}

			application.detailOffset = 0
		}
	}

	return nil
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
