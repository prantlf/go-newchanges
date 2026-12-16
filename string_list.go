package main

import (
	"strings"

	"github.com/aeolun/json5"
)

// stringList is set from a comma-separated text as a whole, so that a value
// from the command line replaces a value from the configuration file instead
// of being appended to it. Configuration files can use either a list or
// a comma-separated string.
type stringList []string

func (l *stringList) UnmarshalText(text []byte) error {
	s := strings.TrimSpace(string(text))
	if s == "" {
		*l = stringList{}
		return nil
	}
	items := strings.Split(s, ",")
	for i, item := range items {
		items[i] = strings.TrimSpace(item)
	}
	*l = items
	return nil
}

func (l *stringList) UnmarshalJSON(data []byte) error {
	return l.unmarshalAny(func(v any) error { return json5.Unmarshal(data, v) })
}

func (l *stringList) UnmarshalYAML(unmarshal func(any) error) error {
	return l.unmarshalAny(unmarshal)
}

func (l *stringList) unmarshalAny(unmarshal func(any) error) error {
	var items []string
	if err := unmarshal(&items); err == nil {
		*l = items
		return nil
	}
	var s string
	if err := unmarshal(&s); err != nil {
		return err
	}
	return l.UnmarshalText([]byte(s))
}
