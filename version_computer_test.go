package main

import (
	"testing"
	"time"
)

func TestComputeNextVersion(t *testing.T) {
	nowDate := time.Now().Format(dateFormat)
	commit := func(typ string, breaking bool) Commit {
		vars := Vars{"short_hash": {"0000000"}, "description": {"change"}}
		if typ != "" {
			vars["type"] = []string{typ}
		}
		if breaking {
			vars["BREAKING CHANGE"] = []string{"break"}
		}
		return Commit{vars: vars}
	}
	tagged := func(c Commit, tag string) Commit {
		c.tags = []string{tag}
		return c
	}
	tests := []struct {
		name    string
		commits []Commit
		last    string
		setup   func(*Opts)
		version string
		date    string
	}{
		{"last version differs", []Commit{{last: true, tags: []string{"v1.0.1"},
			vars: Vars{"date": {"2023-07-18"}}}}, "1.0.0", nil, "1.0.1", "2023-07-18"},
		{"last version same", []Commit{{tags: []string{"v1.0.0"}}}, "1.0.0", nil, "", ""},
		{"last version same assume", []Commit{{tags: []string{"v1.0.0"}}}, "1.0.0",
			func(o *Opts) { o.AssumePatch = true }, "1.0.1", nowDate},
		{"no last version", []Commit{{}}, "1.0.0", nil, "", ""},
		{"no last version assume", []Commit{{}}, "1.0.0",
			func(o *Opts) { o.AssumePatch = true }, "1.0.1", nowDate},
		{"patch", []Commit{commit("fix", false)}, "1.0.0", nil, "1.0.1", nowDate},
		{"minor", []Commit{commit("feat", false)}, "1.0.0", nil, "1.1.0", nowDate},
		{"major", []Commit{commit("chore", true)}, "1.0.0", nil, "2.0.0", nowDate},
		{"major reduced for 0", []Commit{commit("chore", true)}, "0.1.0", nil, "0.2.0", nowDate},
		{"major bumped for 0", []Commit{commit("chore", true)}, "0.1.0",
			func(o *Opts) { o.BumpMajor0 = true }, "1.0.0", nowDate},
		{"minor 2", []Commit{commit("fix", false), commit("feat", false)}, "1.0.0", nil, "1.1.0", nowDate},
		{"first pre-release", []Commit{commit("feat", false)}, "1.0.0",
			func(o *Opts) { o.PreRelease = true }, "1.0.1-next.0", nowDate},
		{"first pre-release 2", []Commit{commit("feat", false)}, "1.0.0",
			func(o *Opts) { o.PreRelease = true; o.PreID = "beta" }, "1.0.1-beta.0", nowDate},
		{"next pre-release", []Commit{commit("feat", false)}, "1.0.1-alpha",
			func(o *Opts) { o.PreRelease = true }, "1.0.1-alpha.1", nowDate},
		{"next pre-release 2", []Commit{commit("feat", false)}, "1.0.1-alpha.1",
			func(o *Opts) { o.PreRelease = true }, "1.0.1-alpha.2", nowDate},
		{"after pre-release", []Commit{commit("fix", false)}, "1.0.1-alpha", nil, "1.0.1", nowDate},
		{"after pre-release 2", []Commit{commit("feat", false)}, "1.0.1-alpha", nil, "1.1.0", nowDate},
		{"from commit", []Commit{tagged(commit("perf", false), "v2.0.0")}, "1.0.0", nil, "", ""},
		{"from commit assume", []Commit{tagged(commit("perf", false), "v2.0.0")}, "1.0.0",
			func(o *Opts) { o.AssumePatch = true }, "2.0.1", nowDate},
		{"from commit 2", []Commit{tagged(commit("", false), "v2.0.0")}, "1.0.0", nil, "", ""},
		{"from commit 2 assume", []Commit{tagged(commit("", false), "v2.0.0")}, "1.0.0",
			func(o *Opts) { o.AssumePatch = true }, "2.0.1", nowDate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := defaultOpts()
			if tt.setup != nil {
				tt.setup(opts)
			}
			version, date, err := computeNextVersion(tt.commits, tt.last, opts)
			if err != nil {
				t.Fatal(err)
			}
			if version != tt.version || date != tt.date {
				t.Errorf(`got ("%s", "%s"), want ("%s", "%s")`, version, date, tt.version, tt.date)
			}
		})
	}
}

func TestComputeNextProduct(t *testing.T) {
	tests := []struct{ last, want string }{
		{"", ""},
		{"26", "27"},
		{"26.1", "26.2"},
		{"26.4", "27.1"},
		{"26.1.4", "26.1.5"},
	}
	for _, tt := range tests {
		if got := computeNextProduct(tt.last); got != tt.want {
			t.Errorf(`computeNextProduct("%s") = "%s", want "%s"`, tt.last, got, tt.want)
		}
	}
}
