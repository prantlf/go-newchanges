package main

import (
	"os"
	"strings"

	debug "github.com/prantlf/go-debug"
)

var d = debug.NewDebug("newchanges")

// splitIntoLines splits the text to lines separated by LF or CRLF.
// A trailing line break doesn't produce an extra empty line.
func splitIntoLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines
}

func getChanges(changesFile string) ([]string, error) {
	d.LogStr("get previous changes")
	d.Log(`reading "%s"`, d.Rwd(changesFile))
	contents, err := os.ReadFile(changesFile)
	if err != nil {
		return nil, err
	}
	changes := splitIntoLines(string(contents))
	d.Log("received %d lines", len(changes))
	return changes, nil
}

func analyseChanges(changes []string, opts *Opts) (int, int, string, string, string, error) {
	d.LogStr("analyse previous changes")
	d.StopTicking()
	defer d.StartTicking()
	reVersion, err := compileRe(opts.VersionRe)
	if err != nil {
		return 0, 0, "", "", "", err
	}
	defer reVersion.free()

	for i, line := range changes {
		d.Log(`%d: "%s"`, i, line)
		matched, err := reVersion.match(line)
		if err != nil {
			return 0, 0, "", "", "", err
		}
		if matched {
			heading := 0
			if start, end, ok := reVersion.groupByName("heading"); ok {
				heading = end - start
			}
			lastProduct, _ := reVersion.groupTextByName("product")
			lastVersion, _ := reVersion.groupTextByName("version")
			date, _ := reVersion.groupTextByName("date")
			d.StartTicking()
			d.Log(`> version "%s" (%s) (product %s) found (heading %d)`, lastVersion, date,
				lastProduct, heading)
			return i, heading, lastVersion, date, lastProduct, nil
		}
	}

	d.StartTicking()
	d.LogStr("> no version found")
	return -1, 0, "", "", "", nil
}

func getLastChanges(changes []string, opts *Opts) (int, int, string, string, error) {
	d.LogStr("get last changes")
	d.StopTicking()
	defer d.StartTicking()
	reVersion, err := compileRe(opts.VersionRe)
	if err != nil {
		return 0, 0, "", "", err
	}
	defer reVersion.free()

	firstLine := -1
	lastLine := -1
	lastVersion := ""
	lastProduct := ""
	for i, line := range changes {
		d.Log(`%d: "%s"`, i, line)
		if line == "" {
			continue
		}
		matched, err := reVersion.match(line)
		if err != nil {
			return 0, 0, "", "", err
		}
		if matched {
			ver, _ := reVersion.groupTextByName("version")
			prodVer, _ := reVersion.groupTextByName("product")
			d.Log(`> version "%s" (product %s) found`, ver, prodVer)
			if firstLine >= 0 {
				break
			}
			firstLine = i
			lastVersion = ver
			lastProduct = prodVer
		}
		lastLine = i
	}

	d.StartTicking()
	if firstLine >= 0 {
		d.Log("> last log from line %d to line %d inclusive", firstLine, lastLine)
		return firstLine, lastLine + 1, lastVersion, lastProduct, nil
	}

	d.LogStr("> no version found")
	return -1, 0, "", "", nil
}
