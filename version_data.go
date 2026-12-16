package main

// VersionData implements template.TemplateData for the version heading.
type VersionData struct {
	product     string
	prevVersion string
	version     string
	date        string
}

func (v *VersionData) field(name string) (string, bool) {
	switch name {
	case "product":
		return v.product, true
	case "prev_version":
		return v.prevVersion, true
	case "version":
		return v.version, true
	case "date":
		return v.date, true
	}
	return "", false
}

func (v *VersionData) Has(name string) bool {
	_, ok := v.field(name)
	return ok
}

func (v *VersionData) GetOne(name string) string {
	val, _ := v.field(name)
	return val
}

func (v *VersionData) GetMore(name string) []string {
	if val, ok := v.field(name); ok {
		return []string{val}
	}
	return nil
}
