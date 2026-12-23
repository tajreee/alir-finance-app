package auth

import (
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	// AccessLifetime is short, because an access token cannot be revoked.
	AccessLifetime = 15 * time.Minute
	// Issuer says who made the token. Other services check it.
	Issuer = "finance-user-service"
	// Audience says who the token is for. Other services check it.
	Audience = "finance-api"
)

// ErrInvalidToken means an access token is expired, forged or meant for
// something else.
var ErrInvalidToken = errors.New("access token is not valid")

// Signer makes and checks access tokens. Only this service has the private key. Everyone
// else checks tokens with the public key from KeySet, and cannot make them.
type Signer struct {
	key    *rsa.PrivateKey
	keyID  string
	keySet []byte
}

// NewSigner reads an RSA private key in PEM format.
func NewSigner(pem []byte) (*Signer, error) {
	key, err := jwt.ParseRSAPrivateKeyFromPEM(pem)
	if err != nil {
		return nil, errors.New("the token signing key is not an RSA private key in PEM format")
	}
	if key.N.BitLen() < 2048 {
		return nil, errors.New("the token signing key must have at least 2048 bits")
	}
	encode := base64.RawURLEncoding.EncodeToString
	n, e := encode(key.N.Bytes()), encode(big.NewInt(int64(key.E)).Bytes())
	// The standard key ID (RFC 7638): a hash of the public key.
	sum := sha256.Sum256(fmt.Appendf(nil, `{"e":%q,"kty":"RSA","n":%q}`, e, n))
	keyID := encode(sum[:])
	keySet, err := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "use": "sig", "alg": "RS256", "kid": keyID, "n": n, "e": e,
	}}})
	if err != nil {
		return nil, fmt.Errorf("encode public key: %w", err)
	}
	return &Signer{key, keyID, keySet}, nil
}

// KeySet returns the public key as a JSON Web Key Set.
func (s *Signer) KeySet() []byte { return s.keySet }

// Sign makes an access token for a user. It holds only the user ID: anyone who
// has a token can read it, so it must not contain private data.
func (s *Signer) Sign(userID string, now time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.RegisteredClaims{
		Issuer:    Issuer,
		Audience:  jwt.ClaimStrings{Audience},
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(AccessLifetime)),
		ID:        uuid.NewString(),
	})
	token.Header["kid"] = s.keyID
	signed, err := token.SignedString(s.key)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

// Verify checks an access token and returns the ID of its user. Other services
// do the same with the public key from KeySet.
func (s *Signer) Verify(token string) (userID string, err error) {
	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return &s.key.PublicKey, nil },
		// Without this, the token itself could choose how it is checked. An
		// attacker would pick "none".
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(Issuer), jwt.WithAudience(Audience), jwt.WithExpirationRequired())
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	return claims.Subject, nil
}
