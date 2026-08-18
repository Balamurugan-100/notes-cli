package config

import (
	"database/sql"
	"fmt"
)

type Config struct {
	db *sql.DB
}

func New(db *sql.DB) *Config {
	return &Config{db: db}
}

func (c *Config) Get(key string) (string, error) {
	var val string
	err := c.db.QueryRow("SELECT value FROM config WHERE key = ?", key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("config key not found: %s", key)
	}
	return val, err
}

func (c *Config) Set(key, value string) error {
	_, err := c.db.Exec(
		"INSERT OR REPLACE INTO config (key, value) VALUES (?, ?)",
		key, value,
	)
	return err
}

func (c *Config) GetAll() (map[string]string, error) {
	rows, err := c.db.Query("SELECT key, value FROM config WHERE key NOT LIKE 'ws:%'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	configs := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		configs[k] = v
	}
	return configs, rows.Err()
}

func (c *Config) Editor() string {
	val, err := c.Get("editor")
	if err != nil || val == "" {
		return "nvim"
	}
	return val
}
