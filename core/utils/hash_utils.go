package utils

import (
	"crypto/sha256"
	"fmt"
)

// GenerateHash creates a SHA256 hash of a string and returns it as a hex string.
func GenerateHash(s string) string {
	h := sha256.New()
	h.Write([]byte(s))
	return fmt.Sprintf("%x", h.Sum(nil))
}
