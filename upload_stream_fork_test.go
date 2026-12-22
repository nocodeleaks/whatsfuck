package whatsmeow

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	waBinary "github.com/nocodeleaks/whatsfuck/binary"
	waLog "github.com/nocodeleaks/whatsfuck/util/log"
)

// uploadHeaderRecorder answers every upload with a complete response and keeps
// the headers of each request it saw.
type uploadHeaderRecorder struct {
	mu      sync.Mutex
	headers []http.Header
}

func (r *uploadHeaderRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		_, _ = io.Copy(io.Discard, req.Body)
		_ = req.Body.Close()
	}
	r.mu.Lock()
	r.headers = append(r.headers, req.Header.Clone())
	r.mu.Unlock()
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(`{"url":"https://mmg.test/x","direct_path":"/x"}`)),
		Request:    req,
	}, nil
}

func (r *uploadHeaderRecorder) take(t *testing.T) http.Header {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.headers) != 1 {
		t.Fatalf("%d upload requests, want 1", len(r.headers))
	}
	header := r.headers[0]
	r.headers = nil
	return header
}

// TestStreamUploadSendsTheHeadersOfUpload checks that the streamed upload path
// identifies itself to the media host exactly as the buffered Upload path does,
// with and without a configured User-Agent.
func TestStreamUploadSendsTheHeadersOfUpload(t *testing.T) {
	for _, userAgent := range []string{"", "WhatsApp/2.3000 Test"} {
		name := "default user agent"
		if userAgent != "" {
			name = "configured user agent"
		}
		t.Run(name, func(t *testing.T) {
			recorder := &uploadHeaderRecorder{}
			cli := testUploadClient(&http.Client{Transport: recorder})
			cli.UserAgent = userAgent
			conn := mediaConnWith("auth", MediaConnHost{Hostname: "mmg.test"})
			cli.mediaConnCache = conn
			data := bytes.Repeat([]byte{0x5a}, 4096)

			if _, err := cli.Upload(context.Background(), data, MediaImage); err != nil {
				t.Fatalf("Upload: %v", err)
			}
			buffered := recorder.take(t)

			conns := &fakeMediaConns{conns: []*MediaConn{conn}}
			source := &patternSource{size: int64(len(data)), seed: 31}
			if _, err := cli.uploadStream(context.Background(), source, MediaImage, fastOptions(), conns.get); err != nil {
				t.Fatalf("uploadStream: %v", err)
			}
			streamed := recorder.take(t)

			for _, key := range []string{"Origin", "Referer", "User-Agent"} {
				if got, want := streamed.Values(key), buffered.Values(key); strings.Join(got, "\x00") != strings.Join(want, "\x00") {
					t.Errorf("%s: streamed upload sent %q, Upload sent %q", key, got, want)
				}
			}
			if origin := buffered.Get("Origin"); origin == "" || buffered.Get("Referer") != origin+"/" {
				t.Errorf("Upload sent Origin %q and Referer %q", origin, buffered.Get("Referer"))
			}
			if got := streamed.Get("User-Agent"); got != userAgent {
				t.Errorf("streamed upload sent User-Agent %q, want %q", got, userAgent)
			}
		})
	}
}

// TestParseMediaConnToleratesUnexpectedHostAttributeTypes checks that the
// upload-only host attributes cannot fail a media connection refresh, which
// downloads depend on too.
func TestParseMediaConnToleratesUnexpectedHostAttributeTypes(t *testing.T) {
	node := waBinary.Node{
		Tag:   "media_conn",
		Attrs: waBinary.Attrs{"auth": "token", "ttl": "300", "auth_ttl": "21600", "max_buckets": "12"},
		Content: []waBinary.Node{
			{Tag: "host", Attrs: waBinary.Attrs{"hostname": "mmg.whatsapp.net", "type": int64(1), "fallback_hostname": []byte("nested.test")}},
		},
	}
	mc, err := parseMediaConn(node, waLog.Noop)
	if err != nil {
		t.Fatalf("parseMediaConn: %v", err)
	}
	if len(mc.Hosts) != 1 {
		t.Fatalf("%d hosts, want 1", len(mc.Hosts))
	}
	host := mc.Hosts[0]
	if host.Hostname != "mmg.whatsapp.net" || host.Fallback || host.FallbackHostname != "" {
		t.Fatalf("host %+v", host)
	}
}
