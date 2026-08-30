package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/bala/notes/internal/core"
)

var templateCmd = &cobra.Command{
	Use:   "template",
	Short: "manage note templates",
}

var templateListCmd = &cobra.Command{
	Use:   "list",
	Short: "list available templates",
	RunE: func(cmd *cobra.Command, args []string) error {
		templates, err := core.ListTemplates(getRoot())
		if err != nil {
			return err
		}
		if len(templates) == 0 {
			fmt.Println("no templates found. run `notes template init` to create starter templates.")
			return nil
		}
		for _, t := range templates {
			fmt.Println(t.Name)
		}
		return nil
	},
}

var templateShowCmd = &cobra.Command{
	Use:   "show [name]",
	Short: "show template content",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		content, err := core.GetTemplate(getRoot(), args[0])
		if err != nil {
			return err
		}
		fmt.Print(content)
		return nil
	},
}

var templateInitCmd = &cobra.Command{
	Use:   "init",
	Short: "create starter templates",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := filepath.Join(getRoot(), "templates")
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating templates dir: %w", err)
		}

		created := 0
		for name, content := range starterTemplates {
			path := filepath.Join(dir, name+".md")
			if _, err := os.Stat(path); err == nil {
				continue
			}
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				return fmt.Errorf("writing template %s: %w", name, err)
			}
			created++
			fmt.Printf("created: %s\n", name)
		}

		if created == 0 {
			fmt.Println("all templates already exist.")
		}
		return nil
	},
}

var starterTemplates = map[string]string{
	"monthly": `---
title: {{title}}
slug: {{slug}}
created: {{created}}
updated: {{created}}
tags: [monthly]
---

# {{title}}

## Theme

What is the main direction for this month?

-

## Outcomes

What do I want to have accomplished by the end of the month?

- [ ] 
- [ ] 
- [ ] 

## Engineering

What am I learning/building?

- [ ] 

## Health

- [ ] Gym
- [ ] Food
- [ ] Sleep

## Finance

- [ ] 

## Things I Want to Explore

-

## Not This Month

What am I deliberately NOT spending time on?

-

## Month Plan

### Week 1
-

### Week 2
-

### Week 3
-

### Week 4
-

### Extra
-

## End of Month Review

### What did I accomplish?

-

### What did I learn?

-

### What didn't happen?

-

### Why?

-

### What should I change next month?

-
`,
	"weekly": `---
title: {{title}}
slug: {{slug}}
created: {{created}}
updated: {{created}}
tags: [weekly]
---

# {{title}}

## Focus

What matters most this week?

-

## Goals

### Engineering

- [ ] 
- [ ] 

### Health

- [ ] Gym 3x
- [ ] Sleep properly
- [ ] Eat properly

### Personal

- [ ] 

## This Week

What specifically do I want to work on?

- 

## Not This Week

What am I intentionally ignoring?

-

## Plan

### Monday
-

### Tuesday
-

### Wednesday
-

### Thursday
-

### Friday
-

### Saturday
-

### Sunday
-

## End of Week Review

### What did I actually do?

-

### What did I learn?

-

### What went wrong?

-

### What should I change next week?

-
`,
	"daily": `---
title: {{title}}
slug: {{slug}}
created: {{created}}
updated: {{created}}
tags: [daily]
---

# {{title}}

## Today

- [ ] 

## Morning

### Plan

-

### Done

-

### Learned

-

## Work

-

## Notes

-

## Evening Review

### What did I accomplish?

-

### What didn't I do?

-

### Why?

-

### Tomorrow

-
`,
	"learning": `---
title: {{title}}
slug: {{slug}}
created: {{created}}
updated: {{created}}
tags: [learning]
---

# {{title}}

## Question

What am I trying to understand?

-

## What I Already Know

-

## What I Don't Know

-

## Exploration

What did I read, inspect, experiment with, or discover?

-

## Experiments

What did I actually try?

` + "```text\n```" + `

## My Understanding

Explain it in my own words.

*

## Questions Remaining

*

## References

*
`,
	"project": `---
title: {{title}}
slug: {{slug}}
created: {{created}}
updated: {{created}}
tags: [project]
---

# {{title}}

## Problem

What problem am I trying to solve?

-

## Goal

What should exist when I'm done?

-

## Scope

### In

- 

### Out

- 

## Understanding

What do I need to understand before building?

- 

## Decisions

### Decision

**Choice:**

**Why:**

**Alternatives:**

## Plan

- [ ] 
- [ ] 
- [ ] 

## Progress

-

## Problems

-

## What I Learned

-

## Current State

-

## Next Step

-
`,
	"idea": `---
title: {{title}}
slug: {{slug}}
created: {{created}}
updated: {{created}}
tags: [idea]
---

# {{title}}

## Idea

-

## Why?

Why does this seem interesting/useful?

-

## Possible Approach

-

## Questions

-

## Next Step

-
`,
}

func init() {
	templateCmd.AddCommand(templateListCmd)
	templateCmd.AddCommand(templateShowCmd)
	templateCmd.AddCommand(templateInitCmd)
	rootCmd.AddCommand(templateCmd)
}
