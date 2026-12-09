package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	PBKDF2Iterations = 100000
	PBKDF2KeyLen     = 32
)

// PBKDF2SHA256 implements RFC 2898 PBKDF2-HMAC-SHA256.
func PBKDF2SHA256(password, salt []byte, iter, keyLen int) []byte {
	prf := func(key, msg []byte) []byte {
		mac := hmac.New(sha256.New, key)
		mac.Write(msg)
		return mac.Sum(nil)
	}
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	dk := make([]byte, 0, numBlocks*hashLen)
	var blockBuf [4]byte
	for block := 1; block <= numBlocks; block++ {
		blockBuf[0] = byte(block >> 24)
		blockBuf[1] = byte(block >> 16)
		blockBuf[2] = byte(block >> 8)
		blockBuf[3] = byte(block)
		msg := make([]byte, len(salt)+4)
		copy(msg, salt)
		copy(msg[len(salt):], blockBuf[:])
		u := prf(password, msg)
		t := slices.Clone(u)
		for i := 1; i < iter; i++ {
			u = prf(password, u)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

// HashPassword generates a salted PBKDF2-HMAC-SHA256 encoded password hash.
func HashPassword(password string) string {
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		panic(err)
	}
	dk := PBKDF2SHA256([]byte(password), salt[:], PBKDF2Iterations, PBKDF2KeyLen)
	return fmt.Sprintf("pbkdf2$sha256$%d$%s$%s", PBKDF2Iterations, hex.EncodeToString(salt[:]), hex.EncodeToString(dk))
}

// VerifyPassword verifies a plaintext password against a PBKDF2 hash in constant time.
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 || parts[0] != "pbkdf2" || parts[1] != "sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[2])
	if err != nil || iter < 10000 || iter > 500000 {
		return false
	}
	salt, err := hex.DecodeString(parts[3])
	if err != nil || len(salt) < 8 {
		return false
	}
	expected, err := hex.DecodeString(parts[4])
	if err != nil || len(expected) == 0 {
		return false
	}
	actual := PBKDF2SHA256([]byte(password), salt, iter, len(expected))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
