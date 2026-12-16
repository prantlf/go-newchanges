package main

import (
	"slices"
	"testing"

	cargs "github.com/prantlf/go-cargs"
)

func TestStringListUnmarshal(t *testing.T) {
	tests := []struct {
		name      string
		unmarshal func(*stringList) error
		want      []string
	}{
		{"text", func(l *stringList) error { return l.UnmarshalText([]byte(" feat , fix ")) },
			[]string{"feat", "fix"}},
		{"empty text", func(l *stringList) error { return l.UnmarshalText(nil) }, []string{}},
		{"json array", func(l *stringList) error { return l.UnmarshalJSON([]byte(`["feat", "fix",]`)) },
			[]string{"feat", "fix"}},
		{"json string", func(l *stringList) error { return l.UnmarshalJSON([]byte(`"feat,fix"`)) },
			[]string{"feat", "fix"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := stringList{"perf"}
			if err := tt.unmarshal(&l); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(l, tt.want) {
				t.Errorf("got %v, want %v", l, tt.want)
			}
		})
	}
}

func TestStringListReplacedFromCommandLine(t *testing.T) {
	opts := defaultOpts()
	if _, err := cargs.ParseTo(usage, &cargs.Input{Args: []string{"--logged-types", "docs"}}, opts); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(opts.LoggedTypes, stringList{"docs"}) {
		t.Errorf("got %v, want [docs]", opts.LoggedTypes)
	}
}
