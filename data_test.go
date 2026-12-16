package main

import (
	"slices"
	"testing"

	template "github.com/prantlf/go-template"
)

func testTemplateData(t *testing.T, empty template.TemplateData, filled template.TemplateData, name string) {
	t.Helper()
	if empty.Has("dummy") {
		t.Error(`Has("dummy") = true`)
	}
	if !empty.Has(name) {
		t.Errorf(`Has("%s") = false`, name)
	}
	if got := filled.GetOne("dummy"); got != "" {
		t.Errorf(`GetOne("dummy") = "%s"`, got)
	}
	if got := filled.GetOne(name); got != "42" {
		t.Errorf(`GetOne("%s") = "%s"`, name, got)
	}
	if got := filled.GetMore("dummy"); len(got) != 0 {
		t.Errorf(`GetMore("dummy") = %v`, got)
	}
	if got := filled.GetMore(name); !slices.Equal(got, []string{"42"}) {
		t.Errorf(`GetMore("%s") = %v`, name, got)
	}
}

func TestChangeData(t *testing.T) {
	testTemplateData(t, &ChangeData{}, &ChangeData{title: "42"}, "title")
}

func TestPrepData(t *testing.T) {
	testTemplateData(t, &PrepData{}, &PrepData{heading: "42"}, "heading")
}

func TestVersionData(t *testing.T) {
	testTemplateData(t, &VersionData{}, &VersionData{version: "42"}, "version")
}

func TestVars(t *testing.T) {
	testTemplateData(t, Vars{"test": {"42"}}, Vars{"test": {"42"}}, "test")
}

func TestVarsAddOne(t *testing.T) {
	vars := Vars{}
	vars.AddOne("test", "42")
	if got := vars["test"]; !slices.Equal(got, []string{"42"}) {
		t.Errorf("first add: %v", got)
	}
	vars.AddOne("test", "43")
	if got := vars["test"]; !slices.Equal(got, []string{"42", "43"}) {
		t.Errorf("second add: %v", got)
	}
}

func TestVarsAddMore(t *testing.T) {
	vars := Vars{}
	vars.AddMore("test", []string{"42"})
	if got := vars["test"]; !slices.Equal(got, []string{"42"}) {
		t.Errorf("first add: %v", got)
	}
	vars.AddMore("test", []string{"43"})
	if got := vars["test"]; !slices.Equal(got, []string{"42", "43"}) {
		t.Errorf("second add: %v", got)
	}
}
