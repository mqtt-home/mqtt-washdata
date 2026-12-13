package health

import (
	"testing"
	"time"
)

func TestHeartbeatHealth(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	h := &Heartbeat{maxAge: 3 * time.Minute, now: func() time.Time { return now }}
	h.lastSeen.Store(now.UnixNano())

	if !h.Healthy() {
		t.Fatal("expected healthy right after startup")
	}

	now = now.Add(3 * time.Minute)
	if !h.Healthy() {
		t.Fatal("expected healthy at exactly max age")
	}

	now = now.Add(time.Second)
	if h.Healthy() {
		t.Fatal("expected unhealthy once the heartbeat is older than max age")
	}

	h.seen()
	if !h.Healthy() {
		t.Fatal("expected healthy again after a heartbeat came back")
	}
}
