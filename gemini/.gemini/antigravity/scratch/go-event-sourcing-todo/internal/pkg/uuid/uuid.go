package uuid

import (
	"crypto/rand"
	"fmt"
	"io"
)

// NewV4 generates a random RFC 4122 version 4 UUID.
func NewV4() string {
	var uuid [16]byte
	_, err := io.ReadFull(rand.Reader, uuid[:])
	if err != nil {
		panic(fmt.Sprintf("failed to generate random uuid: %v", err))
	}

	// Set version to 4
	uuid[6] = (uuid[6] & 0x0f) | 0x40
	// Set variant to RFC 4122
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4],
		uuid[4:6],
		uuid[6:8],
		uuid[8:10],
		uuid[10:16],
	)
}
