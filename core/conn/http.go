package conn

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
)

// HTTPTimeout bounds one HTTP request, connection and body included.
const HTTPTimeout = 15 * time.Second

var httpClient = &http.Client{Timeout: HTTPTimeout}

// Do makes an HTTP request to the host of the long connection (openapi.yaml):
// path starts with /v1 and query, when not nil, is its query; in, when not nil, is sent as JSON; a successful
// response is decoded into out, when not nil. It runs on its own goroutine;
// done is called on the queue, with *protocol.Error when the server answers
// with one. Do not touch out before done is called.
func (c *Conn) Do(method, path string, query url.Values, in, out any, done func(error)) {
	req, err := c.newRequest(method, path, query, in)
	if err != nil {
		done(err)
		return
	}
	go func() {
		err := roundTrip(req, out)
		c.cfg.Post(func() { done(err) })
	}()
}

func (c *Conn) newRequest(method, path string, query url.Values, in any) (*http.Request, error) {
	u, err := url.Parse(c.cfg.URL)
	if err != nil {
		return nil, err
	}
	u.Scheme = map[string]string{"wss": "https", "ws": "http"}[u.Scheme]
	if u.Scheme == "" {
		return nil, fmt.Errorf("conn: %q is not a ws or wss URL", c.cfg.URL)
	}
	u.Path, u.RawQuery = path, query.Encode()
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		return nil, err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok := c.cfg.Token(); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	req.Header.Set("X-App", c.cfg.App.Platform()+"/"+c.cfg.App.Version())
	return req, nil
}

func roundTrip(req *http.Request, out any) error {
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		e := &protocol.Error{}
		if json.NewDecoder(resp.Body).Decode(e) != nil || e.Code == "" {
			return fmt.Errorf("conn: %s %s: %s", req.Method, req.URL.Path, resp.Status)
		}
		return e
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
