//go:build solace

package solace

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"finance/user-service/internal/outbox"
)

// These tests check TODO(solace-2) against the real broker. Run them with
// "dev.ps1 test-solace". They remove the messages they publish.

const queue = "q.ledger.user-events"

func testConfig(t *testing.T) Config {
	t.Helper()
	cfg := Config{os.Getenv("SOLACE_HOST"), os.Getenv("SOLACE_VPN"), os.Getenv("SOLACE_USERNAME"), os.Getenv("SOLACE_PASSWORD")}
	if cfg.Host == "" {
		t.Skip("SOLACE_HOST is not set")
	}
	return cfg
}

func connect(t *testing.T) *Publisher {
	t.Helper()
	publisher, err := Connect(t.Context(), testConfig(t))
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() {
		if err := publisher.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return publisher
}

func TestPublishStoresEventInQueue(t *testing.T) {
	publisher := connect(t)
	before := messages(t)
	payload := `{"eventId":"0f8b6c1e-5d0a-4c57-9f5e-0a4a6f1f7c11","test":true}`
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err := publisher.Publish(ctx, outbox.Event{
		ID: "0f8b6c1e-5d0a-4c57-9f5e-0a4a6f1f7c11", Topic: "finance/user/account/registered/v1", Payload: []byte(payload),
	})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}

	// Publish promised that the message is stored, so it must be there now.
	found := 0
	for id, size := range messages(t) {
		if _, old := before[id]; old {
			continue
		}
		found++
		if size < len(payload) {
			t.Errorf("the message holds %d bytes, but the payload has %d", size, len(payload))
		}
		semp(t, http.MethodPut, "action", fmt.Sprintf("/msgs/%d/delete", id), nil)
	}
	if found != 1 {
		t.Errorf("%d new messages in %s, want 1. Is the message persistent?", found, queue)
	}
}

// user-service may not publish ledger events. The broker refuses this only in
// its acknowledgement, so a Publish that does not wait for it misses the error.
func TestPublishReportsRefusal(t *testing.T) {
	publisher := connect(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err := publisher.Publish(ctx, outbox.Event{ID: "x", Topic: "finance/ledger/transaction/created/v1", Payload: []byte(`{}`)})
	if err == nil {
		t.Fatal("the broker refused this event, but Publish returned nil")
	}
	t.Logf("refused as expected: %v", err)
}

func TestConnectReportsWrongPassword(t *testing.T) {
	cfg := testConfig(t)
	cfg.Password = "wrong-password"
	publisher, err := Connect(t.Context(), cfg)
	if err == nil {
		_ = publisher.Close()
		t.Fatal("Connect accepted a wrong password")
	}
	if strings.Contains(err.Error(), "not written yet") {
		t.Fatal(err)
	}
	if strings.Contains(err.Error(), cfg.Password) {
		t.Error("the error message contains the password")
	}
	t.Logf("refused as expected: %v", err)
}

// messages returns the size of each message in the queue by message ID.
func messages(t *testing.T) map[int64]int {
	t.Helper()
	var result struct {
		Data []struct {
			MsgID          int64
			AttachmentSize int
			ContentSize    int
		}
	}
	semp(t, http.MethodGet, "monitor", "/msgs?count=100", &result)
	sizes := map[int64]int{}
	for _, m := range result.Data {
		sizes[m.MsgID] = m.AttachmentSize + m.ContentSize
	}
	return sizes
}

// semp calls the broker's management API for the queue.
func semp(t *testing.T, method, api, path string, target any) {
	t.Helper()
	address := fmt.Sprintf("%s/SEMP/v2/%s/msgVpns/%s/queues/%s%s", os.Getenv("SOLACE_SEMP_URL"), api,
		url.PathEscape(os.Getenv("SOLACE_VPN")), url.PathEscape(queue), path)
	var body io.Reader // the broker refuses a GET that has a body
	if method != http.MethodGet {
		body = strings.NewReader("{}")
	}
	request, err := http.NewRequestWithContext(t.Context(), method, address, body)
	if err != nil {
		t.Fatal(err)
	}
	request.SetBasicAuth("admin", os.Getenv("SOLACE_ADMIN_PASSWORD"))
	request.Header.Set("Content-Type", "application/json")
	response, err := (&http.Client{Timeout: 5 * time.Second}).Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("%s %s: %s", method, path, response.Status)
	}
	if target != nil {
		if err := json.NewDecoder(response.Body).Decode(target); err != nil {
			t.Fatal(err)
		}
	}
}
