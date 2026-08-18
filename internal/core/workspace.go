package core

import (
	"database/sql"
	"fmt"
)

func (s *Store) CreateWorkspace(name string) error {
	_, err := s.db.Exec(
		"INSERT OR IGNORE INTO config (key, value) VALUES (?, ?)",
		"ws:"+name, name,
	)
	if err != nil {
		return fmt.Errorf("creating workspace: %w", err)
	}
	return nil
}

func (s *Store) UseWorkspace(name string) error {
	_, err := s.db.Exec(
		"INSERT OR REPLACE INTO config (key, value) VALUES (?, ?)",
		"current_workspace", name,
	)
	if err != nil {
		return fmt.Errorf("setting workspace: %w", err)
	}
	return nil
}

func (s *Store) CurrentWorkspace() string {
	var val string
	err := s.db.QueryRow("SELECT value FROM config WHERE key = 'current_workspace'").Scan(&val)
	if err == sql.ErrNoRows {
		return "default"
	}
	if err != nil {
		return "default"
	}
	return val
}

func (s *Store) ListWorkspaces() ([]string, error) {
	rows, err := s.db.Query("SELECT value FROM config WHERE key LIKE 'ws:%'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workspaces []string
	for rows.Next() {
		var val string
		if err := rows.Scan(&val); err != nil {
			return nil, err
		}
		workspaces = append(workspaces, val)
	}

	hasDefault := false
	for _, w := range workspaces {
		if w == "default" {
			hasDefault = true
			break
		}
	}
	if !hasDefault {
		workspaces = append([]string{"default"}, workspaces...)
	}

	return workspaces, rows.Err()
}

func (s *Store) DeleteWorkspace(name string) error {
	if name == "default" {
		return fmt.Errorf("cannot delete default workspace")
	}
	_, err := s.db.Exec("DELETE FROM config WHERE key = ?", "ws:"+name)
	return err
}
