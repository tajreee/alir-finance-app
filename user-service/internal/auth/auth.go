// Package auth logs users in and keeps them logged in.
//
// A login gives two tokens. The access token is short-lived and proves who the
// user is to every service. The refresh token lives longer and is only good
// for getting a new access token.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"finance/user-service/internal/users"
)

// SessionLifetime is how long someone stays logged in without a new login.
const SessionLifetime = 30 * 24 * time.Hour

var (
	// ErrInvalidCredentials does not say whether the email or the password was
	// wrong, so nobody can find out which addresses are registered.
	ErrInvalidCredentials = errors.New("wrong email or password")
	// ErrInvalidSession means the refresh token is unknown, expired or revoked.
	ErrInvalidSession = errors.New("session is not valid")
	// ErrTokenReused is an ErrInvalidSession: a refresh token was used twice,
	// so someone may have stolen it. The whole session is revoked.
	ErrTokenReused = fmt.Errorf("refresh token was used twice: %w", ErrInvalidSession)
	// ErrUserNotFound is returned by a Store for an unknown email address.
	ErrUserNotFound = errors.New("user not found")
)

// Store keeps the sessions. It only ever sees hashes of refresh tokens.
type Store interface {
	// Credentials returns the user ID and password hash, or ErrUserNotFound.
	Credentials(ctx context.Context, email string) (userID, passwordHash string, err error)
	CreateSession(ctx context.Context, userID string, tokenHash []byte, expiresAt time.Time) error
	// RotateToken replaces a refresh token by a new one. It returns
	// ErrInvalidSession or ErrTokenReused if the old one may not be used.
	RotateToken(ctx context.Context, oldHash, newHash []byte) (userID string, expiresAt time.Time, err error)
	// RevokeSession ends the session of a token. An unknown token is no error.
	RevokeSession(ctx context.Context, tokenHash []byte) error
}

// Passwords hashes and checks passwords.
type Passwords interface {
	Hash(ctx context.Context, password string) (string, error)
	Verify(ctx context.Context, password, hash string) (bool, error)
}

// Tokens is the result of a login or a refresh.
type Tokens struct {
	Access           string
	AccessExpiresIn  time.Duration
	Refresh          string
	RefreshExpiresAt time.Time
}

// Service carries out logins, refreshes and logouts.
type Service struct {
	store     Store
	passwords Passwords
	signer    *Signer
	dummyHash string
	now       func() time.Time
}

// NewService returns a Service.
func NewService(ctx context.Context, store Store, passwords Passwords, signer *Signer) (*Service, error) {
	dummy, err := passwords.Hash(ctx, rand.Text())
	if err != nil {
		return nil, fmt.Errorf("prepare password check: %w", err)
	}
	return &Service{store, passwords, signer, dummy, time.Now}, nil
}

// Login checks the password and starts a session.
func (s *Service) Login(ctx context.Context, email, password string) (Tokens, error) {
	userID, hash, err := s.store.Credentials(ctx, users.NormalizeEmail(email))
	unknown := errors.Is(err, ErrUserNotFound)
	if err != nil && !unknown {
		return Tokens{}, fmt.Errorf("find user: %w", err)
	}
	if unknown {
		// Check a password anyway. A faster answer for unknown addresses would
		// reveal which addresses are registered.
		hash = s.dummyHash
	}
	ok, err := s.passwords.Verify(ctx, password, hash)
	if err != nil {
		return Tokens{}, fmt.Errorf("check password: %w", err)
	}
	if !ok || unknown {
		return Tokens{}, ErrInvalidCredentials
	}

	refresh, refreshHash := newRefreshToken()
	expiresAt := s.now().Add(SessionLifetime)
	if err := s.store.CreateSession(ctx, userID, refreshHash, expiresAt); err != nil {
		return Tokens{}, fmt.Errorf("create session: %w", err)
	}
	return s.tokens(userID, refresh, expiresAt)
}

// Refresh exchanges a refresh token for new tokens. The old one stops working.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (Tokens, error) {
	next, nextHash := newRefreshToken()
	userID, expiresAt, err := s.store.RotateToken(ctx, hashToken(refreshToken), nextHash)
	if err != nil {
		return Tokens{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	return s.tokens(userID, next, expiresAt)
}

// Logout ends the session. Access tokens that were already given out keep
// working until they expire, which is why they live only a few minutes.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if err := s.store.RevokeSession(ctx, hashToken(refreshToken)); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

func (s *Service) tokens(userID, refresh string, expiresAt time.Time) (Tokens, error) {
	access, err := s.signer.Sign(userID, s.now())
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{access, AccessLifetime, refresh, expiresAt}, nil
}

// newRefreshToken returns a random token and the hash to store. A fast hash is
// enough here: unlike a password, 128 random bits cannot be guessed.
func newRefreshToken() (token string, hash []byte) {
	token = rand.Text()
	return token, hashToken(token)
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
