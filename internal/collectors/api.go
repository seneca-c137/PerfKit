package collectors

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Fields map[string]any

func Sanitized(u *url.URL) string {
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, RawPath: u.RawPath}).String()
}

func Measure(ctx context.Context, u *url.URL, attempt int) Fields {
	start := time.Now()
	sample := Fields{"attempt": attempt, "measured_at": start.UTC(), "url": Sanitized(u), "outcome": "Transport failure", "status": nil, "redirects": 0}
	var mu sync.Mutex
	events := map[string]time.Time{"start": start}
	mark := func(key string) { mu.Lock(); defer mu.Unlock(); events[key] = time.Now() }
	var remote string
	trace := &httptrace.ClientTrace{
		DNSStart:     func(httptrace.DNSStartInfo) { mark("dns") },
		DNSDone:      func(httptrace.DNSDoneInfo) { mark("resolved") },
		ConnectStart: func(network, addr string) { mark(network + addr) },
		ConnectDone: func(network, addr string, err error) {
			if err == nil {
				mu.Lock()
				events["tcp"] = events[network+addr]
				events["connected"] = time.Now()
				mu.Unlock()
			}
		},
		TLSHandshakeStart: func() { mark("tls") },
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err == nil {
				mark("secure")
			}
		},
		GotConn: func(c httptrace.GotConnInfo) {
			mu.Lock()
			defer mu.Unlock()
			remote, _, _ = net.SplitHostPort(c.Conn.RemoteAddr().String())
			events["ready"] = time.Now()
		},
		WroteRequest: func(w httptrace.WroteRequestInfo) {
			if w.Err == nil {
				mark("sent")
			}
		},
		GotFirstResponseByte: func() { mark("first") },
	}
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: true, DisableCompression: true}
	defer transport.CloseIdleConnections()
	client := http.Client{Transport: transport, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		sample["error"] = "invalid request"
		return sample
	}
	res, err := client.Do(req.WithContext(httptrace.WithClientTrace(req.Context(), trace)))
	if err == nil {
		sample["status"] = res.StatusCode
		sample["http_version"] = strings.TrimPrefix(res.Proto, "HTTP/")
		var size int64
		size, err = io.Copy(io.Discard, res.Body)
		res.Body.Close()
		sample["download_bytes"] = size
		sample["download_speed_bytes_per_sec"] = float64(size) / time.Since(start).Seconds()
		if err == nil {
			switch {
			case res.StatusCode >= 400:
				sample["outcome"] = "HTTP error"
			case res.StatusCode >= 300:
				sample["outcome"] = "Redirect"
			default:
				sample["outcome"] = "Success"
			}
		}
	}
	if err != nil {
		// Avoid persisting the request URL included in transport errors.
		if e, ok := err.(*url.Error); ok {
			err = e.Err
		}
		sample["error"] = err.Error()
	}
	mark("end")
	mu.Lock()
	defer mu.Unlock()
	if remote != "" {
		sample["remote_ip"] = remote
	}
	span := func(a, b string) any {
		x, y := events[a], events[b]
		if x.IsZero() || y.Before(x) {
			return nil
		}
		return float64(y.Sub(x)) / float64(time.Millisecond)
	}
	sample["dns_ms"] = span("dns", "resolved")
	sample["tcp_ms"] = span("tcp", "connected")
	sample["connect_ms"] = span("start", "connected")
	sample["tls_ms"] = span("tls", "secure")
	sample["request_ms"] = span("ready", "sent")
	sample["first_byte_ms"] = span("start", "first")
	sample["server_ms"] = span("sent", "first")
	sample["download_ms"] = span("first", "end")
	sample["total_ms"] = span("start", "end")
	return sample
}
