package main

import (
	"testing"
	"time"
)

func TestMonthWeeks(t *testing.T) {
	var testCases = []struct {
		month     string
		firstSlot int
		days      int
		weeks     int
	}{
		{month: "2024-02-01", firstSlot: 3, days: 29, weeks: 5},
		{month: "2025-02-01", firstSlot: 5, days: 28, weeks: 5},
		{month: "2026-06-01", firstSlot: 0, days: 30, weeks: 5},
		{month: "2026-03-01", firstSlot: 6, days: 31, weeks: 6},
		{month: "2021-02-01", firstSlot: 0, days: 28, weeks: 4},
	}

	for _, testCase := range testCases {
		t.Run(testCase.month, func(t *testing.T) {
			var month time.Time
			var err error
			month, err = time.Parse("2006-01-02", testCase.month)

			if err != nil {
				t.Fatal(err)
			}

			var weeks [][7]int = calendarWeeks(month)

			if len(weeks) != testCase.weeks || weeks[0][testCase.firstSlot] != 1 {
				t.Fatalf("incorrect Monday-based month layout: %+v", weeks)
			}

			var next int = 1

			for row, week := range weeks {
				for column, day := range week {
					var slot int = row*7 + column

					if slot < testCase.firstSlot || slot >= testCase.firstSlot+testCase.days {
						if day != 0 {
							t.Fatalf("expected padding, got %d", day)
						}

						continue
					}

					if day != next {
						t.Fatalf("got day %d, want %d", day, next)
					}

					next++
				}
			}

			if next != testCase.days+1 {
				t.Fatalf("missing days: stopped at %d", next)
			}
		})
	}
}
