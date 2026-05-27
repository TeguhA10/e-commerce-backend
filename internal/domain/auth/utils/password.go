package utils

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"

	"golang.org/x/crypto/argon2"
)

func HashPassword(password string) string {

	salt := make([]byte, 16)

	rand.Read(salt)

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		1,
		64*1024,
		4,
		32,
	)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	return b64Salt + "." + b64Hash
}

func VerifyPassword(password, encoded string) bool {

	parts := split(encoded)

	if len(parts) != 2 {
		return false
	}

	salt, _ := base64.RawStdEncoding.DecodeString(parts[0])

	hash, _ := base64.RawStdEncoding.DecodeString(parts[1])

	otherHash := argon2.IDKey(
		[]byte(password),
		salt,
		1,
		64*1024,
		4,
		32,
	)

	return subtle.ConstantTimeCompare(hash, otherHash) == 1
}

func split(s string) []string {

	var result []string

	current := ""

	for _, char := range s {

		if char == '.' {
			result = append(result, current)
			current = ""
			continue
		}

		current += string(char)
	}

	result = append(result, current)

	return result
}
