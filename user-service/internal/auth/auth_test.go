package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type fakeStore struct {
	created, revoked []byte
	expiresAt        time.Time
	oldHash, newHash []byte
	rotateErr        error
}

func (f *fakeStore) Credentials(_ context.Context, email string) (string, string, error) {
	if email != "ana@example.com" {
		return "", "", ErrUserNotFound
	}
	return "user-1", "hash of secret", nil
}
func (f *fakeStore) CreateSession(_ context.Context, _ string, hash []byte, expiresAt time.Time) error {
	f.created, f.expiresAt = hash, expiresAt
	return nil
}
func (f *fakeStore) RotateToken(_ context.Context, oldHash, newHash []byte) (string, time.Time, error) {
	f.oldHash, f.newHash = oldHash, newHash
	return "user-1", f.expiresAt, f.rotateErr
}
func (f *fakeStore) RevokeSession(_ context.Context, hash []byte) error { f.revoked = hash; return nil }

type fakePasswords struct{ checks int }

func (f *fakePasswords) Hash(_ context.Context, p string) (string, error) { return "hash of " + p, nil }
func (f *fakePasswords) Verify(_ context.Context, p, hash string) (bool, error) {
	f.checks++
	return hash == "hash of "+p, nil
}

func pemKey(t *testing.T, bits int) []byte {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

func newTestService(t *testing.T) (*Service, *fakeStore, *fakePasswords) {
	t.Helper()
	signer, err := NewSigner(pemKey(t, 2048))
	if err != nil {
		t.Fatal(err)
	}
	store, passwords := &fakeStore{}, &fakePasswords{}
	service, err := NewService(t.Context(), store, passwords, signer)
	if err != nil {
		t.Fatal(err)
	}
	return service, store, passwords
}

// check verifies a token the way another service does: with only the key set.
func check(t *testing.T, token string, keySet []byte) *jwt.RegisteredClaims {
	t.Helper()
	var set struct{ Keys []map[string]string }
	if err := json.Unmarshal(keySet, &set); err != nil || len(set.Keys) != 1 {
		t.Fatalf("key set = %s, error = %v", keySet, err)
	}
	number := func(name string) *big.Int {
		b, err := base64.RawURLEncoding.DecodeString(set.Keys[0][name])
		if err != nil {
			t.Fatal(err)
		}
		return new(big.Int).SetBytes(b)
	}
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(parsed *jwt.Token) (any, error) {
		if parsed.Header["kid"] != set.Keys[0]["kid"] {
			t.Errorf("kid = %v, want %s", parsed.Header["kid"], set.Keys[0]["kid"])
		}
		return &rsa.PublicKey{N: number("n"), E: int(number("e").Int64())}, nil
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer(Issuer), jwt.WithAudience(Audience), jwt.WithExpirationRequired())
	if err != nil {
		t.Fatal(err)
	}
	return claims
}

func TestLogin(t *testing.T) {
	service, store, _ := newTestService(t)
	tokens, err := service.Login(t.Context(), " Ana@Example.com ", "secret")
	if err != nil {
		t.Fatal(err)
	}
	claims := check(t, tokens.Access, service.signer.KeySet())
	if claims.Subject != "user-1" {
		t.Errorf("subject = %q", claims.Subject)
	}
	if left := time.Until(claims.ExpiresAt.Time); left > 15*time.Minute || left < 14*time.Minute {
		t.Errorf("the access token lives %v, want 15 minutes", left)
	}
	if !bytes.Equal(store.created, hashToken(tokens.Refresh)) || bytes.Contains(store.created, []byte(tokens.Refresh)) {
		t.Error("the store must get the hash of the refresh token")
	}
	if left := time.Until(tokens.RefreshExpiresAt); left < 29*24*time.Hour || !store.expiresAt.Equal(tokens.RefreshExpiresAt) {
		t.Errorf("the session lives %v", left)
	}
}

func TestLoginRefusesWrongCredentials(t *testing.T) {
	for name, email := range map[string]string{"wrong password": "ana@example.com", "unknown email": "budi@example.com"} {
		t.Run(name, func(t *testing.T) {
			service, store, passwords := newTestService(t)
			_, err := service.Login(t.Context(), email, "wrong")
			if err != ErrInvalidCredentials {
				t.Errorf("error = %v, want exactly ErrInvalidCredentials", err)
			}
			if passwords.checks != 1 {
				t.Errorf("%d password checks, want 1 so both cases take equally long", passwords.checks)
			}
			if store.created != nil {
				t.Error("a session was created")
			}
		})
	}
}

func TestRefreshReplacesToken(t *testing.T) {
	service, store, _ := newTestService(t)
	store.expiresAt = time.Now().Add(time.Hour)
	tokens, err := service.Refresh(t.Context(), "old-token")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(store.oldHash, hashToken("old-token")) || !bytes.Equal(store.newHash, hashToken(tokens.Refresh)) {
		t.Error("the store must get the hashes of the old and the new token")
	}
	if !tokens.RefreshExpiresAt.Equal(store.expiresAt) {
		t.Error("a refresh must not make the session longer")
	}
	check(t, tokens.Access, service.signer.KeySet())

	store.rotateErr = ErrTokenReused
	if tokens, err := service.Refresh(t.Context(), "old-token"); !errors.Is(err, ErrInvalidSession) || tokens != (Tokens{}) {
		t.Errorf("tokens = %+v, error = %v", tokens, err)
	}
}

func TestLogoutRevokesSession(t *testing.T) {
	service, store, _ := newTestService(t)
	if err := service.Logout(t.Context(), "token"); err != nil || !bytes.Equal(store.revoked, hashToken("token")) {
		t.Errorf("revoked %x, error = %v", store.revoked, err)
	}
}

func TestSigner(t *testing.T) {
	signer, err := NewSigner(pemKey(t, 2048))
	if err != nil {
		t.Fatal(err)
	}
	var set struct{ Keys []map[string]any }
	if err := json.Unmarshal(signer.KeySet(), &set); err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"d", "p", "q", "dp", "dq", "qi"} {
		if _, found := set.Keys[0][private]; found {
			t.Errorf("the public key set contains the private value %q", private)
		}
	}
	for name, key := range map[string][]byte{"no key": []byte("nonsense"), "short key": pemKey(t, 1024)} {
		if _, err := NewSigner(key); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestVerify(t *testing.T) {
	signer, err := NewSigner(pemKey(t, 2048))
	if err != nil {
		t.Fatal(err)
	}
	other, err := NewSigner(pemKey(t, 2048))
	if err != nil {
		t.Fatal(err)
	}
	claims := func(change func(*jwt.RegisteredClaims)) jwt.RegisteredClaims {
		c := jwt.RegisteredClaims{Issuer: Issuer, Audience: jwt.ClaimStrings{Audience}, Subject: "user-1",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}
		change(&c)
		return c
	}
	same := func(*jwt.RegisteredClaims) {}
	sign := func(method jwt.SigningMethod, key any, c jwt.RegisteredClaims) string {
		token, err := jwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	good, err := signer.Sign("user-1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if id, err := signer.Verify(good); err != nil || id != "user-1" {
		t.Fatalf("user = %q, error = %v", id, err)
	}

	// The classic attack: use the public key, which everyone has, as a shared secret.
	publicKey, err := x509.MarshalPKIXPublicKey(&signer.key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	expired, err := signer.Sign("user-1", time.Now().Add(-AccessLifetime-time.Second))
	if err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{
		"nonsense":        "nonsense",
		"expired":         expired,
		"other key":       sign(jwt.SigningMethodRS256, other.key, claims(same)),
		"no signature":    sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, claims(same)),
		"public key HMAC": sign(jwt.SigningMethodHS256, publicKey, claims(same)),
		"other issuer":    sign(jwt.SigningMethodRS256, signer.key, claims(func(c *jwt.RegisteredClaims) { c.Issuer = "x" })),
		"other audience":  sign(jwt.SigningMethodRS256, signer.key, claims(func(c *jwt.RegisteredClaims) { c.Audience = nil })),
		"never expires":   sign(jwt.SigningMethodRS256, signer.key, claims(func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil })),
	} {
		if id, err := signer.Verify(token); !errors.Is(err, ErrInvalidToken) || id != "" {
			t.Errorf("%s: user = %q, error = %v", name, id, err)
		}
	}
}
