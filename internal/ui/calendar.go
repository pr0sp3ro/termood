package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pr0sp3ro/termood/internal/journal"
	"github.com/pr0sp3ro/termood/internal/settings"
)

func parseLocalDate(date string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", date, time.Local)
}

func startOfMonth(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
}

func calendarWeeks(month time.Time) [][7]int {
	var firstDay time.Time = startOfMonth(month)
	var daysInMonth int = firstDay.AddDate(0, 1, -1).Day()
	var firstWeekdayOffset int = (int(firstDay.Weekday()) + 6) % 7
	var weeks = make([][7]int, (firstWeekdayOffset+daysInMonth+6)/7)

	for day := 1; day <= daysInMonth; day++ {
		var cellIndex int = firstWeekdayOffset + day - 1
		weeks[cellIndex/7][cellIndex%7] = day
	}

	return weeks
}

func renderCalendar(month time.Time, entries []journal.Entry, config settings.Config, today string, width int) string {
	var moods = make(map[string]int)

	for _, entry := range entries {
		moods[entry.Date] = entry.Mood
	}

	var output strings.Builder
	output.WriteString(accentStyle.Render(month.Format("January 2006")) + "\n\n")
	var cellWidth int = max(5, min(9, width/7))

	for _, day := range []string{
		"Mon",
		"Tue",
		"Wed",
		"Thu",
		"Fri",
		"Sat",
		"Sun",
	} {
		output.WriteString(lipgloss.NewStyle().Width(cellWidth).Render(day))
	}

	output.WriteString("\n")

	for _, week := range calendarWeeks(month) {
		for _, day := range week {
			var style lipgloss.Style = lipgloss.NewStyle().Width(cellWidth)
			var label string

			if day > 0 {
				var date string = fmt.Sprintf("%04d-%02d-%02d", month.Year(), month.Month(), day)
				var mood int = moods[date]

				if mood > 0 {
					label = fmt.Sprintf("%2d:%d", day, mood)
					style = style.Foreground(moodColors[mood-1])
				} else {
					label = fmt.Sprintf("%2d:-", day)
					style = style.Foreground(lipgloss.Color("245"))
				}

				if date == today {
					style = style.Bold(true).Reverse(true)
				}
			}

			output.WriteString(style.Render(label))
		}

		output.WriteString("\n")
	}

	output.WriteString("\nDay:mood   - No entry   Highlight: today\n\n")

	for index, name := range config.Moods {
		output.WriteString(moodStyle(index+1).Render(fmt.Sprintf("%d %s", index+1, name)) + "  ")
	}

	output.WriteString("\n\nh/l previous/next month   j/k next/previous year   t current month")
	return lipgloss.NewStyle().Width(max(1, width)).Render(output.String())
}

func (application *appModel) handleCalendarKey(key string) tea.Cmd {
	switch key {
	case "pgup", "pgdown":
		var page int = max(1, application.height-7)
		var content string = renderCalendar(application.month, application.entries, application.config, todayDate(), application.width-4)
		var limit int = max(0, len(strings.Split(content, "\n"))-page)
		var delta int = page

		if key == "pgup" {
			delta = -page
		}

		application.scroll = max(0, min(limit, application.scroll+delta))
	case "h", "left":
		application.month = application.month.AddDate(0, -1, 0)
		application.scroll = 0
	case "l", "right":
		application.month = application.month.AddDate(0, 1, 0)
		application.scroll = 0
	case "j", "down":
		application.month = application.month.AddDate(1, 0, 0)
		application.scroll = 0
	case "k", "up":
		application.month = application.month.AddDate(-1, 0, 0)
		application.scroll = 0
	case "t":
		application.month = startOfMonth(time.Now())
		application.scroll = 0
	}

	return nil
}

func formatEntryDate(date string) string {
	var parsedDate time.Time
	var err error
	parsedDate, err = parseLocalDate(date)

	if err != nil {
		return date
	}

	return parsedDate.Format("Monday, January 2, 2006")
}
