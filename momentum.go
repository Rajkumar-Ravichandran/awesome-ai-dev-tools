package main

import (
	"math"
	"time"
)

type PaceChange struct {
	Delta        float64
	CurrentDays  int
	PreviousDays int
}

// computePaceChangesAt compares the average daily star gain in two observed
// windows. It returns no value unless both windows have a snapshot for a repo.
// The current window ends at anchor. The previous window ends at the selected
// current-window baseline. Each window may be up to slackDays longer than days;
// rates use actual calendar-day lengths so sparse refreshes are not treated as
// exact seven-day intervals.
func computePaceChangesAt(
	history []Snapshot,
	current Snapshot,
	anchor time.Time,
	days int,
	slackDays int,
) map[string]PaceChange {
	changes := map[string]PaceChange{}
	anchorDate, err := time.Parse("2006-01-02", anchor.UTC().Format("2006-01-02"))
	if err != nil || days <= 0 || slackDays < 0 {
		return changes
	}

	for repo, currentStars := range current.Stars {
		currentBase, currentBaseDate, ok := latestObservedBaseline(
			history, repo, anchorDate, days, slackDays,
		)
		if !ok {
			continue
		}
		previousBase, previousBaseDate, ok := latestObservedBaseline(
			history, repo, currentBaseDate, days, slackDays,
		)
		if !ok {
			continue
		}

		currentDays := int(anchorDate.Sub(currentBaseDate).Hours() / 24)
		previousDays := int(currentBaseDate.Sub(previousBaseDate).Hours() / 24)
		if currentDays <= 0 || previousDays <= 0 {
			continue
		}
		currentPace := float64(currentStars-currentBase) / float64(currentDays)
		previousPace := float64(currentBase-previousBase) / float64(previousDays)
		changes[repo] = PaceChange{
			Delta:        math.Round((currentPace-previousPace)*10) / 10,
			CurrentDays:  currentDays,
			PreviousDays: previousDays,
		}
	}
	return changes
}

// latestObservedBaseline returns the newest snapshot for repo in the interval
// (anchor-(days+slackDays), anchor-days]. Missing repo values do not hide an
// earlier usable observation inside the interval.
func latestObservedBaseline(
	history []Snapshot,
	repo string,
	anchor time.Time,
	days int,
	slackDays int,
) (int, time.Time, bool) {
	cutoff := anchor.AddDate(0, 0, -days)
	lowerBound := anchor.AddDate(0, 0, -(days + slackDays))
	valuesByDate := map[string]int{}
	ambiguousDates := map[string]bool{}
	for _, snapshot := range history {
		value, hasValue := snapshot.Stars[repo]
		if !hasValue {
			continue
		}
		date, err := time.Parse("2006-01-02", snapshot.Date)
		if err != nil || !date.After(lowerBound) || date.After(cutoff) {
			continue
		}
		if existing, found := valuesByDate[snapshot.Date]; found && existing != value {
			ambiguousDates[snapshot.Date] = true
			continue
		}
		valuesByDate[snapshot.Date] = value
	}

	var selectedDate string
	var selected time.Time
	for dateText := range valuesByDate {
		if ambiguousDates[dateText] || (selectedDate != "" && dateText <= selectedDate) {
			continue
		}
		date, err := time.Parse("2006-01-02", dateText)
		if err != nil {
			continue
		}
		selectedDate = dateText
		selected = date
	}
	if selectedDate == "" {
		return 0, time.Time{}, false
	}
	return valuesByDate[selectedDate], selected, true
}
