package whatsmeow

import (
	"testing"

	"github.com/nocodeleaks/whatsfuck/store"
)

// newHandlerTestClient returns a disconnected client for tests that parse
// nodes and observe the dispatched events without a socket.
func newHandlerTestClient(t *testing.T) *Client {
	t.Helper()
	return NewClient(&store.Device{}, nil)
}
