package main

import (
	"reflect"
	"testing"
)

const sep = "\n----------==========----------"

func TestParseCommits(t *testing.T) {
	breaking := "The default environment recognises only JSON Schema drafts 06 and 07 automatically. Not 04 any more. The environment for JSON Schema drafts 04 has to be selected explicitly.\n" +
		"Also, JSON Schema drafts 06 and 07 are handled by AJV@8 instead of AJV@6. It shouldn't make any difference, but the implementation is new and could perform a stricter validation."
	tests := []struct {
		name  string
		log   string
		setup func(*Opts)
		count int
		tags  []string
		vars  Vars
	}{
		{name: "no commits", log: "", count: 0},
		{name: "unclassified commit", log: `1740851f1fc2edc5c626241e8a737523bcabf8d8
2010-03-13

Initial commit
` + sep, count: 1},
		{name: "significant commit", log: `b1535a3ec24be7913f0005cdd617680c02086cdf
2023-03-05

fix: Replace ajv@6 with ajv-draft-04

Support JSON Schema draft 04 by a more modern package.
` + sep, count: 1, vars: Vars{
			"short_hash":  {"b1535a3"},
			"hash":        {"b1535a3ec24be7913f0005cdd617680c02086cdf"},
			"date":        {"2023-03-05"},
			"type":        {"fix"},
			"description": {"Replace ajv@6 with ajv-draft-04"},
		}},
		{name: "commit with note", log: `0b9130ceae5f6f27cbe3e6d65207127862ffe584
2023-03-05

feat: Support JSON Schema drafts 2019-09 and 2020-12 and JSON Type Definition

Upgrade AJV to the latest version and retain the previous AJV@6
to be able to support JSON Schema draft 04.

BREAKING CHANGE: ` + breaking + `
` + sep, count: 1, vars: Vars{
			"short_hash":      {"0b9130c"},
			"hash":            {"0b9130ceae5f6f27cbe3e6d65207127862ffe584"},
			"date":            {"2023-03-05"},
			"type":            {"feat"},
			"description":     {"Support JSON Schema drafts 2019-09 and 2020-12 and JSON Type Definition"},
			"BREAKING CHANGE": {breaking},
		}},
		{name: "commit with two notes", log: `0b9130ceae5f6f27cbe3e6d65207127862ffe584
2023-03-05

feat: Support JSON Schema drafts 2019-09 and 2020-12 and JSON Type Definition

BREAKING CHANGE: ` + breaking + `

REMARKS: Upgrade AJV to the latest version and retain the previous AJV@6 to be able to support JSON Schema draft 04.
` + sep, count: 1, vars: Vars{
			"short_hash":      {"0b9130c"},
			"hash":            {"0b9130ceae5f6f27cbe3e6d65207127862ffe584"},
			"date":            {"2023-03-05"},
			"type":            {"feat"},
			"description":     {"Support JSON Schema drafts 2019-09 and 2020-12 and JSON Type Definition"},
			"BREAKING CHANGE": {breaking},
			"REMARKS":         {"Upgrade AJV to the latest version and retain the previous AJV@6 to be able to support JSON Schema draft 04."},
		}},
		{name: "simple release commit", log: `a3de000313453b9012511b3252ed43085dbdfb96
2023-03-05
tag: v13.0.0
13.0.0
` + sep, count: 1, tags: []string{"v13.0.0"}, vars: Vars{
			"short_hash": {"a3de000"},
			"hash":       {"a3de000313453b9012511b3252ed43085dbdfb96"},
			"date":       {"2023-03-05"},
		}},
		{name: "complex release commit", log: `a3de000313453b9012511b3252ed43085dbdfb96
2023-03-05
tag: v13.0.0
chore(release): 13.0.0 [skip ci]

# [13.0.0](https://github.com/prantlf/jsonlint/compare/v12.0.0...v13.0.0) (2023-03-05)

### Features

* Support JSON Schema drafts 2019-09 and 2020-12 and JSON Type Definition ([0b9130c](https://github.com/prantlf/jsonlint/commit/0b9130ceae5f6f27cbe3e6d65207127862ffe584))

### BREAKING CHANGES

* The default environment recognises only JSON Schema drafts 06 and 07 automatically. Not 04 any more.
` + sep, count: 1, tags: []string{"v13.0.0"}, vars: Vars{
			"short_hash":  {"a3de000"},
			"hash":        {"a3de000313453b9012511b3252ed43085dbdfb96"},
			"date":        {"2023-03-05"},
			"type":        {"chore(release)"},
			"description": {"13.0.0 [skip ci]"},
		}},
		{name: "head release commit", log: `ffc5c32d2811c00b8f237592467fcc898f035c9f
2023-04-27
HEAD -> master, tag: v14.0.3, tag: v-next, origin/master, origin/HEAD
chore(release): 14.0.3 [skip ci]

## [14.0.3](https://github.com/prantlf/jsonlint/compare/v14.0.2...v14.0.3) (2023-04-27)

### Bug Fixes

* Ensure error location by custom parsing ([9757213](https://github.com/prantlf/jsonlint/commit/9757213eda5de9684099024d0c4f59e4d4f59c97))
* Upgrade dependencies ([30f611a](https://github.com/prantlf/jsonlint/commit/30f611a1fc24a9003929a1f399d1694de65401ed))
` + sep, count: 1, tags: []string{"v14.0.3"}, vars: Vars{
			"short_hash":  {"ffc5c32"},
			"hash":        {"ffc5c32d2811c00b8f237592467fcc898f035c9f"},
			"date":        {"2023-04-27"},
			"type":        {"chore(release)"},
			"description": {"14.0.3 [skip ci]"},
		}},
		{name: "custom description 1", log: `b1535a3ec24be7913f0005cdd617680c02086cdf
2023-03-05

Replace ajv@6 with ajv-draft-04 (fix)
` + sep, setup: func(o *Opts) {
			o.SubjectRe = `^\s*(?<description>.+)\s*\((?<type>[^ ]+)\)\s*$`
		}, count: 1, vars: Vars{
			"short_hash":  {"b1535a3"},
			"hash":        {"b1535a3ec24be7913f0005cdd617680c02086cdf"},
			"date":        {"2023-03-05"},
			"type":        {"fix"},
			"description": {"Replace ajv@6 with ajv-draft-04"},
		}},
		{name: "custom description 2", log: `b1535a3ec24be7913f0005cdd617680c02086cdf
2023-03-05

Replace ajv@6 with ajv-draft-04 (fix, #87, #101)
` + sep, setup: func(o *Opts) {
			o.SubjectRe = `^\s*(?<description>.+)\s*\((?<type>[^ ]+)(?:\s*,\s*#(?<issue>[^ ]+))?(?:\s*,\s*#(?<issue>[^ ]+))?\)\s*$`
		}, count: 1, vars: Vars{
			"short_hash":  {"b1535a3"},
			"hash":        {"b1535a3ec24be7913f0005cdd617680c02086cdf"},
			"date":        {"2023-03-05"},
			"type":        {"fix"},
			"issue":       {"87", "101"},
			"description": {"Replace ajv@6 with ajv-draft-04"},
		}},
		{name: "custom footer", log: `b1535a3ec24be7913f0005cdd617680c02086cdf
2023-03-05

Replace ajv@6 with ajv-draft-04

Type: fix
Fixes #87 #95
Fixes #101` + sep, setup: func(o *Opts) {
			o.SubjectRe = `^\s*(?<description>.+)$`
			o.FooterRe = `^(?:Type:\s*(?<type>[^ ]+))|(?:Fixes\s*#(?<issue>[^ ]+)(?:\s*#(?<issue>[^ ]+))?)\s*$`
		}, count: 1, vars: Vars{
			"short_hash":  {"b1535a3"},
			"hash":        {"b1535a3ec24be7913f0005cdd617680c02086cdf"},
			"date":        {"2023-03-05"},
			"type":        {"fix"},
			"issue":       {"87", "95", "101"},
			"description": {"Replace ajv@6 with ajv-draft-04"},
		}},
		{name: "mapped type", log: `b1535a3ec24be7913f0005cdd617680c02086cdf
2023-03-06

defect: Replace ajv@6 with ajv-draft-04

Support JSON Schema draft 04 by a more modern package.
` + sep, setup: func(o *Opts) {
			o.TypeMapping = map[string]string{"defect": "fix"}
		}, count: 1, vars: Vars{
			"short_hash":  {"b1535a3"},
			"hash":        {"b1535a3ec24be7913f0005cdd617680c02086cdf"},
			"date":        {"2023-03-06"},
			"type":        {"fix"},
			"description": {"Replace ajv@6 with ajv-draft-04"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := defaultOpts()
			if tt.setup != nil {
				tt.setup(opts)
			}
			commits, count, err := parseCommits(tt.log, opts)
			if err != nil {
				t.Fatal(err)
			}
			if count != tt.count {
				t.Errorf("all commit count = %d, want %d", count, tt.count)
			}
			if tt.vars == nil {
				if len(commits) != 0 {
					t.Errorf("got %d commits, want none", len(commits))
				}
				return
			}
			if len(commits) != 1 {
				t.Fatalf("got %d commits, want 1", len(commits))
			}
			if !commits[0].last {
				t.Error("the commit is not marked as last")
			}
			if !reflect.DeepEqual(commits[0].tags, tt.tags) {
				t.Errorf("tags = %v, want %v", commits[0].tags, tt.tags)
			}
			if !reflect.DeepEqual(commits[0].vars, tt.vars) {
				t.Errorf("vars = %#v\nwant %#v", commits[0].vars, tt.vars)
			}
		})
	}
}
