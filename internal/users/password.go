package users

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argon2Time    uint32 = 2
	argon2Memory  uint32 = 19 * 1024
	argon2Threads uint8  = 1
	argon2KeyLen  uint32 = 32
	saltLength           = 16
)

func HashPassword(password string) (string, error) {
	if strings.TrimSpace(password) == "" {
		return "", errors.New("hash password: password cannot be empty")
	}

	salt := make([]byte, saltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("hash password: failed to generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argon2Time,
		argon2Memory,
		argon2Threads,
		argon2KeyLen,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argon2Memory, argon2Time, argon2Threads, encodedSalt, encodedHash), nil
}


func VerifyPassword(originalPassword, encodedHash string) (bool, error) {
    values := strings.Split(encodedHash, "$")
    if len(values) != 6 || values[0] != "" {
        return false, errors.New("verify password: invalid encoded hash")
    }

    if values[1] != "argon2id" || values[2] != "v=19" {
        return false, errors.New("verify password: unsupported algorithm or version")
    }

    params := strings.Split(values[3], ",")
    if len(params) != 3 {
        return false, errors.New("verify password: invalid parameters")
    }

    parseParam := func(param, key string) (int, error) {
        parts := strings.SplitN(param, "=", 2)
        if len(parts) != 2 || parts[0] != key || parts[1] == "" {
            return 0, fmt.Errorf("invalid %s parameter", key)
        }
        return strconv.Atoi(parts[1])
    }

    memory, err := parseParam(params[0], "m")
    if err != nil {
        return false, fmt.Errorf("verify password: %w", err)
    }

    iterations, err := parseParam(params[1], "t")
    if err != nil {
        return false, fmt.Errorf("verify password: %w", err)
    }

    threads, err := parseParam(params[2], "p")
    if err != nil {
        return false, fmt.Errorf("verify password: %w", err)
    }

    if memory != int(argon2Memory) ||
        iterations != int(argon2Time) ||
        threads != int(argon2Threads) {
        return false, errors.New("verify password: unsupported parameters")
    }

    salt, err := base64.RawStdEncoding.DecodeString(values[4])
    if err != nil {
        return false, errors.New("verify password: invalid salt encoding")
    }

    expectedHash, err := base64.RawStdEncoding.DecodeString(values[5])
    if err != nil {
        return false, errors.New("verify password: invalid hash encoding")
    }

    if len(salt) != saltLength || len(expectedHash) != int(argon2KeyLen) {
        return false, errors.New("verify password: invalid salt or hash length")
    }

    actualHash := argon2.IDKey(
        []byte(originalPassword),
        salt,
        uint32(iterations),
        uint32(memory),
        uint8(threads),
        argon2KeyLen,
    )

    return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
