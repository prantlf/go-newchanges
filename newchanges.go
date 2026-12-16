package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	semver "github.com/Masterminds/semver/v3"
	cargs "github.com/prantlf/go-cargs"
	cli "github.com/prantlf/go-cli"
	debug "github.com/prantlf/go-debug"
	osutil "github.com/prantlf/go-osutil"
)

const version = "1.0.0"

const usage = `Updates the changelog file using git log messages.

Usage: newchanges [options] [commands]

Commands:
  init                      generate a config file with defaults

Options:
  -c|--config <name>        file name or path of the config file
  -l|--log <file>           file to read from and write to (default: to find)
  -x|--tag-prefix <prefix>  expect git tags prefixed (default: "v")
  -z|--heading <level>      level of the log entry headings (default: 2)
	-y|--logged-types <types> change types to include in the log
  -f|--from <hash>          start at a specific commit (default: last change)
  -t|--to <hash>            end at a specific commit (default: HEAD)
  -u|--try-unshallow        try fetch missing commits and tags if not found
  -p|--path <path>          consider only specific path (default: git root)
  -r|--repo-url <url>       URL of the git repository (default: from git)
  -o|--override-version <v> set the new version to the specified value
  -g|--override-product <v> set the product version to the specified value
  -e|--write-changes <file> write the new changes to the specified file
  -w|--write-version <file> write the version number to the specified file
  -a|--assume-patch         assume a patch release for insignificant commits
  -0|--bump-major-0         bump the major version also if it is 0
  -B|--no-bump-product      do not bump the product version (YY.Q.NNN)
  --pre-release             bump the existing pre-release number
  --pre-id <id>             first pre-release identifier (default: "next")
  -d|--dry-run              print the new changes on the console only
  -N|--no-failure           do not fail if the change log was not updated
  -i|--print-last           print changes for the last version on the console
  -q|--quiet                omit the summary note on the standard output
  -v|--verbose              print the new changes on the console too
  -V|--version              print the version of the executable and exits
  -h|--help                 print the usage information and exits

Default change types to include in the log: "feat", "fix", "perf". If
the commit message includes the note "BREAKING CHANGE", it will be
included in the log regardless of its type.

Examples:
  $ newchanges -f v0.1.0 -t v0.2.0
  $ newchanges -d`

type Opts struct {
	Config          string            `json:"-" ini:"-" yaml:"-"`
	Quiet           bool              `json:"quiet" ini:"quiet" yaml:"quiet"`
	Verbose         bool              `json:"verbose" ini:"verbose" yaml:"verbose"`
	Log             string            `json:"log" ini:"log" yaml:"log"`
	TagPrefix       string            `json:"tag-prefix" ini:"tag-prefix" yaml:"tag-prefix"`
	From            string            `json:"from" ini:"from" yaml:"from"`
	To              string            `json:"to" ini:"to" yaml:"to"`
	TryUnshallow    bool              `json:"try-unshallow" ini:"try-unshallow" yaml:"try-unshallow"`
	Path            string            `json:"path" ini:"path" yaml:"path"`
	RepoURL         string            `json:"repo-url" ini:"repo-url" yaml:"repo-url"`
	OverrideVersion string            `json:"override-version" ini:"override-version" yaml:"override-version"`
	OverrideProduct string            `json:"override-product" ini:"override-product" yaml:"override-product"`
	WriteChanges    string            `json:"write-changes" ini:"write-changes" yaml:"write-changes"`
	WriteVersion    string            `json:"write-version" ini:"write-version" yaml:"write-version"`
	AssumePatch     bool              `json:"assume-patch" ini:"assume-patch" yaml:"assume-patch"`
	BumpMajor0      bool              `json:"bump-major-0" ini:"bump-major-0" yaml:"bump-major-0"`
	BumpProduct     bool              `json:"bump-product" ini:"bump-product" yaml:"bump-product"`
	PreRelease      bool              `json:"pre-release" ini:"pre-release" yaml:"pre-release"`
	PreID           string            `json:"pre-id" ini:"pre-id" yaml:"pre-id"`
	DryRun          bool              `json:"dry-run" ini:"dry-run" yaml:"dry-run"`
	Failure         bool              `json:"failure" ini:"failure" yaml:"failure"`
	PrintLast       bool              `json:"print-last" ini:"print-last" yaml:"print-last"`
	CommitSep       string            `json:"commit-sep" ini:"commit-sep" yaml:"commit-sep"`
	SubjectRe       string            `json:"subject-re" ini:"subject-re" yaml:"subject-re"`
	BodyRe          string            `json:"body-re" ini:"body-re" yaml:"body-re"`
	FooterRe        string            `json:"footer-re" ini:"footer-re" yaml:"footer-re"`
	VersionRe       string            `json:"version-re" ini:"version-re" yaml:"version-re"`
	Prolog          string            `json:"prolog" ini:"prolog" yaml:"prolog"`
	VersionTpl      string            `json:"version-tpl" ini:"version-tpl" yaml:"version-tpl"`
	ChangeTpl       string            `json:"change-tpl" ini:"change-tpl" yaml:"change-tpl"`
	CommitTpl       string            `json:"commit-tpl" ini:"commit-tpl" yaml:"commit-tpl"`
	LoggedTypes     stringList        `json:"logged-types" ini:"logged-types" yaml:"logged-types"`
	TypeMapping     map[string]string `json:"type-mapping" ini:"type-mapping,section" yaml:"type-mapping"`
	TypeTitles      map[string]string `json:"type-titles" ini:"type-titles,section" yaml:"type-titles"`
	Heading         int               `json:"heading" ini:"heading" yaml:"heading"`
}

func defaultOpts() *Opts {
	return &Opts{
		TagPrefix:   "v",
		PreID:       "next",
		BumpProduct: true,
		Failure:     true,
		CommitSep:   "----------==========----------",
		SubjectRe:   `^\s*(?<type>[^: ]+)\s*:\s*(?<description>.+)$`,
		VersionRe:   `^\s*(?<heading>#+)\s+(?:(?<version>\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?)|(?:\[(?<version>\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?)\])).+\((?<date>[-\d]+)\)\s*$`,
		Prolog:      "# Changes",
		VersionTpl:  "{heading} [{version}]({repo_url}/compare/{tag_prefix}{prev_version}...{tag_prefix}{version}) ({date})",
		ChangeTpl:   "#{heading} {title}",
		CommitTpl:   "* {description} ([{short_hash}]({repo_url}/commit/{hash}))",
		LoggedTypes: stringList{"feat", "fix", "perf"},
		TypeMapping: map[string]string{},
		TypeTitles: map[string]string{
			"feat":            "Features",
			"fix":             "Bug Fixes",
			"perf":            "Performance Improvements",
			"refactor":        "Refactoring",
			"docs":            "Documentation",
			"style":           "Source Code Styling",
			"build":           "Build Configuration",
			"chore":           "Chores",
			"BREAKING CHANGE": "BREAKING CHANGES",
		},
		Heading: 2,
	}
}

func main() {
	cli.RunWithOpts(&cli.Cli{
		Input:     cargs.Input{Version: version},
		Usage:     usage,
		CfgOpt:    "c",
		CfgGenArg: "init",
		CfgFile:   ".newchanges",
	}, defaultOpts(), body)
}

func plural(count int) string {
	if count > 1 {
		return "s"
	}
	return ""
}

func showProduct(product string) string {
	if product != "" {
		return " (product " + product + ")"
	}
	return ""
}

func body(opts *Opts, _ []string) error {
	changesDir := ""
	changesFile := ""
	var changes []string
	lastChange := -1
	lastVersion := ""
	lastDate := ""
	lastProduct := ""
	changesFileFound := false
	if opts.Log != "" {
		changesFile = opts.Log
		_, err := os.Stat(opts.Log)
		changesFileFound = err == nil
	} else {
		var err error
		if changesDir, err = getGitRoot(); err != nil {
			return err
		}
		if changesDir != "" {
			if changesName, ok := osutil.ExistIn([]string{"CHANGELOG.md", "CHANGES.md"}, changesDir); ok {
				changesFile = filepath.Join(changesDir, changesName)
				changesFileFound = true
			}
		}
	}

	if opts.PrintLast {
		if !changesFileFound {
			return errors.New("change log not found")
		}
		changes, err := getChanges(changesFile)
		if err != nil {
			return err
		}
		firstLine, lastLine, lastVer, lastProd, err := getLastChanges(changes, opts)
		if err != nil {
			return err
		}
		if firstLine < 0 {
			return fail("no last changes found", opts)
		}
		contents := ""
		if opts.Verbose || opts.WriteChanges != "" {
			contents = strings.Join(changes[firstLine:lastLine], "\n")
		}
		if opts.Verbose {
			fmt.Print(contents)
		}
		if !opts.Quiet {
			if opts.Verbose {
				fmt.Print("\n\n")
			}
			fmt.Printf("version %s%s and %d lines printed\n", lastVer, showProduct(lastProd),
				lastLine-firstLine)
		}
		if opts.WriteChanges != "" {
			if err := os.WriteFile(opts.WriteChanges, []byte(contents), 0o644); err != nil {
				return err
			}
		}
		if opts.WriteVersion != "" {
			if err := os.WriteFile(opts.WriteVersion, []byte(lastVer), 0o644); err != nil {
				return err
			}
		}
		return nil
	}

	if changesFileFound {
		var err error
		if changes, err = getChanges(changesFile); err != nil {
			return err
		}
		var heading int
		if lastChange, heading, lastVersion, lastDate, lastProduct, err = analyseChanges(changes, opts); err != nil {
			return err
		}
		if heading > 0 && heading != opts.Heading {
			opts.Heading = heading
		}
	}

	commitLog, err := getCommits(lastVersion, lastDate, opts)
	if err != nil {
		return err
	}
	commits, allCommitCount, err := parseCommits(commitLog, opts)
	if err != nil {
		return err
	}
	if len(commits) == 0 {
		loc := getLocation(lastVersion, lastDate, opts)
		msg := "commits"
		if allCommitCount > 0 {
			msg = fmt.Sprintf("classified commits from %d commit%s", allCommitCount, plural(allCommitCount))
		}
		return fail(fmt.Sprintf("no %s found %s", msg, loc), opts)
	}

	var nextVersion, nextDate string
	if opts.OverrideVersion != "" {
		if _, err := semver.StrictNewVersion(opts.OverrideVersion); err != nil {
			return err
		}
		nextVersion = opts.OverrideVersion
		nextDate = time.Now().Format(dateFormat)
	} else {
		if nextVersion, nextDate, err = computeNextVersion(commits, lastVersion, opts); err != nil {
			return err
		}
		if nextVersion == "" {
			loc := getLocation(lastVersion, lastDate, opts)
			return fail(fmt.Sprintf("no significant commits from %d classified commit%s from %d total found %s",
				len(commits), plural(len(commits)), allCommitCount, loc), opts)
		}
	}

	nextProduct := lastProduct
	if opts.OverrideProduct != "" {
		nextProduct = opts.OverrideProduct
	} else if opts.BumpProduct {
		nextProduct = computeNextProduct(lastProduct)
	}

	newChanges, err := generateChanges(commits, lastVersion, nextVersion, nextDate, nextProduct, opts)
	if err != nil {
		return err
	}
	prefix := ""
	suffix := ""
	contents := ""
	if (changesFile == "" && changesDir == "") || opts.DryRun {
		contents = strings.Join(newChanges, "\n")
		fmt.Print(contents)
		if !opts.Quiet {
			prefix = "\n"
			suffix = "printed"
		}
	} else {
		if opts.Verbose {
			contents = strings.Join(newChanges, "\n")
			fmt.Print(contents)
			if !opts.Quiet {
				prefix = "\n"
			}
		}
		if changesFile == "" {
			changesFile = filepath.Join(changesDir, "CHANGELOG.md")
		}
		if !opts.Quiet {
			dchangesFile := debug.Rwd(changesFile)
			if strings.HasPrefix(dchangesFile, "./") || strings.HasPrefix(dchangesFile, `.\`) {
				dchangesFile = dchangesFile[2:]
			}
			suffix = `written to "` + dchangesFile + `"`
		}
		if err := appendChanges(changesFile, changes, lastChange, newChanges, opts); err != nil {
			return err
		}
	}
	if !opts.Quiet {
		loc := getLocation(lastVersion, lastDate, opts)
		fmt.Printf("%sdiscovered %d classified commit%s from %d total %s\n", prefix, len(commits),
			plural(len(commits)), allCommitCount, loc)
		fmt.Printf("version %s (%s)%s and %d lines %s\n", nextVersion, nextDate,
			showProduct(nextProduct), len(newChanges), suffix)
	}
	if opts.WriteChanges != "" {
		if contents == "" {
			contents = strings.Join(newChanges, "\n")
		}
		if err := os.WriteFile(opts.WriteChanges, []byte(contents), 0o644); err != nil {
			return err
		}
	}
	if opts.WriteVersion != "" {
		if err := os.WriteFile(opts.WriteVersion, []byte(nextVersion), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// fail returns the error or just prints the message if failures are disabled.
func fail(msg string, opts *Opts) error {
	if !opts.Failure {
		fmt.Println(msg)
		return nil
	}
	return errors.New(msg)
}

func getLocation(lastVersion string, lastDate string, opts *Opts) string {
	from := opts.From
	if from == "" {
		if lastVersion != "" {
			from = opts.TagPrefix + lastVersion + " (" + lastDate + ")"
		} else {
			from = "the beginning"
		}
	}
	to := ""
	if opts.To != "" {
		to = " until " + opts.To
	}
	at := ""
	if opts.Path != "" {
		at = ` at "` + opts.Path + `"`
	}
	return "since " + from + to + at
}
