package models

import "testing"

func TestNormalizeName(t *testing.T) {
	got := NormalizeName("  University   of  Melbourne ")
	if got != "university of melbourne" {
		t.Fatalf("got %q", got)
	}
}

func TestBuildMatchKeyIsStable(t *testing.T) {
	a := BuildMatchKey(1, "University of Melbourne", "aus")
	b := BuildMatchKey(1, "  university  of melbourne", "AUS")
	if a != b {
		t.Fatal("same university should produce the same key")
	}
	if a == BuildMatchKey(2, "University of Melbourne", "AUS") {
		t.Fatal("different match version should change the key")
	}

}

func TestNewValidation(t *testing.T) {
	if _, err := NewUniversity("", "AUS", "abc"); err == nil {
		t.Fatal("empty name should fail")
	}
	if _, err := NewUniversity("X", "AU", "abc"); err == nil {
		t.Fatal("2-letter country should fail")
	}
	u, err := NewUniversity("X", "aus", "abc")
	if err != nil || u.CountryISO != "AUS" || u.Status != StatusDraft {
		t.Fatalf("unexpected result: %+v, %v", u, err)
	}
	if u.MatchKey == "" || u.MatchVersion != CurrentMatchVersion || u.MatchText != "x" {
		t.Fatalf("match fields not set: %+v", u)
	}
}
