package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

const sessionTokenSize = 32

/* GenerateSessionToken creates a cryptographically random session token */
func GenerateSessionToken() string {
	tokenBytes := make([]byte, sessionTokenSize)

	rand.Read(tokenBytes)

	return base64.RawURLEncoding.EncodeToString(tokenBytes)
}

/* HashSessionToken returns the SHA-256 hash of a session token in hexadecimal format */
func HashSessionToken(token string) string {
	hash := sha256.Sum256([]byte(token))

	return hex.EncodeToString(hash[:])
}
