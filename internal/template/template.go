package template

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

type Template struct {
	Name    string
	Content string
}

type TemplateData struct {
	Title     string
	Slug      string
	Date      string
	Workspace string
	Tags      string
}

var BuiltIn = map[string]string{
	"learning": `---
title: "{{.Title}}"
slug: "{{.Slug}}"
created: "{{.Date}}"
tags: [{{.Tags}}]
type: learning
---

# {{.Title}}

## What I learned


## Key takeaways


## References


## Related notes

`,

	"task": `---
title: "{{.Title}}"
slug: "{{.Slug}}"
created: "{{.Date}}"
tags: [{{.Tags}}]
type: work-task
---

# {{.Title}}

## Context
What was the task about?


## What I did


## What went well


## What could be better


## Learnings
- 

## Follow-ups
- [ ] 

`,

	"meeting": `---
title: "{{.Title}}"
slug: "{{.Slug}}"
created: "{{.Date}}"
tags: [{{.Tags}}]
type: meeting
---

# {{.Title}}

**Date:** {{.Date}}
**Attendees:** 


## Agenda


## Discussion


## Action items
- [ ] 

## Decisions made

`,

	"quick": `---
title: "{{.Title}}"
slug: "{{.Slug}}"
created: "{{.Date}}"
tags: [{{.Tags}}]
type: quick
---

# {{.Title}}

`,

	"project": `---
title: "{{.Title}}"
slug: "{{.Slug}}"
created: "{{.Date}}"
tags: [{{.Tags}}]
type: project
---

# {{.Title}}

## Overview


## Goals
- 

## Technical decisions


## Progress
| Date | Update |
|------|--------|
| {{.Date}} | Started |


## Open questions

`,

	"bug": `---
title: "{{.Title}}"
slug: "{{.Slug}}"
created: "{{.Date}}"
tags: [{{.Tags}}]
type: bug
---

# {{.Title}}

## What happened


## Root cause


## Fix


## Prevention
How to avoid this in the future?

`,
}

func List() []string {
	var names []string
	for name := range BuiltIn {
		names = append(names, name)
	}
	return names
}

func Get(name string) (string, error) {
	tmpl, ok := BuiltIn[name]
	if !ok {
		return "", fmt.Errorf("template not found: %s", name)
	}
	return tmpl, nil
}

func Render(name string, data TemplateData) (string, error) {
	tmplStr, ok := BuiltIn[name]
	if !ok {
		return "", fmt.Errorf("template not found: %s", name)
	}

	tmpl, err := template.New(name).Parse(tmplStr)
	if err != nil {
		return "", fmt.Errorf("parsing template: %w", err)
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("executing template: %w", err)
	}

	return buf.String(), nil
}

func RenderToFile(name string, data TemplateData, filePath string) error {
	content, err := Render(name, data)
	if err != nil {
		return err
	}

	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(filePath, []byte(content), 0644)
}

func Now() string {
	return time.Now().Format("2006-01-02T15:04:05-07:00")
}

func DateOnly() string {
	return time.Now().Format("2006-01-02")
}
