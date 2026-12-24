//go:build solace

package solace

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"finance/budget-service/internal/events"

	"solace.dev/go/messaging"
	"solace.dev/go/messaging/pkg/solace/config"
	"solace.dev/go/messaging/pkg/solace/resource"
)

// These tests check the receiver with the real broker. Run them with
// "dev.ps1 test-solace". They work in a temporary message VPN with the same
// queue as the real one, so real messages are never touched.

const testQueue, deadQueue = "q.budget.ledger-events", "q.budget.ledger-events_dmq"

type broker struct {
	*testing.T
	vpn string
}

func newBroker(t *testing.T) *broker {
	t.Helper()
	if os.Getenv("SOLACE_SEMP_URL") == "" {
		t.Skip("SOLACE_SEMP_URL is not set")
	}
	b := &broker{t, "test-" + strings.ToLower(rand.Text()[:8])}
	b.semp("POST", "config", "", map[string]any{"msgVpnName": b.vpn, "enabled": true, "maxMsgSpoolUsage": 10, "authenticationBasicType": "internal"})
	t.Cleanup(func() {
		b.semp("PATCH", "config", "/"+b.vpn, map[string]any{"enabled": false})
		for _, path := range []string{"/clientUsernames/budget-service", "/clientUsernames/ledger-service", "/queues/" + testQueue, "/queues/" + deadQueue, ""} {
			b.semp("DELETE", "config", "/"+b.vpn+path, nil)
		}
	})
	b.semp("PATCH", "config", "/"+b.vpn+"/aclProfiles/default", map[string]any{"clientConnectDefaultAction": "allow", "publishTopicDefaultAction": "allow"})
	b.semp("PATCH", "config", "/"+b.vpn+"/clientProfiles/default", map[string]any{"allowGuaranteedMsgSendEnabled": true, "allowGuaranteedMsgReceiveEnabled": true})
	for _, user := range []string{"budget-service", "ledger-service"} {
		b.semp("POST", "config", "/"+b.vpn+"/clientUsernames", map[string]any{"clientUsername": user, "password": "only-for-tests", "enabled": true})
	}
	b.semp("POST", "config", "/"+b.vpn+"/queues", map[string]any{"queueName": deadQueue, "ingressEnabled": true, "egressEnabled": true})
	b.semp("POST", "config", "/"+b.vpn+"/queues", map[string]any{"queueName": testQueue, "ingressEnabled": true, "egressEnabled": true,
		"owner": "budget-service", "permission": "no-access", "maxRedeliveryCount": 5, "deadMsgQueue": deadQueue})
	for _, topic := range []string{"finance/ledger/transaction/*/v1", "finance/ledger/category/changed/v1"} {
		b.semp("POST", "config", "/"+b.vpn+"/queues/"+testQueue+"/subscriptions", map[string]any{"subscriptionTopic": topic})
	}
	return b
}

func (b *broker) config(user string) Config {
	return Config{os.Getenv("SOLACE_HOST"), b.vpn, user, "only-for-tests"}
}

// semp calls the broker's management API.
func (b *broker) semp(method, api, path string, body any) map[string]any {
	b.Helper()
	var reader io.Reader // the broker refuses a GET that has a body
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			b.Fatal(err)
		}
		reader = strings.NewReader(string(encoded))
	}
	request, err := http.NewRequest(method, os.Getenv("SOLACE_SEMP_URL")+"/SEMP/v2/"+api+"/msgVpns"+path, reader)
	if err != nil {
		b.Fatal(err)
	}
	request.SetBasicAuth("admin", os.Getenv("SOLACE_ADMIN_PASSWORD"))
	request.Header.Set("Content-Type", "application/json")
	response, err := (&http.Client{Timeout: 20 * time.Second}).Do(request)
	if err != nil {
		b.Fatal(err)
	}
	defer response.Body.Close()
	var result map[string]any
	_ = json.NewDecoder(response.Body).Decode(&result)
	if response.StatusCode != http.StatusOK {
		b.Fatalf("%s %s: %v", method, path, result)
	}
	return result
}

func (b *broker) waiting(queue string) int {
	b.Helper()
	result := b.semp("GET", "monitor", "/"+b.vpn+"/queues/"+queue+"?select=msgs.count", nil)
	return int(result["collections"].(map[string]any)["msgs"].(map[string]any)["count"].(float64))
}

// publish sends events like ledger-service does.
func (b *broker) publish(payloads ...string) {
	b.Helper()
	cfg := b.config("ledger-service")
	service, err := messaging.NewMessagingServiceBuilder().FromConfigurationProvider(config.ServicePropertyMap{
		config.TransportLayerPropertyHost: cfg.Host, config.ServicePropertyVPNName: cfg.VPN,
	}).WithAuthenticationStrategy(config.BasicUserNamePasswordAuthentication(cfg.Username, cfg.Password)).Build()
	if err != nil {
		b.Fatal(err)
	}
	if err := service.Connect(); err != nil {
		b.Fatal(err)
	}
	defer func() { _ = service.Disconnect() }()
	publisher, err := service.CreatePersistentMessagePublisherBuilder().Build()
	if err != nil {
		b.Fatal(err)
	}
	if err := publisher.Start(); err != nil {
		b.Fatal(err)
	}
	defer func() { _ = publisher.Terminate(time.Second) }()
	for _, payload := range payloads {
		message, err := service.MessageBuilder().BuildWithByteArrayPayload([]byte(payload))
		if err != nil {
			b.Fatal(err)
		}
		if err := publisher.PublishAwaitAcknowledgement(message, resource.TopicOf("finance/ledger/category/changed/v1"), 5*time.Second, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func (b *broker) disconnectClients() {
	b.Helper()
	for _, client := range b.semp("GET", "monitor", "/"+b.vpn+"/clients?select=clientName,clientUsername", nil)["data"].([]any) {
		if c := client.(map[string]any); c["clientUsername"] == "budget-service" {
			b.semp("PUT", "action", "/"+b.vpn+"/clients/"+url.PathEscape(c["clientName"].(string))+"/disconnect", map[string]any{})
		}
	}
}

func eventually(t *testing.T, what string, limit time.Duration, ok func() bool) {
	t.Helper()
	for start := time.Now(); !ok(); time.Sleep(200 * time.Millisecond) {
		if time.Since(start) > limit {
			t.Fatalf("after %v still not: %s", limit, what)
		}
	}
}

// memory is a store that remembers names and fails for the name "bug".
type memory struct {
	mu    sync.Mutex
	names []string
}

func (m *memory) SaveCategory(_ context.Context, c events.Category) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.names = append(m.names, c.Name)
	if c.Name == "bug" {
		return errors.New("a bug")
	}
	return nil
}
func (m *memory) SaveTransaction(context.Context, events.Transaction) error { return nil }
func (m *memory) count(name string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(slices.DeleteFunc(slices.Clone(m.names), func(n string) bool { return n != name }))
}

func event(name string) string {
	const id = "8d8f3a52-7a4b-4c64-8f0e-6d0a3b1c2e4f"
	return fmt.Sprintf(`{"eventId":"%s","eventType":"ledger.category.changed.v1","data":{"categoryId":"%s","userId":"%s","version":0,"name":"%s","kind":"EXPENSE","archived":false}}`, id, id, id, name)
}

// start runs the real consumer until the test ends.
func (b *broker) start() *memory {
	store := &memory{}
	ctx, cancel := context.WithCancel(context.Background())
	consumer := &events.Consumer{Store: store, Logger: slog.New(slog.DiscardHandler), Connect: func(ctx context.Context) (events.Receiver, error) {
		receiver, err := Connect(ctx, b.config("budget-service"), testQueue)
		if err != nil {
			return nil, err
		}
		return receiver, nil
	}}
	done := make(chan struct{})
	go func() { consumer.Run(ctx); close(done) }()
	b.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			b.Error("the consumer did not stop")
		}
	})
	return store
}

func TestEventsAreHandledAndRemoved(t *testing.T) {
	b := newBroker(t)
	b.publish(event("waiting")) // before the consumer runs
	store := b.start()
	b.publish(event("live"))
	eventually(t, "both events handled", 20*time.Second, func() bool { return store.count("waiting") == 1 && store.count("live") == 1 })
	eventually(t, "queue empty", 10*time.Second, func() bool { return b.waiting(testQueue) == 0 })
	if n := b.waiting(deadQueue); n != 0 {
		t.Errorf("%d dead messages", n)
	}
}

func TestBadEventsGoToTheDeadMessageQueue(t *testing.T) {
	b := newBroker(t)
	store := b.start()
	b.publish("not json", event("bug"), event("good"))
	eventually(t, "two dead messages", 20*time.Second, func() bool { return b.waiting(deadQueue) == 2 })
	eventually(t, "queue empty", 10*time.Second, func() bool { return b.waiting(testQueue) == 0 })
	// The first attempt and 5 more. The good event is not blocked.
	if bug, good := store.count("bug"), store.count("good"); bug != 6 || good < 1 {
		t.Errorf("bug was tried %d times, want 6; good %d times", bug, good)
	}
}

func TestReadingContinuesAfterALostConnection(t *testing.T) {
	b := newBroker(t)
	store := b.start()
	b.publish(event("first"))
	eventually(t, "first event", 20*time.Second, func() bool { return store.count("first") == 1 })
	b.disconnectClients()
	b.publish(event("second"))
	eventually(t, "second event", 40*time.Second, func() bool { return store.count("second") >= 1 })
	// The broker is gone for longer than the library tries to reconnect.
	b.semp("PATCH", "config", "/"+b.vpn, map[string]any{"enabled": false})
	time.Sleep(15 * time.Second)
	b.semp("PATCH", "config", "/"+b.vpn, map[string]any{"enabled": true})
	b.publish(event("third"))
	eventually(t, "third event", 60*time.Second, func() bool { return store.count("third") >= 1 })
}

func TestConnectReportsWrongPassword(t *testing.T) {
	b := newBroker(t)
	cfg := b.config("budget-service")
	cfg.Password = "wrong-password"
	receiver, err := Connect(t.Context(), cfg, testQueue)
	if err == nil {
		_ = receiver.Close()
		t.Fatal("a wrong password was accepted")
	}
	if strings.Contains(err.Error(), cfg.Password) {
		t.Error("the error message contains the password")
	}
}
