package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetGitRoot(t *testing.T) {
	root, err := getGitRoot()
	if err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if root != filepath.ToSlash(wd) {
		t.Errorf(`got "%s", want "%s"`, root, wd)
	}
}

func TestGetRepoURL(t *testing.T) {
	tests := []struct{ remote, want string }{
		{"https://github.com/prantlf/go-newchanges", "https://github.com/prantlf/go-newchanges"},
		{"git@github.com:prantlf/go-newchanges.git", "https://github.com/prantlf/go-newchanges"},
	}
	for _, tt := range tests {
		got, err := getRepoURL(tt.remote)
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf(`getRepoURL("%s") = "%s", want "%s"`, tt.remote, got, tt.want)
		}
	}
}

func TestGetRepoURLUnrecognised(t *testing.T) {
	for _, remote := range []string{"dummy", "git@github.com"} {
		_, err := getRepoURL(remote)
		want := `unrecognised git remote url: "` + remote + `"`
		if err == nil || err.Error() != want {
			t.Errorf(`getRepoURL("%s") error = %v, want "%s"`, remote, err, want)
		}
	}
}

func TestExecuteGitError(t *testing.T) {
	_, err := executeGit("git rev-parse --verify no-such-ref-for-sure")
	want := "git exited with 128: fatal: Needed a single revision"
	if err == nil || err.Error() != want {
		t.Errorf(`got %v, want "%s"`, err, want)
	}
}
