// Пакет auth отвечает только за хеширование паролей.
// Пароль никогда не хранится в открытом виде: сохраняем соль и PBKDF2-хеш.
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

const iterations = 120_000

// Hash возвращает случайную соль и хеш пароля (обе строки в hex).
func Hash(password string) (salt, hash string, err error) {
	s := make([]byte, 16)
	if _, err = rand.Read(s); err != nil {
		return "", "", err
	}
	h, err := pbkdf2.Key(sha256.New, password, s, iterations, 32)
	if err != nil {
		return "", "", err
	}
	return hex.EncodeToString(s), hex.EncodeToString(h), nil
}

// Check сверяет пароль с сохранённым хешем за постоянное время.
func Check(password, saltHex, hashHex string) bool {
	s, err := hex.DecodeString(saltHex)
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(hashHex)
	if err != nil {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, s, iterations, 32)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}
