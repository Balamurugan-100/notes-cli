package core

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Note struct {
	ID          int64
	Title       string
	Slug        string
	Workspace   string
	Tags        string
	FilePath    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Store struct {
	db   *sql.DB
	root string
}

func NewStore(root string) (*Store, error) {
	dbPath := filepath.Join(root, ".notes", "notes.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("creating data dir: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("opening db: %w", err)
	}

	s := &Store{db: db, root: root}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migration: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			slug TEXT NOT NULL,
			workspace TEXT NOT NULL DEFAULT 'default',
			tags TEXT DEFAULT '',
			file_path TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_notes_slug_workspace ON notes(slug, workspace);
		CREATE INDEX IF NOT EXISTS idx_notes_workspace ON notes(workspace);

		CREATE TABLE IF NOT EXISTS config (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);
	`)
	return err
}

func (s *Store) CreateNote(title, workspace, tags string) (*Note, error) {
	note, _, err := s.CreateNoteWithTemplate(title, workspace, tags, "", "")
	return note, err
}

func (s *Store) CreateNoteWithTemplate(title, workspace, tags, templateContent, templateName string) (*Note, bool, error) {
	if IsPeriodicTemplate(templateName) {
		title = PeriodicTitle(templateName)
	}

	slug := Slugify(title)
	if workspace == "" {
		workspace = s.CurrentWorkspace()
	}
	notesDir := filepath.Join(s.root, ".notes", workspace)
	if err := os.MkdirAll(notesDir, 0755); err != nil {
		return nil, false, fmt.Errorf("creating workspace dir: %w", err)
	}

	now := time.Now()
	datePrefix := now.Format("2006-01-02")
	slug = datePrefix + "-" + slug

	if s.NoteExists(slug, workspace) {
		existing, err := s.GetNote(slug)
		if err != nil {
			return nil, false, err
		}
		return existing, true, nil
	}

	filePath := filepath.Join(notesDir, slug+".md")

	var content string
	if templateContent != "" {
		content = RenderTemplate(templateContent, title, slug, tags)
	} else {
		content = fmt.Sprintf("---\ntitle: %s\nslug: %s\ncreated: %s\nupdated: %s\ntags: [%s]\n---\n\n# %s\n",
			title, slug, now.Format(time.RFC3339), now.Format(time.RFC3339), tags, title)
	}

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return nil, false, fmt.Errorf("writing note file: %w", err)
	}

	relPath := filepath.Join(workspace, slug+".md")
	res, err := s.db.Exec(
		"INSERT INTO notes (title, slug, workspace, tags, file_path, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		title, slug, workspace, tags, relPath, now, now,
	)
	if err != nil {
		return nil, false, fmt.Errorf("inserting note: %w", err)
	}

	id, _ := res.LastInsertId()
	return &Note{ID: id, Title: title, Slug: slug, Workspace: workspace, Tags: tags, FilePath: relPath, CreatedAt: now, UpdatedAt: now}, false, nil
}

func (s *Store) GetNote(slug string) (*Note, error) {
	ws := s.CurrentWorkspace()
	row := s.db.QueryRow("SELECT id, title, slug, workspace, tags, file_path, created_at, updated_at FROM notes WHERE slug = ? AND workspace = ?", slug, ws)
	n := &Note{}
	err := row.Scan(&n.ID, &n.Title, &n.Slug, &n.Workspace, &n.Tags, &n.FilePath, &n.CreatedAt, &n.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("note not found: %s", slug)
	}
	return n, err
}

func (s *Store) NoteExists(slug, workspace string) bool {
	if workspace == "" {
		workspace = s.CurrentWorkspace()
	}
	var id int64
	err := s.db.QueryRow("SELECT id FROM notes WHERE slug = ? AND workspace = ?", slug, workspace).Scan(&id)
	return err == nil
}

func (s *Store) ListNotes(workspace string) ([]Note, error) {
	if workspace == "*" {
		rows, err := s.db.Query("SELECT id, title, slug, workspace, tags, file_path, created_at, updated_at FROM notes ORDER BY updated_at DESC")
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var notes []Note
		for rows.Next() {
			var n Note
			if err := rows.Scan(&n.ID, &n.Title, &n.Slug, &n.Workspace, &n.Tags, &n.FilePath, &n.CreatedAt, &n.UpdatedAt); err != nil {
				return nil, err
			}
			notes = append(notes, n)
		}
		return notes, rows.Err()
	}
	if workspace == "" {
		workspace = s.CurrentWorkspace()
	}
	rows, err := s.db.Query("SELECT id, title, slug, workspace, tags, file_path, created_at, updated_at FROM notes WHERE workspace = ? ORDER BY updated_at DESC", workspace)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Slug, &n.Workspace, &n.Tags, &n.FilePath, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

func (s *Store) DeleteNote(slug string) error {
	ws := s.CurrentWorkspace()
	var filePath string
	err := s.db.QueryRow("SELECT file_path FROM notes WHERE slug = ? AND workspace = ?", slug, ws).Scan(&filePath)
	if err == sql.ErrNoRows {
		return fmt.Errorf("note not found: %s", slug)
	}
	if err != nil {
		return err
	}

	fullPath := filepath.Join(s.root, ".notes", filePath)
	os.Remove(fullPath)

	_, err = s.db.Exec("DELETE FROM notes WHERE slug = ? AND workspace = ?", slug, ws)
	return err
}

func (s *Store) SearchNotes(query string) ([]Note, error) {
	ws := s.CurrentWorkspace()
	rows, err := s.db.Query(
		"SELECT id, title, slug, workspace, tags, file_path, created_at, updated_at FROM notes WHERE workspace = ? AND (title LIKE ? OR tags LIKE ?) ORDER BY updated_at DESC",
		ws, "%"+query+"%", "%"+query+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Slug, &n.Workspace, &n.Tags, &n.FilePath, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

func (s *Store) SearchByTag(tag string) ([]Note, error) {
	ws := s.CurrentWorkspace()
	rows, err := s.db.Query(
		"SELECT id, title, slug, workspace, tags, file_path, created_at, updated_at FROM notes WHERE workspace = ? AND tags LIKE ? ORDER BY updated_at DESC",
		ws, "%"+tag+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Slug, &n.Workspace, &n.Tags, &n.FilePath, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

func (s *Store) UpdateNoteMetadata(slug, title, tags string) error {
	ws := s.CurrentWorkspace()
	_, err := s.db.Exec(
		"UPDATE notes SET title = ?, tags = ?, updated_at = ? WHERE slug = ? AND workspace = ?",
		title, tags, time.Now(), slug, ws,
	)
	return err
}

func (s *Store) NoteFilePath(slug string) string {
	n, err := s.GetNote(slug)
	if err != nil {
		return ""
	}
	return filepath.Join(s.root, ".notes", n.FilePath)
}

func (s *Store) AbsPath(relPath string) string {
	return filepath.Join(s.root, ".notes", relPath)
}

func (s *Store) Root() string {
	return s.root
}

func Slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == ' ' {
			return r
		}
		return -1
	}, s)
	s = strings.ReplaceAll(s, " ", "-")
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	s = strings.Trim(s, "-")
	if s == "" {
		s = "untitled"
	}
	return s
}
