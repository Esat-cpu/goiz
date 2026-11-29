package main

import (
	"crypto/rand"
	"encoding/hex"
)

const (
	playerIDBytes  uint8 = 16
	sessionIDBytes uint8 = 16
	adminCodeBytes uint8 = 4
)

// randHex returns a hex-encoded string of n random bytes.
func randHex(n uint8) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
