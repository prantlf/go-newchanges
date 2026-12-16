package main

// PrepData implements template.TemplateData for the template pre-processing.
type PrepData struct {
	heading   string
	repoURL   string
	tagPrefix string
}

func (p *PrepData) field(name string) (string, bool) {
	switch name {
	case "heading":
		return p.heading, true
	case "repo_url":
		return p.repoURL, true
	case "tag_prefix":
		return p.tagPrefix, true
	}
	return "", false
}

func (p *PrepData) Has(name string) bool {
	_, ok := p.field(name)
	return ok
}

func (p *PrepData) GetOne(name string) string {
	val, _ := p.field(name)
	return val
}

func (p *PrepData) GetMore(name string) []string {
	if val, ok := p.field(name); ok {
		return []string{val}
	}
	return nil
}
