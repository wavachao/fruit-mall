package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func makeUniquePNG(t *testing.T, seed int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: uint8(seed % 256), G: uint8((seed * 7) % 256), B: uint8((seed * 13) % 256), A: 255})
	img.Set(1, 0, color.RGBA{R: uint8((seed * 3) % 256), G: uint8((seed * 11) % 256), B: uint8((seed * 17) % 256), A: 255})
	img.Set(0, 1, color.RGBA{R: uint8((seed * 5) % 256), G: uint8((seed * 19) % 256), B: uint8((seed * 23) % 256), A: 255})
	img.Set(1, 1, color.RGBA{R: uint8((seed * 29) % 256), G: uint8((seed * 31) % 256), B: uint8((seed * 37) % 256), A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func newMultipartUploadRequest(t *testing.T, token, remoteAddr, xff string, pngBytes []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "review.png")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(pngBytes); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/uploads", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if remoteAddr != "" {
		req.RemoteAddr = remoteAddr
	}
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	return req
}

func TestCustomerUploadSharedNATConcurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upload-nat.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "ops-key", limiter: newAuthLimiter()}).routes()

	const customerCount = 50
	const sharedRemoteAddr = "127.0.0.1:43210"
	const sharedXFF = "203.0.113.42"

	tokens := make([]string, customerCount)
	payloads := make([][]byte, customerCount)
	reqs := make([]*http.Request, customerCount)
	for i := 0; i < customerCount; i++ {
		resp := call[map[string]string](t, h, "", http.MethodPost, "/api/session", map[string]string{"code": "local-demo"}, http.StatusOK)
		tokens[i] = resp["token"]
		payloads[i] = makeUniquePNG(t, i+1)
		reqs[i] = newMultipartUploadRequest(t, tokens[i], sharedRemoteAddr, sharedXFF, payloads[i])
	}

	type uploadOutcome struct {
		idx  int
		code int
		url  string
		body string
		err  error
	}
	outcomes := make([]uploadOutcome, customerCount)

	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < customerCount; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqs[idx])
			out := uploadOutcome{idx: idx, code: rec.Code, body: rec.Body.String()}
			if rec.Code == http.StatusOK {
				var parsed map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
					out.err = fmt.Errorf("unmarshal response: %w", err)
				} else {
					out.url = parsed["url"]
				}
			}
			outcomes[idx] = out
		}(i)
	}
	close(start)
	wg.Wait()

	seenURLs := make(map[string]int, customerCount)
	for _, out := range outcomes {
		if out.err != nil {
			t.Fatalf("customer %d: %v (body=%s)", out.idx, out.err, out.body)
		}
		if out.code != http.StatusOK {
			t.Fatalf("customer %d: expected HTTP 200 under shared NAT, got %d (body=%s)", out.idx, out.code, out.body)
		}
		if !strings.HasPrefix(out.url, "/api/uploads/") {
			t.Fatalf("customer %d: unexpected upload url %q", out.idx, out.url)
		}
		if prev, dup := seenURLs[out.url]; dup {
			t.Fatalf("customer %d and %d received duplicate url %q", prev, out.idx, out.url)
		}
		seenURLs[out.url] = out.idx

		getRec := httptest.NewRecorder()
		h.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, out.url, nil))
		if getRec.Code != http.StatusOK {
			t.Fatalf("customer %d: GET %s expected 200, got %d", out.idx, out.url, getRec.Code)
		}
		if !bytes.Equal(getRec.Body.Bytes(), payloads[out.idx]) {
			t.Fatalf("customer %d: downloaded bytes for %s do not match uploaded PNG", out.idx, out.url)
		}
	}
}

func TestCustomerUploadPerUserRateLimitIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upload-isolation.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "ops-key", limiter: newAuthLimiter()}).routes()

	const sharedRemoteAddr = "127.0.0.1:54321"
	const sharedXFF = "198.51.100.77"

	abusiveTok := call[map[string]string](t, h, "", http.MethodPost, "/api/session", map[string]string{"code": "local-demo"}, http.StatusOK)["token"]
	neighborTok := call[map[string]string](t, h, "", http.MethodPost, "/api/session", map[string]string{"code": "local-demo"}, http.StatusOK)["token"]
	pngBytes := makeUniquePNG(t, 99)

	// Abusive user uploads 30 times -> all succeed.
	for i := 1; i <= 30; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newMultipartUploadRequest(t, abusiveTok, sharedRemoteAddr, sharedXFF, pngBytes))
		if rec.Code != http.StatusOK {
			t.Fatalf("abusive user upload #%d: expected 200, got %d (%s)", i, rec.Code, rec.Body.String())
		}
	}

	// 31st upload (and further attempts) from the same abusive user MUST be rate-limited (429).
	for i := 31; i <= 35; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newMultipartUploadRequest(t, abusiveTok, sharedRemoteAddr, sharedXFF, pngBytes))
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("abusive user upload #%d: expected 429, got %d (%s)", i, rec.Code, rec.Body.String())
		}
	}

	// Legitimate neighbor on the EXACT same source IP MUST succeed immediately.
	neighborRec := httptest.NewRecorder()
	h.ServeHTTP(neighborRec, newMultipartUploadRequest(t, neighborTok, sharedRemoteAddr, sharedXFF, pngBytes))
	if neighborRec.Code != http.StatusOK {
		t.Fatalf("neighbor on shared IP: expected 200, got %d (%s)", neighborRec.Code, neighborRec.Body.String())
	}
	var parsed map[string]string
	if err := json.Unmarshal(neighborRec.Body.Bytes(), &parsed); err != nil || !strings.HasPrefix(parsed["url"], "/api/uploads/") {
		t.Fatalf("neighbor on shared IP: unexpected response %q (err=%v)", neighborRec.Body.String(), err)
	}
}

func TestCustomerUploadAuthAndCatalogOnlyGuards(t *testing.T) {
	pngBytes := makeUniquePNG(t, 7)

	t.Run("unauthenticated_returns_401", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "upload-unauth.json")
		s, err := openStore(path)
		if err != nil {
			t.Fatal(err)
		}
		h := (&api{store: s, demo: true, adminKey: "ops-key", limiter: newAuthLimiter()}).routes()

		// No Authorization header
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newMultipartUploadRequest(t, "", "127.0.0.1:11111", "203.0.113.10", pngBytes))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("no token: expected 401, got %d (%s)", rec.Code, rec.Body.String())
		}

		// Invalid Bearer token
		recInvalid := httptest.NewRecorder()
		h.ServeHTTP(recInvalid, newMultipartUploadRequest(t, "invalid-token", "127.0.0.1:11111", "203.0.113.10", pngBytes))
		if recInvalid.Code != http.StatusUnauthorized {
			t.Fatalf("invalid token: expected 401, got %d (%s)", recInvalid.Code, recInvalid.Body.String())
		}
	})

	t.Run("catalog_only_returns_403", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "upload-catalog-only.json")
		s, err := openStore(path)
		if err != nil {
			t.Fatal(err)
		}
		h := (&api{store: s, demo: true, catalogOnly: true, adminKey: "ops-key", limiter: newAuthLimiter()}).routes()

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newMultipartUploadRequest(t, "", "127.0.0.1:11112", "203.0.113.11", pngBytes))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("catalogOnly upload: expected 403, got %d (%s)", rec.Code, rec.Body.String())
		}
	})
}
