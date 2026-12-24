package token

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const userID = "8d8f3a52-7a4b-4c64-8f0e-6d0a3b1c2e4f"

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// userService is a fake that serves a key set and counts how often it is asked.
type userService struct {
	*httptest.Server
	body    atomic.Value // string; empty means that it answers with an error
	fetches atomic.Int32
}

func newUserService(t *testing.T) *userService {
	t.Helper()
	s := &userService{}
	s.body.Store("")
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		s.fetches.Add(1)
		body := s.body.Load().(string)
		if body == "" {
			w.WriteHeader(http.StatusInternalServerError)
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *userService) publish(t *testing.T, id string, key *rsa.PrivateKey) {
	t.Helper()
	encode := base64.RawURLEncoding.EncodeToString
	body, err := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "use": "sig", "alg": "RS256", "kid": id,
		"n": encode(key.N.Bytes()), "e": encode(big.NewInt(int64(key.E)).Bytes()),
	}}})
	if err != nil {
		t.Fatal(err)
	}
	s.body.Store(string(body))
}

func (s *userService) keys() *Keys { return NewKeys(s.URL, slog.New(slog.DiscardHandler)) }

func claims() jwt.RegisteredClaims {
	return jwt.RegisteredClaims{Issuer: "finance-user-service", Audience: jwt.ClaimStrings{"finance-api"}, Subject: userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}
}

func sign(t *testing.T, method jwt.SigningMethod, id string, key any, c jwt.RegisteredClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(method, c)
	token.Header["kid"] = id
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestVerify(t *testing.T) {
	key, other := newKey(t), newKey(t)
	service := newUserService(t)
	service.publish(t, "key-1", key)
	keys := service.keys()

	good := sign(t, jwt.SigningMethodRS256, "key-1", key, claims())
	if id, err := keys.Verify(t.Context(), good); err != nil || id != userID {
		t.Fatalf("user = %q, error = %v", id, err)
	}

	changed := func(change func(*jwt.RegisteredClaims)) string {
		c := claims()
		change(&c)
		return sign(t, jwt.SigningMethodRS256, "key-1", key, c)
	}
	// The classic attack: use the public key, which everyone has, as a shared secret.
	publicKey, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	for name, token := range map[string]string{
		"nonsense":        "nonsense",
		"other key":       sign(t, jwt.SigningMethodRS256, "key-1", other, claims()),
		"unknown key ID":  sign(t, jwt.SigningMethodRS256, "key-2", key, claims()),
		"no signature":    sign(t, jwt.SigningMethodNone, "key-1", jwt.UnsafeAllowNoneSignatureType, claims()),
		"public key HMAC": sign(t, jwt.SigningMethodHS256, "key-1", publicKey, claims()),
		"expired":         changed(func(c *jwt.RegisteredClaims) { c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Second)) }),
		"never expires":   changed(func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil }),
		"not a user ID":   changed(func(c *jwt.RegisteredClaims) { c.Subject = "admin" }),
		"other issuer":    changed(func(c *jwt.RegisteredClaims) { c.Issuer = "x" }),
		"other audience":  changed(func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"x"} }),
	} {
		if _, err := keys.Verify(t.Context(), token); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error = %v, want ErrInvalid", name, err)
		}
	}
	if n := service.fetches.Load(); n != 1 {
		t.Errorf("%d fetches for many tokens, want 1", n)
	}
}

func TestVerifyBeforeKeysAreAvailable(t *testing.T) {
	key, service := newKey(t), newUserService(t)
	keys := service.keys()
	token := sign(t, jwt.SigningMethodRS256, "key-1", key, claims())

	// Not ErrInvalid: that would log the user out although the token is fine.
	if _, err := keys.Verify(t.Context(), token); !errors.Is(err, ErrNoKeys) || errors.Is(err, ErrInvalid) {
		t.Fatalf("error = %v, want ErrNoKeys", err)
	}
	service.publish(t, "key-1", key)
	keys.lastFetch = time.Time{} // as if some time had passed
	if _, err := keys.Verify(t.Context(), token); err != nil {
		t.Errorf("after user-service is back: %v", err)
	}
}

func TestNewKeyIsPickedUpAndOldKeyDropped(t *testing.T) {
	first, second, service := newKey(t), newKey(t), newUserService(t)
	service.publish(t, "key-1", first)
	keys := service.keys()
	oldToken := sign(t, jwt.SigningMethodRS256, "key-1", first, claims())
	if _, err := keys.Verify(t.Context(), oldToken); err != nil {
		t.Fatal(err)
	}

	service.publish(t, "key-2", second)
	keys.lastFetch = time.Time{}
	if _, err := keys.Verify(t.Context(), sign(t, jwt.SigningMethodRS256, "key-2", second, claims())); err != nil {
		t.Errorf("new key: %v", err)
	}
	if _, err := keys.Verify(t.Context(), oldToken); !errors.Is(err, ErrInvalid) {
		t.Errorf("old key: error = %v, want ErrInvalid", err)
	}
}

func TestOldKeysStayWhenAFetchFails(t *testing.T) {
	key, service := newKey(t), newUserService(t)
	service.publish(t, "key-1", key)
	keys := service.keys()
	keys.refresh(t.Context())
	for _, broken := range []string{"", "not json", `{"keys":[]}`, `{"keys":[{"kty":"RSA","use":"sig","alg":"RS256","kid":"x","n":"AQAB","e":"AQAB"}]}`} {
		service.body.Store(broken)
		keys.lastFetch = time.Time{}
		keys.refresh(t.Context())
		if _, err := keys.Verify(t.Context(), sign(t, jwt.SigningMethodRS256, "key-1", key, claims())); err != nil {
			t.Errorf("after the answer %q: %v", broken, err)
		}
	}
	if n := service.fetches.Load(); n != 5 {
		t.Errorf("%d fetches, want 5", n)
	}
}

func TestManyUnknownKeysCauseOneFetch(t *testing.T) {
	key, service := newKey(t), newUserService(t)
	service.publish(t, "key-1", key)
	keys := service.keys()
	forged := sign(t, jwt.SigningMethodRS256, "made-up", key, claims())
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := keys.Verify(t.Context(), forged); !errors.Is(err, ErrInvalid) || strings.Contains(err.Error(), "made-up") {
				t.Errorf("error = %v", err)
			}
		})
	}
	wg.Wait()
	if n := service.fetches.Load(); n != 1 {
		t.Errorf("%d fetches, want 1", n)
	}
}
