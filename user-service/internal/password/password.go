// Package password hashes passwords with Argon2id.
//
// A hash cannot be turned back into the password. Argon2id is deliberately
// slow and memory-hungry, so guessing passwords from a stolen database is
// expensive.
package password

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// The OWASP baseline: 19 MiB of memory, 2 passes, 1 thread.
const (
	memoryKiB = 19 * 1024
	passes    = 2
	threads   = 1
	saltBytes = 16
	keyBytes  = 32
)

// Hasher limits how many hashes are calculated at once, so that a flood of
// requests cannot use up all memory.
type Hasher struct{ slots chan struct{} }

// NewHasher returns a Hasher that calculates at most limit hashes at a time.
func NewHasher(limit int) *Hasher {
	return &Hasher{slots: make(chan struct{}, limit)}
}

// Hash returns the text to store. It contains the settings and a random salt,
// so two users with the same password get different hashes.
func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	salt := make([]byte, saltBytes)
	rand.Read(salt) // never fails: Go stops the program if it cannot get randomness
	key, err := h.derive(ctx, password, salt, passes, memoryKiB, threads, keyBytes)
	if err != nil {
		return "", err
	}
	encode := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memoryKiB, passes, threads, encode(salt), encode(key)), nil
}

// Verify reports whether password matches a hash made by Hash.
func (h *Hasher) Verify(ctx context.Context, password, hash string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errors.New("unsupported password hash")
	}
	var memory, time uint32
	var parallel uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &parallel); err != nil || time == 0 || parallel == 0 {
		return false, errors.New("invalid password hash settings")
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	want, keyErr := base64.RawStdEncoding.DecodeString(parts[5])
	if saltErr != nil || keyErr != nil || len(want) == 0 {
		return false, errors.New("invalid password hash encoding")
	}
	got, err := h.derive(ctx, password, salt, time, memory, parallel, uint32(len(want)))
	if err != nil {
		return false, err
	}
	// Takes the same time wherever the difference is, so timing reveals nothing.
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

func (h *Hasher) derive(ctx context.Context, password string, salt []byte, time, memory uint32, parallel uint8, size uint32) ([]byte, error) {
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	case <-ctx.Done():
		return nil, fmt.Errorf("wait to hash password: %w", ctx.Err())
	}
	return argon2.IDKey([]byte(password), salt, time, memory, parallel, size), nil
}
