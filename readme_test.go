package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestSanitizeCell(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		desc     string
	}{
		{
			name:     "plain text",
			input:    "hello world",
			expected: "hello world",
			desc:     "unchanged",
		},
		{
			name:     "pipe char",
			input:    "foo | bar",
			expected: "foo \\| bar",
			desc:     "pipe escaped",
		},
		{
			name:     "newline",
			input:    "line1\nline2",
			expected: "line1 line2",
			desc:     "newline becomes space",
		},
		{
			name:     "carriage return",
			input:    "line1\rline2",
			expected: "line1 line2",
			desc:     "carriage return becomes space",
		},
		{
			name:     "pipe and newline",
			input:    "foo | bar\nbaz",
			expected: "foo \\| bar baz",
			desc:     "both handled correctly",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
			desc:     "empty string unchanged",
		},
		{
			name:     "multiple pipes",
			input:    "a | b | c",
			expected: "a \\| b \\| c",
			desc:     "multiple pipes escaped",
		},
		{
			name:     "multiple newlines",
			input:    "line1\n\nline2",
			expected: "line1  line2",
			desc:     "multiple newlines become spaces",
		},
		{
			name:     "whitespace trimming",
			input:    "  text  ",
			expected: "text",
			desc:     "leading/trailing spaces trimmed",
		},
		{
			name:     "complex: whitespace, pipe, newline",
			input:    "  foo | bar\nbaz  ",
			expected: "foo \\| bar baz",
			desc:     "all transformations applied",
		},
		{
			name:     "only newlines and pipes",
			input:    "|\n|",
			expected: "\\| \\|",
			desc:     "pipes and newlines only",
		},
		{
			name:     "mixed line endings",
			input:    "line1\nline2\rline3",
			expected: "line1 line2 line3",
			desc:     "both \\n and \\r converted",
		},
		{
			name:     "backslash then pipe",
			input:    `\|`,
			expected: `\\\|`,
			desc:     "backslash escaped first so it can't neutralize the pipe escape (finding: literal backslash + unescaped pipe previously broke the table row)",
		},
		{
			name:     "lone backslash",
			input:    `a\b`,
			expected: `a\\b`,
			desc:     "backslash doubled so Markdown doesn't interpret it as an escape",
		},
		{
			name:     "raw html img tag",
			input:    "<img src=x onerror=alert(1)>",
			expected: "&lt;img src=x onerror=alert(1)&gt;",
			desc:     "angle brackets entity-escaped so raw HTML can't be injected from a third-party description",
		},
		{
			name:     "raw html script tag",
			input:    "<script>alert(1)</script>",
			expected: "&lt;script&gt;alert(1)&lt;/script&gt;",
			desc:     "script tags neutralized via entity escaping",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitizeCell(tt.input)
			if result != tt.expected {
				t.Errorf("%s: expected %q, got %q", tt.desc, tt.expected, result)
			}
		})
	}
}

func TestReadmeTemplateUsesManualRefreshInstructions(t *testing.T) {
	template, err := os.ReadFile("templates/readme.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	content := string(template)
	for _, required := range []string{
		"A maintainer runs `make update` locally",
		"a maintainer runs the local refresh command",
		"Before opening a PR, run `make test` locally",
	} {
		if !strings.Contains(content, required) {
			t.Errorf("README template is missing %q", required)
		}
	}
	for _, removed := range []string{
		"actions/workflows/update.yml",
		"daily GitHub Actions workflow",
		"The next daily run picks it up automatically",
	} {
		if strings.Contains(content, removed) {
			t.Errorf("README template still contains %q", removed)
		}
	}
}

func TestRenderReadme_TableRowsAndCallout(t *testing.T) {
	fixed := time.Date(2026, 9, 11, 3, 39, 0, 0, time.UTC)
	orig := timeNow
	timeNow = func() time.Time { return fixed }
	defer func() { timeNow = orig }()

	stats := []Stat{
		{CanonicalKey: "org/big", NameWithOwner: "org/big", URL: "https://github.com/org/big",
			Stars: 1_500_000, Language: "Go", PushedAt: fixed, Description: "huge | agent", Tags: []string{"terminal", "community"}},
		{CanonicalKey: "org/mid", NameWithOwner: "org/mid", URL: "https://github.com/org/mid",
			Stars: 1234, Language: "Rust", PushedAt: fixed, Description: "mid agent", Tags: []string{"terminal", "community"}},
		{CanonicalKey: "org/small", NameWithOwner: "org/small", URL: "https://github.com/org/small",
			Stars: 999, Language: "", PushedAt: fixed, Description: "small agent", Tags: []string{"terminal", "community"}},
	}
	// org/small has no delta: its row must show the em dash, and it must not
	// win the top-mover callout.
	deltas := map[string]int{"org/big": 12345, "org/mid": -3}

	out := t.TempDir() + "/README.md"
	paceChanges := map[string]PaceChange{"org/big": {Delta: 1.26, CurrentDays: 8, PreviousDays: 7}}
	observedDeltas := map[string]ObservedDelta{"org/big": {Delta: 100, Days: 1}, "org/mid": {Delta: 5, Days: 3}}
	if err := renderReadme("templates/readme.tmpl", out, stats, deltas, observedDeltas, paceChanges); err != nil {
		t.Fatalf("renderReadme: %v", err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	got := string(raw)

	want := []string{
		"Last updated 2026-09-11 03:39 UTC",
		"tools-3-blue",
		"| [org/big](https://github.com/org/big) | +12,345 |",
		"| [org/big](https://github.com/org/big) | +1.3 stars/day (8d vs 7d) |",
		"## 📈 Latest observed gains",
		"| [org/big](https://github.com/org/big) | +100 (1d) |",
		"| 🥇 | **[org/big](https://github.com/org/big)** | 1.5M | +100 (1d) | +12,345 | +1.3 stars/day (8d vs 7d) | `terminal` | huge \\| agent |",
		"| 🥈 | **[org/mid](https://github.com/org/mid)** | 1.2k | +5 (3d) | -3 | — | `terminal` | mid agent |",
		"| 🥉 | **[org/small](https://github.com/org/small)** | 999 | — | — | — | `terminal` | small agent |",
	}
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("README missing line:\n%s\n--- got ---\n%s", w, got)
		}
	}
	// A loss or a missing delta never counts as trending.
	if strings.Contains(got, "| [org/mid](https://github.com/org/mid) | -3 |") {
		t.Error("a repo that lost stars is listed as trending")
	}
}

func TestLatestObservedGainersSortsPositiveChanges(t *testing.T) {
	rows := []Row{
		{NameWithOwner: "org/a", HasObservedDelta: true, ObservedDelta: ObservedDelta{Delta: 20, Days: 4}},
		{NameWithOwner: "org/b", HasObservedDelta: true, ObservedDelta: ObservedDelta{Delta: 15, Days: 1}},
		{NameWithOwner: "org/c", HasObservedDelta: true, ObservedDelta: ObservedDelta{Delta: -2, Days: 1}},
		{NameWithOwner: "org/d", HasObservedDelta: false},
	}
	got := latestObservedGainers(rows)
	if len(got) != 2 || got[0].NameWithOwner != "org/b" || got[1].NameWithOwner != "org/a" {
		t.Fatalf("latest gainers = %+v, want positive changes sorted by daily rate", got)
	}
}

func TestRenderReadme_NoDeltasOmitsTrending(t *testing.T) {
	fixed := time.Date(2026, 9, 11, 3, 39, 0, 0, time.UTC)
	orig := timeNow
	timeNow = func() time.Time { return fixed }
	defer func() { timeNow = orig }()

	stats := []Stat{{CanonicalKey: "org/repo", NameWithOwner: "org/repo",
		URL: "https://github.com/org/repo", Stars: 10, PushedAt: fixed, Tags: []string{"terminal", "community"}}}

	out := t.TempDir() + "/README.md"
	if err := renderReadme("templates/readme.tmpl", out, stats, map[string]int{}, nil, nil); err != nil {
		t.Fatalf("renderReadme: %v", err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if strings.Contains(string(raw), "Trending this week") {
		t.Error("trending section rendered with no deltas available")
	}
}

func TestRenderReadme_MissingTemplateDoesNotTouchOutput(t *testing.T) {
	out := t.TempDir() + "/README.md"
	if err := os.WriteFile(out, []byte("previous"), 0o644); err != nil {
		t.Fatalf("seed file: %v", err)
	}
	if err := renderReadme("templates/does-not-exist.tmpl", out, nil, nil, nil, nil); err == nil {
		t.Fatal("expected an error for a missing template")
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(raw) != "previous" {
		t.Errorf("output = %q, want the existing README left intact", raw)
	}
}
