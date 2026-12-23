package token

import (
	"context"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

// These values are part of the contract in contracts/openapi/user-service.v1.yaml.
const (
	issuer   = "finance-user-service" // who made the token
	audience = "finance-api"          // who it is for
)

var (
	// ErrInvalid means the token is expired, forged or meant for something else.
	ErrInvalid = errors.New("access token is not valid")
	// ErrNoKeys means no token can be checked, because the public keys could
	// not be fetched yet. The token itself may be fine.
	ErrNoKeys = errors.New("the public keys are not available")
)

// Verify returns nil if the access token is valid.
func (k *Keys) Verify(ctx context.Context, token string) error {
	_, err := jwt.ParseWithClaims(token, &jwt.RegisteredClaims{},
		func(t *jwt.Token) (any, error) {
			id, _ := t.Header["kid"].(string)
			return k.find(ctx, id)
		},
		// Without this, the token itself could choose how it is checked. An
		// attacker would pick "none".
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithExpirationRequired())
	if err == nil || errors.Is(err, ErrNoKeys) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrInvalid, err)
}
