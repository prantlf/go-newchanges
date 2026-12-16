package main

import (
	"strconv"
	"strings"
	"time"

	semver "github.com/Masterminds/semver/v3"
	semvut "github.com/prantlf/go-semvut"
)

func incrementName(inc semvut.Increment) string {
	switch inc {
	case semvut.Major:
		return "major"
	case semvut.Minor:
		return "minor"
	default:
		return "patch"
	}
}

func computeNextVersion(commits []Commit, lastVersion string, opts *Opts) (string, string, error) {
	d.LogStr("compute the next version number")
	d.StopTicking()
	defer d.StartTicking()
	lastCommit := &commits[0]
	if lastCommit.last && len(lastCommit.tags) > 0 {
		tagVersion := getVersion(lastCommit.tags[0], opts)
		if tagVersion != lastVersion {
			d.StartTicking()
			d.Log(`the last commit contains the next version: "%s"`, tagVersion)
			return tagVersion, lastCommit.vars.GetOne("date"), nil
		}
	}

	nextVersion := ""
	for _, commit := range commits {
		if len(commit.tags) > 0 {
			nextVersion = commit.tags[0]
			break
		}
	}
	if nextVersion != "" {
		nextVersion = getVersion(nextVersion, opts)
		d.Log(`previous version read from a commit: "%s"`, nextVersion)
	} else {
		nextVersion = lastVersion
		d.Log(`previous version read from the change log: "%s"`, nextVersion)
	}

	var increment semvut.Increment
	guessed := false
	logCommit := func(kind string, commit *Commit) {
		if d.IsEnabled() {
			d.LogStr(kind + `: "` + commit.vars.GetOne("short_hash") + `" "` +
				commit.vars.GetOne("description") + `"`)
		}
	}
	for i := range commits {
		commit := &commits[i]
		if len(commit.tags) > 0 {
			break
		}

		typ := commit.vars.GetOne("type")
		if typ == "" {
			continue
		}

		if commit.vars.Has("BREAKING CHANGE") {
			logCommit("major", commit)
			increment = semvut.Major
			guessed = true
			break
		}

		if strings.HasPrefix(typ, "fix") || strings.HasPrefix(typ, "perf") {
			if !guessed {
				increment = semvut.Patch
				guessed = true
				logCommit("patch", commit)
			}
		} else if strings.HasPrefix(typ, "feat") {
			if !guessed || increment == semvut.Patch {
				increment = semvut.Minor
				guessed = true
				logCommit("minor", commit)
			}
		}
	}

	if !guessed {
		if !opts.AssumePatch {
			d.StartTicking()
			d.LogStr("no significat commit found")
			return "", "", nil
		}
		increment = semvut.Patch
		d.LogStr("assume patch release from insignificant commits")
	} else {
		d.Log("infer %s release from significant commits", incrementName(increment))
	}

	verNum, err := semver.StrictNewVersion(nextVersion)
	if err != nil {
		return "", "", err
	}
	if increment == semvut.Major && verNum.Major() == 0 && !opts.BumpMajor0 {
		d.LogStr("reduce the change severity to minor because of the major number 0")
		increment = semvut.Minor
	}

	if opts.PreRelease {
		nextVersion = semvut.NextPreRelease(verNum, opts.PreID).String()
	} else {
		nextVersion = semvut.NextRelease(verNum, increment).String()
	}

	d.StartTicking()
	d.Log(`the next version will be "%s"`, nextVersion)
	return nextVersion, time.Now().Format(dateFormat), nil
}

func computeNextProduct(lastProduct string) string {
	if lastProduct == "" {
		return ""
	}

	d.LogStr("compute the next product number")
	d.StopTicking()

	parts := strings.Split(lastProduct, ".")
	numbers := make([]int, len(parts))
	for i, part := range parts {
		numbers[i], _ = strconv.Atoi(part)
	}
	switch len(numbers) {
	case 1:
		parts[0] = strconv.Itoa(numbers[0] + 1)
	case 2:
		if numbers[1] == 4 {
			parts[0] = strconv.Itoa(numbers[0] + 1)
			parts[1] = "1"
		} else {
			parts[1] = strconv.Itoa(numbers[1] + 1)
		}
	default:
		parts[2] = strconv.Itoa(numbers[2] + 1)
	}
	nextProduct := strings.Join(parts, ".")

	d.StartTicking()
	d.Log(`the next product will be "%s"`, nextProduct)
	return nextProduct
}

func getVersion(tag string, opts *Opts) string {
	return strings.TrimPrefix(tag, opts.TagPrefix)
}
