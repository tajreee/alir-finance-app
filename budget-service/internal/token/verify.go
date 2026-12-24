package token

import (
	"context"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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

// Verify checks an access token and returns the ID of its user.
func (k *Keys) Verify(ctx context.Context, token string) (userID string, err error) {
	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(token, &claims,
		func(t *jwt.Token) (any, error) {
			id, _ := t.Header["kid"].(string)
			return k.find(ctx, id)
		},
		// Without this, the token itself could choose how it is checked. An
		// attacker would pick "none".
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithExpirationRequired())
	switch {
	case errors.Is(err, ErrNoKeys):
		return "", err
	case err != nil:
		return "", fmt.Errorf("%w: %w", ErrInvalid, err)
	case uuid.Validate(claims.Subject) != nil:
		return "", fmt.Errorf("%w: the subject is not a user ID", ErrInvalid)
	}
	return claims.Subject, nil
}
