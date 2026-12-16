package main

// Vars maps variable names to one or more values collected from a commit.
// It implements template.TemplateData.
type Vars map[string][]string

type Commit struct {
	last bool
	tags []string
	vars Vars
}

func (m Vars) AddOne(name string, val string) {
	m[name] = append(m[name], val)
}

func (m Vars) AddMore(name string, vals []string) {
	m[name] = append(m[name], vals...)
}

func (m Vars) Has(name string) bool {
	_, ok := m[name]
	return ok
}

func (m Vars) GetOne(name string) string {
	if vals := m[name]; len(vals) > 0 {
		return vals[0]
	}
	return ""
}

func (m Vars) GetMore(name string) []string {
	return m[name]
}
