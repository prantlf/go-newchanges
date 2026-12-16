package main

import (
	"strings"

	strutil "github.com/prantlf/go-strutil"
)

func parseCommits(commitLog string, opts *Opts) ([]Commit, int, error) {
	d.LogStr("parse recent commits")
	d.StopTicking()
	defer d.StartTicking()
	lines := splitIntoLines(commitLog)

	reVertag, err := compileRe(`^` + opts.TagPrefix + `\d+\.\d+\.\d+(?:-[.0-9A-Za-z-]+)?$`)
	if err != nil {
		return nil, 0, err
	}
	defer reVertag.free()
	reNote, err := compileRe(`^\s*([ A-Z]+)\s*:\s*(.+)?$`)
	if err != nil {
		return nil, 0, err
	}
	defer reNote.free()
	reSubject, err := compileOptRe(opts.SubjectRe)
	if err != nil {
		return nil, 0, err
	}
	defer reSubject.free()
	reBody, err := compileOptRe(opts.BodyRe)
	if err != nil {
		return nil, 0, err
	}
	defer reBody.free()
	reFooter, err := compileOptRe(opts.FooterRe)
	if err != nil {
		return nil, 0, err
	}
	defer reFooter.free()

	var commits []Commit
	allCommitCount := 0
	lineCount := len(lines)
	for i := 0; i+3 < lineCount; {
		hash := lines[i]
		shortHash := hash[:min(7, len(hash))]
		date := lines[i+1]
		tagLine := lines[i+2]
		subject := lines[i+3]
		tags, ignored, err := collectTags(tagLine, reVertag)
		if err != nil {
			return nil, 0, err
		}
		if d.IsEnabled() {
			d.LogStr(shortHash + " " + subject + " (" + date + ")")
			if len(tags) > 0 {
				d.LogStr("> matching tags: " + strings.Join(tags, ", "))
			}
			if len(ignored) > 0 {
				d.LogStr("> ignored tags: " + strings.Join(ignored, ", "))
			}
		}

		vars := Vars{}

		from := i + 4
		j := from
		lastEmpty := 0
		noteName := ""
		var builder strings.Builder
		for ; j < lineCount; j++ {
			line := lines[j]
			if line == opts.CommitSep {
				j++
				break
			}

			if strutil.IsWhitespace(line) {
				lastEmpty = j
				if noteName != "" {
					val := strings.TrimRight(builder.String(), " \t\r\n")
					builder.Reset()
					if noteName == "type" {
						if mapped := opts.TypeMapping[val]; mapped != "" {
							d.Log(`> collected "%s": "%s" mapped to "%s"`, noteName, val, mapped)
							val = mapped
						} else {
							d.Log(`> collected "%s": "%s" (not mapped)`, noteName, val)
						}
					} else {
						d.Log(`> collected "%s": "%s"`, noteName, val)
					}
					vars.AddOne(noteName, val)
					noteName = ""
				}
			} else {
				d.LogStr(line)
				if noteName != "" {
					builder.WriteString(line)
					builder.WriteByte('\n')
				} else {
					matched, err := reNote.match(line)
					if err != nil {
						return nil, 0, err
					}
					if matched {
						if nameStart, nameEnd, ok := reNote.groupByIndex(1); ok {
							nameStart, nameEnd = strutil.AvoidSpaceWithin(line, nameStart, nameEnd)
							noteName = line[nameStart:nameEnd]
							builder.Reset()
							if start, ok := reNote.groupTextByIndex(2); ok && start != "" {
								builder.WriteString(start)
								builder.WriteByte('\n')
							}
						}
					}
				}
			}
		}
		i = j
		if lastEmpty == 0 {
			lastEmpty = i
		}

		if reSubject != nil {
			if err := collectVars(subject, reSubject, vars, opts); err != nil {
				return nil, 0, err
			}
		}

		if reBody != nil {
			if reSubject == nil {
				if err := collectVars(subject, reBody, vars, opts); err != nil {
					return nil, 0, err
				}
			}
			for j = from; j < lastEmpty; j++ {
				if err := collectVars(lines[j], reBody, vars, opts); err != nil {
					return nil, 0, err
				}
			}
		}

		if reFooter != nil {
			j = from
			if lastEmpty < i {
				j = lastEmpty
			}
			for ; j < i; j++ {
				if err := collectVars(lines[j], reFooter, vars, opts); err != nil {
					return nil, 0, err
				}
			}
		}

		if vars.Has("type") || len(tags) > 0 {
			vars.AddOne("short_hash", shortHash)
			vars.AddOne("hash", hash)
			vars.AddOne("date", date)
			commits = append(commits, Commit{
				last: allCommitCount == 0,
				tags: tags,
				vars: vars,
			})
		} else {
			d.LogStr("> commit type not detected")
		}
		allCommitCount++
	}

	d.StartTicking()
	d.Log(`collected "%d" entries`, len(commits))
	return commits, allCommitCount, nil
}

func collectVars(line string, re *regex, vars Vars, opts *Opts) error {
	matched, err := re.match(line)
	if err != nil || !matched {
		return err
	}
	for _, name := range re.names {
		spans := re.groupsByName(name)
		if len(spans) == 0 {
			d.Log(`> ignored "%s"`, name)
			continue
		}
		var vals []string
		for _, span := range spans {
			start, end := strutil.AvoidSpaceWithin(line, span[0], span[1])
			val := line[start:end]
			if name == "type" {
				if mapped := opts.TypeMapping[val]; mapped != "" {
					val = mapped
				}
			}
			if d.IsEnabled() {
				vals = append(vals, val)
			}
			vars.AddOne(name, val)
		}
		if d.IsEnabled() {
			d.LogStr(`> collected "` + name + `": "` + strings.Join(vals, `", "`) + `"`)
		}
	}
	return nil
}

func collectTags(line string, re *regex) ([]string, []string, error) {
	var tags, ignored []string
	start := 0
	for {
		next := strings.Index(line[start:], "tag: ")
		if next < 0 {
			break
		}
		start += next + 5
		tag := line[start:]
		end := strings.IndexByte(tag, ',')
		if end >= 0 {
			tag = tag[:end]
		}
		matched, err := re.matchesWhole(tag)
		if err != nil {
			return nil, nil, err
		}
		if matched {
			tags = append(tags, tag)
		} else if d.IsEnabled() {
			ignored = append(ignored, tag)
		}
		if end < 0 {
			break
		}
		start += end + 1
	}
	return tags, ignored, nil
}
