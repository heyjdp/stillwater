package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestFirstPrefixMatch(t *testing.T) {
	opts := []string{"Technology", "Tech", "Art"}
	cases := []struct {
		typed, want string
	}{
		{"", ""},               // nothing typed
		{"Te", "Technology"},   // first matching option, in order
		{"te", "Technology"},   // case-insensitive
		{"Tech", "Technology"}, // exact option still completes to a longer one
		{"Technology", ""},     // nothing longer to complete
		{"Zoo", ""},            // no match
		{"ar", "Art"},          // case-insensitive, canonical casing returned
	}
	for _, c := range cases {
		if got := firstPrefixMatch(opts, c.typed); got != c.want {
			t.Errorf("firstPrefixMatch(%q) = %q, want %q", c.typed, got, c.want)
		}
	}
}

func typeInto(e *completionEntry, s string) {
	for _, r := range s {
		e.TypedRune(r)
	}
}

func TestCompletionEntryTabCompletes(t *testing.T) {
	test.NewTempApp(t)
	e := newCompletionEntry([]string{"Technology", "Art"})

	typeInto(e, "Te")
	if e.Text != "Technology" {
		t.Fatalf("after typing: Text = %q, want the completed suggestion", e.Text)
	}
	if e.Committed() != "Te" {
		t.Fatalf("Committed = %q, want %q (just what was typed)", e.Committed(), "Te")
	}
	if !e.AcceptsTab() {
		t.Fatalf("AcceptsTab should be true while a suggestion is showing")
	}

	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	if e.Text != "Technology" || e.Committed() != "Technology" {
		t.Fatalf("Tab should complete: Text=%q Committed=%q, want both %q", e.Text, e.Committed(), "Technology")
	}
	if e.AcceptsTab() {
		t.Fatalf("AcceptsTab should be false once the suggestion is taken (Tab then moves focus)")
	}
}

func TestCompletionEntryCanonicalCasing(t *testing.T) {
	test.NewTempApp(t)
	e := newCompletionEntry([]string{"Tech"})
	typeInto(e, "te")
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	if e.Text != "Tech" {
		t.Fatalf("completing should snap to the option's spelling: got %q", e.Text)
	}
}

func TestCompletionEntryEnterSubmits(t *testing.T) {
	test.NewTempApp(t)
	e := newCompletionEntry([]string{"Technology"})
	submitted := ""
	e.onSubmit = func() { submitted = e.Committed() }

	// A new category that happens to be a prefix of an existing one: Enter
	// submits what was typed, not the showing suggestion.
	typeInto(e, "Tech")
	if e.Text != "Technology" {
		t.Fatalf("typing should show the suggestion: Text=%q", e.Text)
	}
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if submitted != "Tech" {
		t.Fatalf("Enter should submit the typed text, not the suggestion: got %q", submitted)
	}
	if e.Text != "Tech" {
		t.Fatalf("Enter should drop the unaccepted suggestion: Text=%q", e.Text)
	}
}

func TestCompletionEntryNoMatchIsVerbatim(t *testing.T) {
	test.NewTempApp(t)
	e := newCompletionEntry([]string{"Art"})
	typeInto(e, "Zoo")
	if e.Text != "Zoo" || e.Committed() != "Zoo" {
		t.Fatalf("no match should leave text verbatim: Text=%q Committed=%q", e.Text, e.Committed())
	}
}

func TestCompletionEntryFocusLostDropsSuggestion(t *testing.T) {
	test.NewTempApp(t)
	e := newCompletionEntry([]string{"Technology"})
	typeInto(e, "Te")
	e.FocusLost()
	if e.Text != "Te" {
		t.Fatalf("leaving the field should drop the unaccepted suggestion: got %q", e.Text)
	}
}

func TestCompletionEntryBackspace(t *testing.T) {
	test.NewTempApp(t)
	e := newCompletionEntry([]string{"Technology"})
	typeInto(e, "Te")
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	if e.Committed() != "T" {
		t.Fatalf("backspace should delete a typed char, not the suggestion: Committed=%q", e.Committed())
	}
	if e.Text != "Technology" {
		t.Fatalf("backspace should re-suggest: Text=%q", e.Text)
	}
}
