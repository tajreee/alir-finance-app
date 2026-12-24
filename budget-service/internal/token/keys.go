// Package token checks access tokens with the public keys of user-service. A
// public key can check tokens but not create them, so this service needs no
// secret.
package token

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"sync"
	"time"
)

const (
	// refreshEvery is how often the keys are fetched again. A key that
	// user-service has withdrawn stops working after at most this time.
	refreshEvery = 5 * time.Minute
	// retryAfter limits how often a request can cause a fetch. Otherwise,
	// anyone could flood user-service by sending tokens with made-up key IDs.
	retryAfter   = 5 * time.Second
	fetchTimeout = 3 * time.Second
)

// Keys keeps the public keys in memory, so that checking a token needs no
// request to user-service.
type Keys struct {
	url    string
	client *http.Client
	logger *slog.Logger

	mu   sync.RWMutex // guards keys
	keys map[string]*rsa.PublicKey

	fetching  sync.Mutex // one fetch at a time; also guards lastFetch
	lastFetch time.Time
}

// NewKeys returns an empty Keys. It fetches when Run starts or when the first
// token arrives, so this service can start before user-service does.
func NewKeys(url string, logger *slog.Logger) *Keys {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil // user-service is reached directly
	return &Keys{url: url, logger: logger, client: &http.Client{Transport: transport, Timeout: fetchTimeout}}
}

// Run fetches the keys now and then regularly, until ctx is cancelled.
func (k *Keys) Run(ctx context.Context) {
	ticker := time.NewTicker(refreshEvery)
	defer ticker.Stop()
	for {
		k.refresh(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// find returns the key with the given ID. An unknown ID can mean that
// user-service has a new key, so then it fetches the keys again.
func (k *Keys) find(ctx context.Context, id string) (*rsa.PublicKey, error) {
	if key, _ := k.lookup(id); key != nil {
		return key, nil
	}
	k.refresh(context.WithoutCancel(ctx)) // others need the keys too, even if this caller leaves
	key, loaded := k.lookup(id)
	if !loaded {
		return nil, ErrNoKeys
	}
	if key == nil {
		return nil, errors.New("unknown key ID")
	}
	return key, nil
}

func (k *Keys) lookup(id string) (key *rsa.PublicKey, loaded bool) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.keys[id], k.keys != nil
}

// refresh replaces the keys. If that fails the old ones stay in use, so tokens
// can still be checked while user-service is down.
func (k *Keys) refresh(ctx context.Context) {
	k.fetching.Lock()
	defer k.fetching.Unlock()
	if time.Since(k.lastFetch) < retryAfter {
		return
	}
	keys, err := k.fetch(ctx)
	k.lastFetch = time.Now()
	if err != nil {
		if ctx.Err() == nil {
			k.logger.Warn("could not fetch the public keys", "error", err)
		}
		return
	}
	k.mu.Lock()
	k.keys = keys
	k.mu.Unlock()
	k.logger.Info("fetched the public keys", "count", len(keys))
}

func (k *Keys) fetch(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, k.url, nil)
	if err != nil {
		return nil, err
	}
	response, err := k.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", response.StatusCode)
	}
	return parse(io.LimitReader(response.Body, 64<<10)) // 64 KiB
}

// parse reads a JSON Web Key Set (RFC 7517). It skips keys that are not meant
// for checking RS256 signatures.
func parse(r io.Reader) (map[string]*rsa.PublicKey, error) {
	var set struct {
		Keys []struct{ Kty, Use, Alg, Kid, N, E string }
	}
	if err := json.NewDecoder(r).Decode(&set); err != nil {
		return nil, fmt.Errorf("decode key set: %w", err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, entry := range set.Keys {
		if entry.Kty != "RSA" || entry.Use != "sig" || entry.Alg != "RS256" || entry.Kid == "" {
			continue
		}
		n, errN := base64.RawURLEncoding.DecodeString(entry.N)
		e, errE := base64.RawURLEncoding.DecodeString(entry.E)
		modulus, exponent := new(big.Int).SetBytes(n), new(big.Int).SetBytes(e)
		if errN != nil || errE != nil || modulus.BitLen() < 2048 || exponent.BitLen() > 31 || exponent.Int64() < 3 {
			return nil, errors.New("the key set contains an invalid key")
		}
		keys[entry.Kid] = &rsa.PublicKey{N: modulus, E: int(exponent.Int64())}
	}
	if len(keys) == 0 {
		return nil, errors.New("the key set contains no usable key")
	}
	return keys, nil
}
