package idgen

import (
	"crypto/rand"
	"fmt"
)

// GenerateUUID generates a canonical RFC 4122 version 4 UUID string.
func GenerateUUID() (string, error) {
	uuid := make([]byte, 16)
	n, err := rand.Read(uuid)
	if err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	if n != 16 {
		return "", fmt.Errorf("read random bytes: read %d bytes, expected 16", n)
	}

	// Set version to 4: high 4 bits of byte 6 must be 0100
	uuid[6] = (uuid[6] & 0x0f) | 0x40

	// Set variant to RFC 4122: high 2 bits of byte 8 must be 10
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x",
		uuid[0:4],
		uuid[4:6],
		uuid[6:8],
		uuid[8:10],
		uuid[10:16]), nil
}
