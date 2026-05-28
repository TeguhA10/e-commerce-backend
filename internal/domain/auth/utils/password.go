package utils

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonTime    uint32 = 1
	argonMemory  uint32 = 64 * 1024
	argonThreads uint8  = 4
	argonKeyLen  uint32 = 32
)

func HashPassword(
	password string,
) string {

	salt := make([]byte, 16)

	_, err := rand.Read(salt)

	if err != nil {
		panic(err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argonTime,
		argonMemory,
		argonThreads,
		argonKeyLen,
	)

	b64Salt := base64.RawStdEncoding.EncodeToString(
		salt,
	)

	b64Hash := base64.RawStdEncoding.EncodeToString(
		hash,
	)

	return b64Salt + "." + b64Hash
}

func VerifyPassword(
	password string,
	encoded string,
) bool {

	parts := strings.Split(
		encoded,
		".",
	)

	if len(parts) != 2 {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(
		parts[0],
	)

	if err != nil {
		return false
	}

	hash, err := base64.RawStdEncoding.DecodeString(
		parts[1],
	)

	if err != nil {
		return false
	}

	otherHash := argon2.IDKey(
		[]byte(password),
		salt,
		argonTime,
		argonMemory,
		argonThreads,
		argonKeyLen,
	)

	return subtle.ConstantTimeCompare(
		hash,
		otherHash,
	) == 1
}
