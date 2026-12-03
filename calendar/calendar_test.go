package calendar

import "testing"

func TestBuildReturnsAWeek(t *testing.T) {
	entries := Build("Acme", "LinkedIn", "educate")
	if len(entries) != 7 { t.Fatalf("expected 7 entries, got %d", len(entries)) }
	if entries[0].Channel != "LinkedIn" { t.Fatal("channel was not propagated") }
}