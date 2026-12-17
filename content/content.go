// Package content validates the transport bytes of a SealLink content-addressed object.
// Callers establish the expected address and type-specific budget independently.
package content

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
)

const MaxBytes int64 = 4 << 20

var (
	ErrAddress = errors.New("expected 64 lowercase hexadecimal characters")
	ErrBudget  = errors.New("budget outside local range")
	ErrSize    = errors.New("object exceeds budget")
	ErrDigest  = errors.New("content address mismatch")
)

// Address is a signed-form byte address. A payload ID is a different lookup key.
type Address [sha256.Size]byte

// Parse requires canonical lowercase encoding, with no prefix or whitespace.
func Parse(s string) (Address, error) {
	var address Address
	if len(s) != 2*len(address) {
		return Address{}, ErrAddress
	}
	if _, err := hex.Decode(address[:], []byte(s)); err != nil || address.String() != s {
		return Address{}, ErrAddress
	}
	return address, nil
}

func (a Address) String() string { return hex.EncodeToString(a[:]) }

// Check reads at most limit+1 bytes. Never return a partial document on failure.
// A match says nothing about canonical JSON, signature validity or current authority.
func Check(input io.Reader, expected Address, limit int64) ([]byte, error) {
	if limit < 1 || limit > MaxBytes {
		return nil, ErrBudget
	}
	data, err := io.ReadAll(io.LimitReader(input, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrSize
	}
	if sha256.Sum256(data) != expected {
		return nil, ErrDigest
	}
	return data, nil
}
