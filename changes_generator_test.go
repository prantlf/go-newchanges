package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	repo        = "https://github.com/test/test"
	fixAjv      = "* Replace ajv@6 with ajv-draft-04 ([b1535a3](https://github.com/test/test/commit/b1535a3ec24be7913f0005cdd617680c02086cdf))"
	fixUpgrade  = "* Upgrade dependencies and require Node.js 14 ([87205c2](https://github.com/test/test/commit/87205c2427a0ebe0d791a4189b2b2346506601b3))"
	breakNode14 = "* Dropped support for Node.js 12. The minimum supported version is Node.js 14.\n* Solaris is not upported any more, because Node.js dropped support for it."
	breakNode4  = "* Dependencies (commander, at least) dropped support for Node.js 4. Node.js 6 should still work, but officially it is not supported either.\nYou should upgrade to the current or still supported Node.js LTS version."
)

func ajvVars() Vars {
	return Vars{
		"type":        {"fix"},
		"short_hash":  {"b1535a3"},
		"hash":        {"b1535a3ec24be7913f0005cdd617680c02086cdf"},
		"date":        {"2023-03-05"},
		"description": {"Replace ajv@6 with ajv-draft-04"},
	}
}

func upgradeVars() Vars {
	return Vars{
		"type":        {"fix"},
		"short_hash":  {"87205c2"},
		"hash":        {"87205c2427a0ebe0d791a4189b2b2346506601b3"},
		"date":        {"2023-03-04"},
		"description": {"Upgrade dependencies and require Node.js 14"},
	}
}

func withBreaking(vars Vars, breaking string) Vars {
	vars["BREAKING CHANGE"] = []string{breaking}
	return vars
}

func TestGenerateChanges(t *testing.T) {
	choreVars := withBreaking(Vars{
		"type":        {"chore"},
		"short_hash":  {"4a8f2d9"},
		"hash":        {"4a8f2d9c27428da32b95f607bf7952190636af9f"},
		"date":        {"2019-12-22"},
		"description": {"Upgrade package dependencies"},
	}, breakNode4)
	tests := []struct {
		name    string
		commits []Commit
		next    string
		product string
		setup   func(*Opts)
		want    []string
	}{
		{"one tagged fix", []Commit{{last: true, tags: []string{"v1.0.1"}, vars: ajvVars()}},
			"1.0.2", "", nil, []string{
				"## [1.0.1](https://github.com/test/test/compare/v1.0.0...v1.0.1) (2023-03-05)",
				"", "### Bug Fixes", "", fixAjv, "",
			}},
		{"one new fix", []Commit{{last: true, vars: ajvVars()}}, "1.0.1", "", nil, []string{
			"## [1.0.1](https://github.com/test/test/compare/v1.0.0...v1.0.1) (2023-08-05)",
			"", "### Bug Fixes", "", fixAjv, "",
		}},
		{"two new fixes", []Commit{{last: true, vars: ajvVars()}, {vars: upgradeVars()}},
			"1.0.1", "", nil, []string{
				"## [1.0.1](https://github.com/test/test/compare/v1.0.0...v1.0.1) (2023-08-05)",
				"", "### Bug Fixes", "", fixUpgrade, fixAjv, "",
			}},
		{"two versions", []Commit{{last: true, vars: ajvVars()},
			{tags: []string{"v1.0.1"}, vars: upgradeVars()}}, "1.0.2", "", nil, []string{
			"## [1.0.2](https://github.com/test/test/compare/v1.0.1...v1.0.2) (2023-08-05)",
			"", "### Bug Fixes", "", fixAjv, "",
			"## [1.0.1](https://github.com/test/test/compare/v1.0.0...v1.0.1) (2023-03-04)",
			"", "### Bug Fixes", "", fixUpgrade, "",
		}},
		{"fix with breaking change", []Commit{{last: true,
			vars: withBreaking(upgradeVars(), breakNode14)}}, "1.0.1", "", nil, []string{
			"## [1.0.1](https://github.com/test/test/compare/v1.0.0...v1.0.1) (2023-08-05)",
			"", "### Bug Fixes", "", fixUpgrade, "",
			"### BREAKING CHANGES", "", breakNode14, "",
		}},
		{"fix and chore with breaking change", []Commit{
			{last: true, vars: withBreaking(upgradeVars(), breakNode14)},
			{last: true, vars: choreVars}}, "1.0.1", "", nil, []string{
			"## [1.0.1](https://github.com/test/test/compare/v1.0.0...v1.0.1) (2023-08-05)",
			"", "### Bug Fixes", "", fixUpgrade, "",
			"### Chores", "",
			"* Upgrade package dependencies ([4a8f2d9](https://github.com/test/test/commit/4a8f2d9c27428da32b95f607bf7952190636af9f))", "",
			"### BREAKING CHANGES", "", breakNode14, "", breakNode4, "",
		}},
		{"product", []Commit{{last: true, tags: []string{"v1.0.1"}, vars: ajvVars()}},
			"1.0.2", "26.1.0", func(o *Opts) {
				o.VersionTpl = "{heading} [{product} ({version})]({repo_url}/compare/{tag_prefix}{prev_version}...{tag_prefix}{version}) ({date})"
			}, []string{
				"## [26.1.0 (1.0.1)](https://github.com/test/test/compare/v1.0.0...v1.0.1) (2023-03-05)",
				"", "### Bug Fixes", "", fixAjv, "",
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := defaultOpts()
			opts.RepoURL = repo
			if tt.setup != nil {
				tt.setup(opts)
			}
			got, err := generateChanges(tt.commits, "1.0.0", tt.next, "2023-08-05", tt.product, opts)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

func TestAppendChanges(t *testing.T) {
	file := filepath.Join(t.TempDir(), "CHANGELOG.md")
	changes := []string{"# Changes", "", "## 1.0.0 (2023-04-27)", ""}
	if err := appendChanges(file, changes, 2, []string{"## 1.0.1 (2023-05-01)", ""}, defaultOpts()); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := "# Changes\n\n## 1.0.1 (2023-05-01)\n\n## 1.0.0 (2023-04-27)\n\n"
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
