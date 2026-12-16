package main

import "testing"

func TestRegexMatch(t *testing.T) {
	re, err := compileRe(`(?<issue>#\d+)`)
	if err != nil {
		t.Fatal(err)
	}
	defer re.free()
	tests := []struct {
		s           string
		match, full bool
	}{
		{"#12", true, true},
		{"#12 x", true, false},
		{"see #12", false, false},
		{"", false, false},
	}
	for _, tt := range tests {
		if got, err := re.match(tt.s); err != nil || got != tt.match {
			t.Errorf(`match("%s") = %v, %v, want %v`, tt.s, got, err, tt.match)
		}
		if got, err := re.matchesWhole(tt.s); err != nil || got != tt.full {
			t.Errorf(`matchesWhole("%s") = %v, %v, want %v`, tt.s, got, err, tt.full)
		}
	}
}
