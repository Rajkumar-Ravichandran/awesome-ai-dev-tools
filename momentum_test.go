package main

import (
	"testing"
	"time"
)

func TestComputePaceChangesAt(t *testing.T) {
	anchor := time.Date(2026, 12, 28, 7, 39, 0, 0, time.UTC)
	day := func(daysAgo int, stars *int) Snapshot {
		values := map[string]int{}
		if stars != nil {
			values["org/repo"] = *stars
		}
		return Snapshot{Date: anchor.AddDate(0, 0, -daysAgo).Format("2006-01-02"), Stars: values}
	}
	value := func(n int) *int { return &n }

	tests := []struct {
		name       string
		history    []Snapshot
		current    int
		want       PaceChange
		wantMetric bool
	}{
		{
			name:       "growth pace increases",
			history:    []Snapshot{day(14, value(100)), day(7, value(170))},
			current:    310,
			want:       PaceChange{Delta: 10, CurrentDays: 7, PreviousDays: 7},
			wantMetric: true,
		},
		{
			name:       "growth pace slows",
			history:    []Snapshot{day(14, value(100)), day(7, value(200))},
			current:    230,
			want:       PaceChange{Delta: -10, CurrentDays: 7, PreviousDays: 7},
			wantMetric: true,
		},
		{
			name:       "uses the latest available observations and actual day lengths",
			history:    []Snapshot{day(17, value(110)), day(8, value(200)), day(7, nil)},
			current:    272,
			want:       PaceChange{Delta: -1, CurrentDays: 8, PreviousDays: 9},
			wantMetric: true,
		},
		{
			name:    "missing prior window stays unavailable",
			history: []Snapshot{day(7, value(170))},
			current: 310,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := computePaceChangesAt(
				tt.history,
				Snapshot{Date: anchor.Format("2006-01-02"), Stars: map[string]int{"org/repo": tt.current}},
				anchor,
				7,
				3,
			)
			pace, ok := got["org/repo"]
			if ok != tt.wantMetric {
				t.Fatalf("metric present = %v, want %v; got %v", ok, tt.wantMetric, got)
			}
			if ok && pace != tt.want {
				t.Errorf("pace change = %+v, want %+v", pace, tt.want)
			}
		})
	}
}

func TestLatestObservedBaselineSkipsConflictingDuplicateDates(t *testing.T) {
	anchor := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	history := []Snapshot{
		{Date: "2026-12-19", Stars: map[string]int{"org/repo": 100}},
		{Date: "2026-12-20", Stars: map[string]int{"org/repo": 120}},
		{Date: "2026-12-20", Stars: map[string]int{"org/repo": 121}},
	}
	stars, date, ok := latestObservedBaseline(history, "org/repo", anchor, 7, 3)
	if !ok || stars != 100 || date.Format("2006-01-02") != "2026-12-19" {
		t.Fatalf("baseline = (%d, %s, %v), want unambiguous Dec 19 observation", stars, date.Format("2006-01-02"), ok)
	}
}

func TestComputePaceChangesAtNoHistory(t *testing.T) {
	got := computePaceChangesAt(nil, Snapshot{Stars: map[string]int{"org/repo": 100}}, time.Now(), 7, 3)
	if got == nil || len(got) != 0 {
		t.Fatalf("no-history result = %v, want an empty map", got)
	}
}
