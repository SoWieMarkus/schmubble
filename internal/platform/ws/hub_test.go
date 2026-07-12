package ws

import (
	"testing"
)

// newTestConn builds a Conn without a real socket. trySend and the hub registry
// never touch the underlying websocket, so a nil conn is safe for these tests.
func newTestConn(userID int64) *Conn {
	return newConn(userID, nil, nil)
}

func TestHubPublishDeliversToRecipients(t *testing.T) {
	h := NewHub(nil)
	c := newTestConn(1)
	h.register(c)

	h.Publish([]int64{1}, []byte("hello"))

	select {
	case got := <-c.send:
		if string(got) != "hello" {
			t.Fatalf("got %q, want %q", got, "hello")
		}
	default:
		t.Fatal("expected message to be delivered")
	}
}

func TestHubPublishSkipsUnknownUsers(t *testing.T) {
	h := NewHub(nil)
	c := newTestConn(1)
	h.register(c)

	h.Publish([]int64{2}, []byte("nope"))

	if len(c.send) != 0 {
		t.Fatalf("expected no delivery to non-recipient, got %d queued", len(c.send))
	}
}

func TestHubUnregisterRemovesConnection(t *testing.T) {
	h := NewHub(nil)
	c := newTestConn(1)
	h.register(c)
	if h.ConnectionCount() != 1 {
		t.Fatalf("expected 1 connection, got %d", h.ConnectionCount())
	}
	h.unregister(c)
	if h.ConnectionCount() != 0 {
		t.Fatalf("expected 0 connections after unregister, got %d", h.ConnectionCount())
	}
}

func TestHubTrySendDropsWhenBufferFull(t *testing.T) {
	h := NewHub(nil)
	c := newTestConn(1)
	h.register(c)

	// Fill the buffer beyond capacity; excess messages must be dropped, never block.
	for i := 0; i < sendBuffer+10; i++ {
		h.Publish([]int64{1}, []byte("x"))
	}
	if len(c.send) != sendBuffer {
		t.Fatalf("expected buffer capped at %d, got %d", sendBuffer, len(c.send))
	}
}
