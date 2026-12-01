package proxy

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
)

const (
	MaxBodyBytes   = 256 * 1024 // 256 KB
	MaxRingEntries = 50
)

type CapturedRequest struct {
	RequestID      string      `json:"request_id"`
	Timestamp      time.Time   `json:"timestamp"`
	Method         string      `json:"method"`
	Path           string      `json:"path"`
	Query          string      `json:"query"`
	Headers        http.Header `json:"headers"` // redacted
	RequestBody    string      `json:"request_body"`
	ResponseStatus int         `json:"response_status"`
	ResponseBody   string      `json:"response_body"`
	DurationMS     int64       `json:"duration_ms"`

	// raw (not exported in JSON) for replay
	rawHeaders http.Header
	rawBody    []byte
}

type RingBuffer struct {
	mu      sync.Mutex
	entries []*CapturedRequest
	max     int
}

func NewRingBuffer(max int) *RingBuffer {
	if max <= 0 {
		max = MaxRingEntries
	}
	return &RingBuffer{max: max}
}

func (rb *RingBuffer) Add(c *CapturedRequest) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	rb.entries = append(rb.entries, c)
	if len(rb.entries) > rb.max {
		// drop oldest
		rb.entries = rb.entries[1:]
	}
}

func (rb *RingBuffer) List(limit int, errorsOnly bool) []*CapturedRequest {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	var out []*CapturedRequest
	// iterate from newest to oldest
	for i := len(rb.entries) - 1; i >= 0 && len(out) < limit; i-- {
		e := rb.entries[i]
		if errorsOnly && e.ResponseStatus >= 200 && e.ResponseStatus < 400 {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (rb *RingBuffer) Get(id string) *CapturedRequest {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	for _, e := range rb.entries {
		if e.RequestID == id {
			return e
		}
	}
	return nil
}

func (rb *RingBuffer) Clear() {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	rb.entries = nil
}

func genID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func readLimited(r io.Reader, limit int64) ([]byte, bool) {
	if r == nil {
		return nil, false
	}
	buf := new(bytes.Buffer)
	n, err := io.CopyN(buf, r, limit+1)
	if err != nil && err != io.EOF {
		// ignore
	}
	truncated := n > limit
	if truncated {
		return buf.Bytes()[:limit], true
	}
	return buf.Bytes(), false
}

type Inspector struct {
	TargetBase string // e.g. http://127.0.0.1:3000
	Ring       *RingBuffer
	OnRequest  func()
	// AuthToken optionally requires a `?token=` query parameter on the
	// incoming request. Empty disables token auth (tunnel was opened without
	// a shared secret).
	AuthToken string
}

func NewInspector(targetPort int) *Inspector {
	// Security: always forward only to loopback (127.0.0.1). Never expose arbitrary hosts.
	return &Inspector{
		TargetBase: "http://127.0.0.1:" + itoa(targetPort),
		Ring:       NewRingBuffer(MaxRingEntries),
	}
}

func (ins *Inspector) Replay(cap *CapturedRequest, overrideBody string) (status int, respHeaders http.Header, respBody string, durationMS int64, err error) {
	start := time.Now()
	target := ins.TargetBase + cap.Path
	if cap.Query != "" {
		target += "?" + cap.Query
	}
	var bodyReader io.Reader
	if overrideBody != "" {
		bodyReader = bytes.NewReader([]byte(overrideBody))
	} else if len(cap.rawBody) > 0 {
		bodyReader = bytes.NewReader(cap.rawBody)
	} else {
		bodyReader = nil
	}
	req, err := http.NewRequest(cap.Method, target, bodyReader)
	if err != nil {
		return 0, nil, "", 0, err
	}
	// set raw headers
	for k, vals := range cap.rawHeaders {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, "", 0, err
	}
	defer resp.Body.Close()
	b, truncated := readLimited(resp.Body, MaxBodyBytes)
	respBodyStr := string(b)
	if truncated {
		respBodyStr += "\n[TRUNCATED]"
	}
	durationMS = time.Since(start).Milliseconds()
	return resp.StatusCode, resp.Header.Clone(), respBodyStr, durationMS, nil
}

func (ins *Inspector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if ins.AuthToken != "" {
		token := r.URL.Query().Get("token")
		if subtle.ConstantTimeCompare([]byte(token), []byte(ins.AuthToken)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}
	// WebSocket upgrade: proxy bidirectionally without buffering.
	if isWebSocket(r) {
		ins.proxyWebSocket(w, r)
		return
	}
	start := time.Now()
	capReq := &CapturedRequest{
		RequestID:  genID(),
		Timestamp:  start,
		Method:     r.Method,
		Path:       r.URL.Path,
		Query:      r.URL.RawQuery,
		rawHeaders: r.Header.Clone(),
	}

	// read and buffer request body (limited)
	var reqBodyBytes []byte
	if r.Body != nil {
		b, truncated := readLimited(r.Body, MaxBodyBytes)
		reqBodyBytes = b
		_ = r.Body.Close()
		if truncated {
			capReq.RequestBody = string(b) + "\n[TRUNCATED]"
		} else {
			capReq.RequestBody = string(b)
		}
		// replace body for forwarding
		r.Body = io.NopCloser(bytes.NewReader(reqBodyBytes))
	}
	capReq.Headers = RedactHeaders(r.Header.Clone())

	// build reverse proxy
	target, err := url.Parse(ins.TargetBase)
	if err != nil {
		http.Error(w, "bad target", http.StatusBadGateway)
		return
	}
	// Preserve the scheme reported by the tunnel in front of us (cloudflared
	// sets this); otherwise derive it from the connection. p2p tunnels serve
	// plain HTTP inside the tailnet, so a hardcoded "https" would be wrong.
	forwardedProto := r.Header.Get("X-Forwarded-Proto")
	if forwardedProto == "" {
		forwardedProto = "http"
		if r.TLS != nil {
			forwardedProto = "https"
		}
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	origDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		origDirector(req)
		req.Host = target.Host
		req.Header.Set("X-Forwarded-Host", r.Host)
		req.Header.Set("X-Forwarded-Proto", forwardedProto)
		// keep original signature headers as-is (they are in req.Header)
	}

	// capture response
	rec := httptest.NewRecorder()
	proxy.ServeHTTP(rec, r)

	// copy response
	for k, v := range rec.Header() {
		for _, vv := range v {
			w.Header().Add(k, vv)
		}
	}
	w.WriteHeader(rec.Code)
	respBody := rec.Body.Bytes()
	if len(respBody) > MaxBodyBytes {
		w.Write(respBody[:MaxBodyBytes])
		w.Write([]byte("\n[TRUNCATED]"))
		capReq.ResponseBody = string(respBody[:MaxBodyBytes]) + "\n[TRUNCATED]"
	} else {
		w.Write(respBody)
		capReq.ResponseBody = string(respBody)
	}
	capReq.ResponseStatus = rec.Code
	capReq.DurationMS = time.Since(start).Milliseconds()
	capReq.rawBody = reqBodyBytes

	ins.Ring.Add(capReq)
	if ins.OnRequest != nil {
		ins.OnRequest()
	}
}

func isWebSocket(r *http.Request) bool {
	return r.Header.Get("Upgrade") != "" &&
		containsToken(r.Header.Get("Connection"), "upgrade") &&
		eqFold(r.Header.Get("Upgrade"), "websocket")
}

func containsToken(s, token string) bool {
	// simple
	return eqFold(s, token) || contains(s, token)
}

func eqFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 32
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 32
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func contains(s, sub string) bool {
	// case-insensitive contains of sub in s
	ls := len(s)
	lsub := len(sub)
	if lsub == 0 {
		return true
	}
	if lsub > ls {
		return false
	}
	for i := 0; i <= ls-lsub; i++ {
		match := true
		for j := 0; j < lsub; j++ {
			a := s[i+j]
			b := sub[j]
			if a >= 'A' && a <= 'Z' {
				a += 32
			}
			if b >= 'A' && b <= 'Z' {
				b += 32
			}
			if a != b {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func (ins *Inspector) proxyWebSocket(w http.ResponseWriter, r *http.Request) {
	target, err := url.Parse(ins.TargetBase)
	if err != nil {
		http.Error(w, "bad target", http.StatusBadGateway)
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	origDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		origDirector(req)
		req.Host = target.Host
	}
	proxy.FlushInterval = -1
	proxy.ServeHTTP(w, r)
}

func itoa(i int) string {
	// simple int to string
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var b [20]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		b[pos] = '-'
	}
	return string(b[pos:])
}
