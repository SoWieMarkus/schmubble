// Package content derives ids from content. An id names exactly one content:
// when the content changes, its id changes too. Dictionaries, language files
// and level positions are identified this way, so clients and the server can
// tell whether they talk about the same data.
package content

import (
	"crypto/sha256"
	"encoding/hex"
)

// IDLength is the number of hex digits of an id (64 bits of SHA-256).
const IDLength = 16

// ID returns the id of data: the first IDLength hex digits of its SHA-256.
func ID(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:IDLength]
}

// IDOf returns the id of the concatenation of parts, each part terminated by
// a zero byte, so moving text from one part to the next changes the id.
func IDOf(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:IDLength]
}
