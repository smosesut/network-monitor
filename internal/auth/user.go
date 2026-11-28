package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"network-monitor/internal/storage"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	// crypto parameters, do not change
	paramTime    uint32 = 1
	paramMemory  uint32 = 64 * 1024 // 64MiB
	paramThreads uint8  = 4
	paramKeyLen  uint32 = 32
)

type Role string

const (
	EmptyRole Role = "empty" // ommited role entry, defaults to no priveleges
	UserRole  Role = "user"  // can only observe systems
	AdminRole Role = "admin" // can read/write/modify systems/users
)

func rankRole(role Role) int {
	switch role {
	case AdminRole:
		return 2
	case UserRole:
		return 1
	default:
		return 0
	}
}

func checkRole(have Role, require Role) bool {
	return rankRole(have) >= rankRole(require)
}

// Entered authentication information
type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Stored authentication information
type Authentication struct {
	Username string
	salt     []byte
	hash     []byte
}

// Creates a new instance of authentication information that has NOT yet been validated
func newAuthentication(creds Credentials) Authentication {
	salt := make([]byte, 16)
	rand.Read(salt)

	hash := argon2.IDKey([]byte(creds.Password), salt, paramTime, paramMemory, paramThreads, paramKeyLen)
	return Authentication{
		Username: creds.Username,
		salt:     salt,
		hash:     hash,
	}
}

// Checks that an authentication instance matches what is expected
func validateAuthentication(password string, expected Authentication) bool {
	actualHash := argon2.IDKey([]byte(password), expected.salt, paramTime, paramMemory, paramThreads, paramKeyLen)
	return subtle.ConstantTimeCompare(expected.hash, actualHash) == 1
}

func validateUser(password string, expected storage.User) bool {
	actualHash := argon2.IDKey([]byte(password), expected.Salt, paramTime, paramMemory, paramThreads, paramKeyLen)
	return subtle.ConstantTimeCompare(expected.Hash, actualHash) == 1
}

func BootstrapAdmin(db *sql.DB, username, password string) error {
	auth := newAuthentication(Credentials{
		Username: username,
		Password: password,
	})
	return storage.CreateUser(db, storage.User{
		Username:  username,
		Salt:      auth.salt,
		Hash:      auth.hash,
		Role:      string(AdminRole),
		CreatedAt: time.Now(),
	})
}
