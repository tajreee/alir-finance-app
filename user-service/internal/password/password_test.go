package password

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	h := NewHasher(2)
	first, err := h.Hash(t.Context(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	second, err := h.Hash(t.Context(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Error("the same password must give different hashes")
	}
	if strings.Contains(first, "correct") || !strings.HasPrefix(first, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("unexpected hash format: %s", first)
	}
	for password, want := range map[string]bool{"correct horse battery": true, "Correct horse battery": false, "": false} {
		got, err := h.Verify(t.Context(), password, first)
		if err != nil || got != want {
			t.Errorf("Verify(%q) = %v, %v; want %v", password, got, err, want)
		}
	}
}

func TestVerifyRejectsDamagedHash(t *testing.T) {
	h := NewHasher(1)
	for _, hash := range []string{"", "plain", "$argon2id$v=19$m=19456,t=0,p=1$AAAA$AAAA", "$argon2id$v=19$m=19456,t=2,p=1$AAAA$"} {
		if ok, err := h.Verify(t.Context(), "anything", hash); ok || err == nil {
			t.Errorf("Verify accepted %q", hash)
		}
	}
}

func TestHashStopsWaitingWhenCancelled(t *testing.T) {
	h := NewHasher(1)
	h.slots <- struct{}{} // someone else is using the only slot
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := h.Hash(ctx, "password"); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
