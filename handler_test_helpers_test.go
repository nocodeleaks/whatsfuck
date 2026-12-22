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

// newRecordingTestClient returns a disconnected client that records the nodes
// it sends and acknowledges stanzas synchronously.
func newRecordingTestClient(t *testing.T) (*Client, *sentNodes) {
	t.Helper()
	cli := newHandlerTestClient(t)
	sent := &sentNodes{}
	cli.testSendHook = sent.hook
	cli.SynchronousAck = true
	return cli, sent
}
