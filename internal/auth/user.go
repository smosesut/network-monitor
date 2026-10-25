package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"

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
)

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

// Retrieves the authentication information for a given username. Returns nil if missing.
func getAuthentication(username string) (*Authentication, error) {
	// TODO: retrieve Authentication from DB
	return nil, errors.New("Missing credentials")
}

// Checks that an authentication instance matches what is expected
func validateAuthentication(password string, expected Authentication) bool {
	actualHash := argon2.IDKey([]byte(password), expected.salt, paramTime, paramMemory, paramThreads, paramKeyLen)
	return subtle.ConstantTimeCompare(expected.hash, actualHash) == 1
}
