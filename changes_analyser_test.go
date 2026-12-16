package main

import "testing"

func TestGetChanges(t *testing.T) {
	lines, err := getChanges("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) == 0 || lines[0] != "# Changes" {
		t.Errorf("unexpected lines: %v", lines)
	}
}

func TestAnalyseChanges(t *testing.T) {
	productRe1 := `^\s*(?<heading>#+)\s+(?:(?<product>\d+\.\d+\.\d+) +\((?<version>\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?)\)|(?<version>\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?)|(?:\[(?<version>\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?)\])).+\((?<date>[-\d]+)\)\s*$`
	productRe2 := `^\s*(?<heading>#+)\s+(?:(?<version>\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?)|(?:\[(?<version>\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?)\])|(?:\[(?<product>\d+\.\d+\.\d+) +\((?<version>\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?)\)\])|(?:\[(?<version>\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?)\])).+\((?<date>[-\d]+)\)\s*$`
	tests := []struct {
		name      string
		changes   []string
		versionRe string
		n         int
		heading   int
		version   string
		date      string
		product   string
	}{
		{"no changes", nil, "", -1, 0, "", "", ""},
		{"just title", []string{"# Changes"}, "", -1, 0, "", "", ""},
		{"first change", []string{"# 1.0.1 (2011-05-21)"}, "", 0, 1, "1.0.1", "2011-05-21", ""},
		{"other change", []string{
			"## [14.0.3](https://github.com/prantlf/jsonlint/compare/v14.0.2...v14.0.3) (2023-04-27)",
		}, "", 0, 2, "14.0.3", "2023-04-27", ""},
		{"whole log", []string{"# Changes", "",
			"## [14.0.3](https://github.com/prantlf/jsonlint/compare/v14.0.2...v14.0.3) (2023-04-27)",
			"", "## 1.0.1 (2011-05-21)", ""}, "", 2, 2, "14.0.3", "2023-04-27", ""},
		{"first product", []string{"# 26.1.0 (1.0.1) (2011-05-21)"}, productRe1,
			0, 1, "1.0.1", "2011-05-21", "26.1.0"},
		{"other product", []string{
			"## [26.1.5 (14.0.3)](https://github.com/prantlf/jsonlint/compare/v14.0.2...v14.0.3) (2023-04-27)",
		}, productRe2, 0, 2, "14.0.3", "2023-04-27", "26.1.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := defaultOpts()
			if tt.versionRe != "" {
				opts.VersionRe = tt.versionRe
			}
			n, heading, version, date, product, err := analyseChanges(tt.changes, opts)
			if err != nil {
				t.Fatal(err)
			}
			if n != tt.n || heading != tt.heading || version != tt.version || date != tt.date || product != tt.product {
				t.Errorf("got (%d, %d, %q, %q, %q), want (%d, %d, %q, %q, %q)",
					n, heading, version, date, product, tt.n, tt.heading, tt.version, tt.date, tt.product)
			}
		})
	}
}

func TestGetLastChanges(t *testing.T) {
	changes := []string{"# Changes", "",
		"## [1.1.0](https://github.com/test/test/compare/v1.0.0...v1.1.0) (2023-05-01)",
		"", "### Features", "", "* Feature", "",
		"## 1.0.0 (2023-04-27)", ""}
	first, last, version, product, err := getLastChanges(changes, defaultOpts())
	if err != nil {
		t.Fatal(err)
	}
	if first != 2 || last != 7 || version != "1.1.0" || product != "" {
		t.Errorf("got (%d, %d, %q, %q)", first, last, version, product)
	}
}
