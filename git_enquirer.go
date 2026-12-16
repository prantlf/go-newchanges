package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	osutil "github.com/prantlf/go-osutil"
)

const dateFormat = "2006-01-02"

func getGitRoot() (string, error) {
	return executeGit("git rev-parse --show-toplevel")
}

func getRemoteURL() (string, error) {
	return executeGit("git remote get-url origin")
}

func getRepoURL(remoteURL string) (string, error) {
	var repoURL string
	if strings.HasPrefix(remoteURL, "git@") {
		colon := strings.IndexByte(remoteURL, ':')
		if colon <= 0 {
			return "", fmt.Errorf(`unrecognised git remote url: "%s"`, remoteURL)
		}
		repoURL = "https://" + remoteURL[4:colon] + "/" + remoteURL[colon+1:]
	} else if strings.HasPrefix(remoteURL, "https:") {
		repoURL = remoteURL
	} else {
		return "", fmt.Errorf(`unrecognised git remote url: "%s"`, remoteURL)
	}
	return strings.TrimSuffix(repoURL, ".git"), nil
}

func getCommits(version string, date string, opts *Opts) (string, error) {
	from := opts.From
	if from == "" && version != "" {
		from = opts.TagPrefix + version
	}
	if opts.TryUnshallow {
		if _, err := executeGit("git cat-file -e " + from); err != nil {
			last, err := time.Parse(dateFormat, date)
			if err != nil {
				return "", err
			}
			since := last.AddDate(0, 0, -1).Format(dateFormat)
			cmd := "git pull --tags --ff-only --shallow-since=" + since + " origin HEAD"
			if _, err := executeGit(cmd); err != nil {
				return "", err
			}
		}
	}
	cmd := `git log --format="%H%n%as%n%D%n%B%n` + opts.CommitSep + `"`
	if from != "" || opts.To != "" {
		cmd += " " + from + ".." + opts.To
	}
	if opts.Path != "" {
		cmd += ` -- "` + opts.Path + `"`
	}
	return executeGit(cmd)
}

// executeGit merges the standard error to the output, so that the first
// line of the error output can be included in the error message.
func executeGit(cmd string) (string, error) {
	cmd += " 2>&1"
	out, err := osutil.Execute(cmd)
	if err != nil {
		// Shorten `"<cmd>" exited with <code>: <output>` to `git exited with ...`.
		if msg, ok := strings.CutPrefix(err.Error(), `"`+cmd+`" `); ok {
			return "", errors.New("git " + msg)
		}
		return "", err
	}
	return out, nil
}
