package whatsmeow

import "net/http"

// setStreamUploadHeaders gives a streamed upload request the Origin, Referer and
// User-Agent that rawUpload sends, so a host sees the same headers on both
// upload paths.
func (cli *Client) setStreamUploadHeaders(req *http.Request) {
	origin := cli.getMediaOrigin()
	req.Header.Set("Origin", origin)
	req.Header.Set("Referer", origin+"/")
	if userAgent := cli.getUserAgent(); userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
}
