package main

// ChangeData implements template.TemplateData for the change heading.
type ChangeData struct {
	title string
}

func (c *ChangeData) field(name string) (string, bool) {
	switch name {
	case "title":
		return c.title, true
	}
	return "", false
}

func (c *ChangeData) Has(name string) bool {
	_, ok := c.field(name)
	return ok
}

func (c *ChangeData) GetOne(name string) string {
	val, _ := c.field(name)
	return val
}

func (c *ChangeData) GetMore(name string) []string {
	if val, ok := c.field(name); ok {
		return []string{val}
	}
	return nil
}
