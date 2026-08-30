package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Template struct {
	Name     string
	FilePath string
}

func templatesDir(root string) string {
	return filepath.Join(root, "templates")
}

func ListTemplates(root string) ([]Template, error) {
	dir := templatesDir(root)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading templates dir: %w", err)
	}

	var templates []Template
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".md")
		templates = append(templates, Template{
			Name:     name,
			FilePath: filepath.Join(dir, e.Name()),
		})
	}
	return templates, nil
}

func GetTemplate(root, name string) (string, error) {
	path := filepath.Join(templatesDir(root), name+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading template %q: %w", name, err)
	}
	return string(data), nil
}

func RenderTemplate(content string, title, slug, tags string) string {
	now := time.Now()
	replacer := strings.NewReplacer(
		"{{title}}", title,
		"{{slug}}", slug,
		"{{date}}", now.Format("2006-01-02"),
		"{{created}}", now.Format(time.RFC3339),
		"{{tags}}", tags,
	)
	return replacer.Replace(content)
}

var periodicTemplates = map[string]bool{
	"daily":   true,
	"weekly":  true,
	"monthly": true,
}

func IsPeriodicTemplate(name string) bool {
	return periodicTemplates[name]
}

func PeriodicTitle(name string) string {
	now := time.Now()
	switch name {
	case "daily":
		return now.Format("2006-01-02")
	case "weekly":
		_, week := now.ISOWeek()
		return fmt.Sprintf("Week %02d, %d", week, now.Year())
	case "monthly":
		return now.Format("January 2006")
	default:
		return ""
	}
}
