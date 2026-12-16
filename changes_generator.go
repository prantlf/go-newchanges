package main

import (
	"bufio"
	"os"
	"slices"
	"strings"

	template "github.com/prantlf/go-template"
)

func generateChanges(commits []Commit, lastVersion string, nextVersion string, nextDate string, nextProduct string, opts *Opts) ([]string, error) {
	d.LogStr("generate new changes")
	d.StopTicking()
	defer d.StartTicking()
	heading := strings.Repeat("#", opts.Heading)

	repoURL := opts.RepoURL
	if repoURL == "" {
		remoteURL, err := getRemoteURL()
		if err != nil {
			return nil, err
		}
		if repoURL, err = getRepoURL(remoteURL); err != nil {
			return nil, err
		}
	}
	repoURL = strings.ReplaceAll(repoURL, "{", `\{`)

	prepData := &PrepData{
		heading:   heading,
		repoURL:   repoURL,
		tagPrefix: opts.TagPrefix,
	}
	prepOpts := &template.ReplacerOpts{
		Vars: []string{"heading", "repo_url", "tag_prefix"},
	}
	prepare := func(source string) (string, *template.Template, error) {
		replacer, err := template.ParseReplacerOpt(source, prepOpts)
		if err != nil {
			return "", nil, err
		}
		prepared := replacer.Replace(prepData)
		tpl, err := template.ParseTemplate(prepared)
		if err != nil {
			return "", nil, err
		}
		return prepared, tpl, nil
	}
	_, versionTpl, err := prepare(opts.VersionTpl)
	if err != nil {
		return nil, err
	}
	changeSource, changeTpl, err := prepare(opts.ChangeTpl)
	if err != nil {
		return nil, err
	}
	_, commitTpl, err := prepare(opts.CommitTpl)
	if err != nil {
		return nil, err
	}

	// The lines are collected in the reverse order and reversed at the end.
	lines := make([]string, 0, len(commits)+1)
	changes := Vars{}
	var brokenChanges []string
	prevVersion := lastVersion
	versionCommit := -1
	needsEoln := true

	for i := len(commits); i >= 0; {
		i--
		var thisVersion, thisDate string
		if i >= 0 {
			commit := &commits[i]

			typ := commit.vars.GetOne("type")
			if typ != "" {
				broken := commit.vars.GetMore("BREAKING CHANGE")
				if len(broken) > 0 {
					changes.AddMore("broken", broken)
					if !slices.Contains(opts.LoggedTypes, typ) && !slices.Contains(brokenChanges, typ) {
						brokenChanges = append(brokenChanges, typ)
					}
				}

				if len(broken) > 0 || slices.Contains(opts.LoggedTypes, typ) {
					commitLine := commitTpl.Generate(commit.vars)
					changes[typ] = slices.Insert(changes[typ], 0, commitLine)
				}
			}

			if len(commit.tags) == 0 {
				continue
			}

			thisVersion = getVersion(commit.tags[0], opts)
			thisDate = commit.vars.GetOne("date")
		} else if i+1 != versionCommit {
			thisVersion = nextVersion
			thisDate = nextDate
		} else {
			break
		}

		if broken, ok := changes["broken"]; ok {
			if needsEoln {
				lines = append(lines, "")
				needsEoln = false
			}

			for _, thisChange := range broken {
				lines = append(lines, thisChange, "")
			}

			title, ok := opts.TypeTitles["BREAKING CHANGE"]
			if !ok {
				title = "BREAKING CHANGES"
			}
			changeLine := changeTpl.Generate(&ChangeData{title: title})
			lines = append(lines, changeLine, "")
		}

		for j := len(opts.LoggedTypes) + len(brokenChanges) - 1; j >= 0; j-- {
			var change string
			if j >= len(opts.LoggedTypes) {
				change = brokenChanges[j-len(opts.LoggedTypes)]
			} else {
				change = opts.LoggedTypes[j]
			}
			if thisChanges, ok := changes[change]; ok {
				if needsEoln {
					lines = append(lines, "")
					needsEoln = false
				}

				lines = append(lines, thisChanges...)

				title, ok := opts.TypeTitles[change]
				if !ok {
					title = change
				}
				headingLine := strings.ReplaceAll(changeSource, "{title}", title)
				lines = append(lines, "", headingLine, "")
			}
		}

		if needsEoln {
			lines = append(lines, "")
		}

		versionLine := versionTpl.Generate(&VersionData{
			product:     nextProduct,
			prevVersion: prevVersion,
			version:     thisVersion,
			date:        thisDate,
		})
		lines = append(lines, versionLine)

		clear(changes)
		brokenChanges = brokenChanges[:0]
		prevVersion = thisVersion
		versionCommit = i
		needsEoln = true
	}
	slices.Reverse(lines)

	d.StartTicking()
	d.Log("generated %d lines", len(lines))
	return lines, nil
}

func appendChanges(changesFile string, changes []string, lastChange int, newChanges []string, opts *Opts) (err error) {
	d.LogStr("appending the new changes to the log")
	d.Log(`writing "%s"`, d.Rwd(changesFile))
	file, err := os.Create(changesFile)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()
	w := bufio.NewWriter(file)
	writeln := func(line string) {
		w.WriteString(line)
		w.WriteByte('\n')
	}

	if lastChange >= 0 {
		for _, line := range changes[:lastChange] {
			writeln(line)
		}
		for _, line := range newChanges {
			writeln(line)
		}
		for _, line := range changes[lastChange:] {
			writeln(line)
		}
	} else {
		if len(changes) > 0 {
			for _, line := range changes {
				writeln(line)
			}
		} else {
			writeln(opts.Prolog)
			writeln("")
		}
		for _, line := range newChanges {
			writeln(line)
		}
	}
	if err = w.Flush(); err != nil {
		return err
	}

	d.Log("written %d lines", len(newChanges))
	return nil
}
