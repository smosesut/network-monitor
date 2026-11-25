package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	jwtIssuer   = "network-monitor" // TODO: better name
	jwtDuration = time.Hour         // TODO: configure // Intentionally short; we have renewal
)

var (
	jwtSecretKey     []byte = nil
	jwtSigningMethod        = jwt.SigningMethodHS256 // TODO: best method??
)

// JSON Web Token (JWT) claims used to validate a user and what permissions they may have
type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func InitJWT(secret string) {
	jwtSecretKey = []byte(secret)
}

func newClaims(username string, role Role) Claims {
	return Claims{
		Username: username,
		Role:     string(role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    jwtIssuer,
		},
	}
}

func generateToken(claims Claims) (string, error) {
	token := jwt.NewWithClaims(jwtSigningMethod, claims) // TODO: which algo??
	if jwtSecretKey == nil {
		return "", errors.New("JWT secret is not set")
	}
	return token.SignedString(jwtSecretKey)
}

func validateToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwtSigningMethod {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Method.Alg())
		}
		if jwtSecretKey == nil {
			return nil, errors.New("JWT secret is not set")
		}
		return jwtSecretKey, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	} else {
		return nil, errors.New("invalid token claims")
	}
}
