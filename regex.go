package main

import (
	"slices"

	pcre "github.com/GRbit/go-pcre/v2"
)

// regex wraps a compiled PCRE pattern with a reusable matcher. Group names
// may repeat in the pattern, like Oniguruma allowed it, and lookups by name
// consider all groups with that name.
type regex struct {
	re     pcre.Regexp
	m      *pcre.Matcher
	names  []string
	groups map[string][]int
}

func compileRe(pattern string) (*regex, error) {
	re, err := pcre.Compile(pattern, pcre.DUPNAMES)
	if err != nil {
		return nil, err
	}
	r := &regex{
		re:     re,
		m:      re.NewMatcherString("", 0),
		groups: map[string][]int{},
	}
	for _, cn := range re.CaptureNames() {
		if _, ok := r.groups[cn.Name]; !ok {
			r.names = append(r.names, cn.Name)
		}
		r.groups[cn.Name] = append(r.groups[cn.Name], cn.Index)
	}
	for _, nums := range r.groups {
		slices.Sort(nums)
	}
	return r, nil
}

// compileOptRe returns nil if the pattern is empty.
func compileOptRe(pattern string) (*regex, error) {
	if pattern == "" {
		return nil, nil
	}
	return compileRe(pattern)
}

func (r *regex) free() {
	if r != nil {
		r.m.Free()
		r.re.Free()
	}
}

// match matches the pattern at the start of s, like onig_match did.
// An empty s never matches.
func (r *regex) match(s string) (bool, error) {
	if s == "" {
		return false, nil
	}
	if r.m.MatchStringWFlags(s, pcre.ANCHORED) {
		return true, nil
	}
	return false, r.m.Error
}

// matchesWhole checks if the pattern matches the whole s.
func (r *regex) matchesWhole(s string) (bool, error) {
	matched, err := r.match(s)
	if !matched {
		return false, err
	}
	_, end, _ := r.groupByIndex(0)
	return end == len(s), nil
}

func (r *regex) groupByIndex(i int) (int, int, bool) {
	if i > r.m.Groups {
		return 0, 0, false
	}
	idx := r.m.GroupIndices(i)
	if idx == nil {
		return 0, 0, false
	}
	return idx[0], idx[1], true
}

func (r *regex) groupTextByIndex(i int) (string, bool) {
	if _, _, ok := r.groupByIndex(i); !ok {
		return "", false
	}
	return r.m.GroupString(i), true
}

// groupByName returns the first participating group with the name.
func (r *regex) groupByName(name string) (int, int, bool) {
	for _, i := range r.groups[name] {
		if start, end, ok := r.groupByIndex(i); ok {
			return start, end, true
		}
	}
	return 0, 0, false
}

func (r *regex) groupTextByName(name string) (string, bool) {
	for _, i := range r.groups[name] {
		if text, ok := r.groupTextByIndex(i); ok {
			return text, true
		}
	}
	return "", false
}

// groupsByName returns spans of all participating groups with the name.
func (r *regex) groupsByName(name string) [][2]int {
	var spans [][2]int
	for _, i := range r.groups[name] {
		if start, end, ok := r.groupByIndex(i); ok {
			spans = append(spans, [2]int{start, end})
		}
	}
	return spans
}
