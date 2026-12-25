package core

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// AppVersion is this client's version against the server's (API doc §3.7): checked
// once per start, and TooOld again when the server refuses the client as too old.
type AppVersion struct {
	// TooOld: below the server's minimum; an account cannot be used until updated.
	TooOld bool
	// Latest is a newer version than this one, "" when there is none or it is unknown.
	Latest string
	// DownloadURL is where to get the new version, "" when the server gives none.
	DownloadURL string
}

func (v AppVersion) Clone() AppVersion { return v }

// checkVersion asks the server for this platform's versions, with or without an account,
// but not before the user agreed to the agreements. A failure is not told: there is no
// network, and the next return to the foreground asks again until one check has worked.
func (c *Core) checkVersion() {
	if c.p.App == nil || c.versionAsked || !c.account.Agreed() {
		return // App is nil in a test's core without an app
	}
	c.versionAsked = true
	var out protocol.AppVersion
	c.httpDo("GET", "/v1/app/version", url.Values{"platform": {c.p.App.Platform()}}, nil, &out, func(err error) {
		if err != nil {
			c.versionAsked = false
			return
		}
		mine, ok := parseVersion(c.p.App.Version())
		if !ok {
			return
		}
		if out.DownloadURL != nil {
			c.version.DownloadURL = *out.DownloadURL
		}
		if min, ok := parseVersion(out.MinVersion); ok && less(mine, min) {
			c.version.TooOld = true
		}
		if latest, ok := parseVersion(out.LatestVersion); ok && less(mine, latest) {
			c.version.Latest = out.LatestVersion
		}
		publish(c, c.version)
	})
}

// tooOld records that the server refused this client as too old.
func (c *Core) tooOld() {
	c.version.TooOld = true
	publish(c, c.version)
}

// isTooOld says whether a toast's code is the server refusing this client's version: over
// HTTP, in the handshake, or as the close code 4005.
func isTooOld(code string) bool {
	return code == protocol.CodeClientTooOld || code == protocol.CodeUnsupportedVersion || code == strconv.Itoa(protocol.CloseTooOld)
}

// parseVersion reads major.minor.patch; anything after it (a test build's "-test") is ignored.
func parseVersion(s string) (v [3]int, ok bool) {
	n, _ := fmt.Sscanf(s, "%d.%d.%d", &v[0], &v[1], &v[2])
	return v, n == 3
}

func less(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
