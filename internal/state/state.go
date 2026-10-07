// Package state stores the host side of agentctl: tab layout and the
// conversation behind each ptyd session. The sandbox holds everything else.
package state

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// migrations run in order; the database's user_version counts how many have run.
var migrations = []string{
	`CREATE TABLE tabs (
		sandbox  TEXT NOT NULL,
		session  TEXT NOT NULL,
		kind     TEXT NOT NULL,
		title    TEXT NOT NULL,
		main     INTEGER NOT NULL,
		position INTEGER NOT NULL,
		PRIMARY KEY (sandbox, session)
	);
	CREATE TABLE workspaces (
		sandbox TEXT PRIMARY KEY,
		active  TEXT NOT NULL
	);
	CREATE TABLE settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);
	CREATE TABLE sessions (
		sandbox      TEXT NOT NULL,
		session      TEXT NOT NULL,
		conversation TEXT NOT NULL,
		PRIMARY KEY (sandbox, session)
	);`,
}

type Store struct {
	db *sql.DB
}

// Tab is a tab the app reopens on launch. Session names the ptyd session in its sandbox.
type Tab struct {
	Sandbox string `json:"sandbox"`
	Session string `json:"session"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Main    bool   `json:"main"`
}

type Layout struct {
	Tabs     []Tab             `json:"tabs"`
	Active   map[string]string `json:"active"` // sandbox -> session of its active tab
	Selected string            `json:"selected"`
}

// Path is ~/Library/Application Support/agentctl/state.db on macOS.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "agentctl", "state.db"), nil
}

// Open opens the store, creating it if needed. The app and the CLI can have it open at once.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("state %s: %w", path, err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow(`PRAGMA user_version`).Scan(&n); err != nil {
		return err
	}
	if n > len(migrations) {
		return fmt.Errorf("schema version %d is newer than this build (%d)", n, len(migrations))
	}
	for i := n; i < len(migrations); i++ {
		if _, err := tx.Exec(migrations[i]); err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
	}
	// PRAGMA can't take a bound parameter.
	if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, len(migrations))); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Layout() (Layout, error) {
	l := Layout{Tabs: []Tab{}, Active: map[string]string{}}
	rows, err := s.db.Query(`SELECT sandbox, session, kind, title, main FROM tabs ORDER BY position`)
	if err != nil {
		return l, err
	}
	defer rows.Close()
	for rows.Next() {
		var t Tab
		if err := rows.Scan(&t.Sandbox, &t.Session, &t.Kind, &t.Title, &t.Main); err != nil {
			return l, err
		}
		l.Tabs = append(l.Tabs, t)
	}
	if err := rows.Err(); err != nil {
		return l, err
	}
	rows, err = s.db.Query(`SELECT sandbox, active FROM workspaces`)
	if err != nil {
		return l, err
	}
	defer rows.Close()
	for rows.Next() {
		var sandbox, active string
		if err := rows.Scan(&sandbox, &active); err != nil {
			return l, err
		}
		l.Active[sandbox] = active
	}
	if err := rows.Err(); err != nil {
		return l, err
	}
	err = s.db.QueryRow(`SELECT value FROM settings WHERE key = 'selected'`).Scan(&l.Selected)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return l, err
}

// SaveLayout replaces the stored layout. Tab order is the order of l.Tabs.
func (s *Store) SaveLayout(l Layout) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{`DELETE FROM tabs`, `DELETE FROM workspaces`} {
		if _, err := tx.Exec(q); err != nil {
			return err
		}
	}
	for i, t := range l.Tabs {
		if _, err := tx.Exec(`INSERT INTO tabs (sandbox, session, kind, title, main, position) VALUES (?, ?, ?, ?, ?, ?)`,
			t.Sandbox, t.Session, t.Kind, t.Title, t.Main, i); err != nil {
			return err
		}
	}
	for sandbox, active := range l.Active {
		if _, err := tx.Exec(`INSERT INTO workspaces (sandbox, active) VALUES (?, ?)`, sandbox, active); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO settings (key, value) VALUES ('selected', ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, l.Selected); err != nil {
		return err
	}
	return tx.Commit()
}

// Conversation returns the agent conversation ID for a session, making one
// the first time it's asked so the agent can be started with it.
func (s *Store) Conversation(sandbox, session string) (string, error) {
	id := newUUID()
	if _, err := s.db.Exec(`INSERT INTO sessions (sandbox, session, conversation) VALUES (?, ?, ?)
		ON CONFLICT DO NOTHING`, sandbox, session, id); err != nil {
		return "", err
	}
	err := s.db.QueryRow(`SELECT conversation FROM sessions WHERE sandbox = ? AND session = ?`, sandbox, session).Scan(&id)
	return id, err
}

func (s *Store) ForgetSession(sandbox, session string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE sandbox = ? AND session = ?`, sandbox, session)
	return err
}

// ForgetSandbox drops everything stored for a removed sandbox.
func (s *Store) ForgetSandbox(sandbox string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"tabs", "workspaces", "sessions"} {
		if _, err := tx.Exec(`DELETE FROM `+table+` WHERE sandbox = ?`, sandbox); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// newUUID returns a random version 4 UUID, the form Claude's --session-id takes.
func newUUID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
