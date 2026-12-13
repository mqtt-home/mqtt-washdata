// Package health checks that the MQTT connection really works end to end.
package health

import (
	"sync/atomic"
	"time"

	"github.com/philipparndt/mqtt-gateway/mqtt"
)

const (
	// DefaultInterval is how often a heartbeat is sent through the broker.
	DefaultInterval = time.Minute
	// DefaultMaxAge is how old the last received heartbeat may get. It leaves
	// room for a broker restart without getting the pod killed for it.
	DefaultMaxAge = 3 * time.Minute
)

// Heartbeat publishes a small message to its own topic and watches it come
// back. That exercises both directions of the connection, which the client's
// own connection flag does not: a stalled client keeps reporting "connected"
// (or "reconnecting") while it neither receives nor publishes anything.
type Heartbeat struct {
	topic    string
	interval time.Duration
	maxAge   time.Duration
	lastSeen atomic.Int64 // unix nanoseconds of the last heartbeat received
	now      func() time.Time
}

func NewHeartbeat(topic string, interval, maxAge time.Duration) *Heartbeat {
	h := &Heartbeat{topic: topic, interval: interval, maxAge: maxAge, now: time.Now}
	// Count from startup so that the first heartbeat gets the full grace period.
	h.lastSeen.Store(h.now().UnixNano())
	return h
}

// Start subscribes to the heartbeat topic and begins sending heartbeats.
func (h *Heartbeat) Start() {
	// The callback only stores a timestamp: nothing in a paho message handler
	// may publish or block.
	mqtt.Subscribe(h.topic, func(_ string, _ []byte) { h.seen() })

	go func() {
		ticker := time.NewTicker(h.interval)
		defer ticker.Stop()
		for {
			// Blocks while the broker is unreachable; lastSeen ages meanwhile.
			mqtt.PublishAbsolute(h.topic, h.now().UTC().Format(time.RFC3339), false)
			<-ticker.C
		}
	}()
}

func (h *Heartbeat) seen() {
	h.lastSeen.Store(h.now().UnixNano())
}

// Age is the time since the last heartbeat came back.
func (h *Heartbeat) Age() time.Duration {
	return h.now().Sub(time.Unix(0, h.lastSeen.Load()))
}

// Healthy reports whether a heartbeat came back recently enough.
func (h *Heartbeat) Healthy() bool {
	return h.Age() <= h.maxAge
}
