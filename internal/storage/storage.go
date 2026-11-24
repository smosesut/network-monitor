package storage

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// User holds the stored authentication fields for a dashboard user.
// Salt and Hash match the fields expected by internal/auth.Authentication.
type User struct {
	Username  string
	Salt      []byte
	Hash      []byte
	Role      string
	CreatedAt time.Time
}

//go:embed schema.sql
var schema string

var DB *sql.DB

// Opens (or creates) the SQLite database at path and applies the schema
func Open(path string) (*sql.DB, error) {
	// Pragmas in the DSN are applied to every connection in the pool
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("Failed to open database: %v", err)
	}

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("Failed to apply schema: %v", err)
	}
	return db, nil
}

// GetUser returns the stored credentials for username, or an error if not found.
func GetUser(db *sql.DB, username string) (*User, error) {
	row := db.QueryRow(
		`SELECT username, salt, hash, role, created_at FROM users WHERE username = ?`,
		username,
	)
	var u User
	var createdAt int64
	err := row.Scan(&u.Username, &u.Salt, &u.Hash, &u.Role, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("user not found: %s", username)
	}
	if err != nil {
		return nil, fmt.Errorf("GetUser: %w", err)
	}
	u.CreatedAt = time.Unix(createdAt, 0)
	return &u, nil
}

// CreateUser inserts a new user record. Returns an error if the username already exists.
func CreateUser(db *sql.DB, u User) error {
	_, err := db.Exec(
		`INSERT INTO users (username, salt, hash, role, created_at) VALUES (?, ?, ?, ?, ?)`,
		u.Username, u.Salt, u.Hash, u.Role, time.Now().Unix(),
	)
	if err != nil {
		return fmt.Errorf("CreateUser: %w", err)
	}
	return nil
}

// Deletes a user record with the corresponding username. Usernames should be unique as they are used as the User's SQL primary key.
func DeleteUser(db *sql.DB, username string) error {
	_, err := db.Exec(`DELETE FROM users WHERE username = ?`, username)
	if err != nil {
		return fmt.Errorf("DeleteUser: %w", err)
	}
	return nil
}

func CountAdmins(db *sql.DB) (int, error) {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE role="admin"`).Scan(&n); err != nil {
		return 0, fmt.Errorf("CountAdmins: %w", err)
	}
	return n, nil
}
