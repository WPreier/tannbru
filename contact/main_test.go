// Copyright 2026 Ing. Wolfgang Preier
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOriginOK(t *testing.T) {
	cfg := Config{AllowedOrigins: []string{"https://example.at"}}
	cases := []struct {
		origin, referer string
		want            bool
	}{
		{origin: "https://example.at", want: true},
		{origin: "https://evil.example", want: false},
		{referer: "https://example.at/kontakt", want: true},
		{referer: "https://example.at?x=1", want: true},
		{referer: "https://example.at.evil/x", want: false},
		{want: false},
	}
	for _, tc := range cases {
		r := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		if tc.referer != "" {
			r.Header.Set("Referer", tc.referer)
		}
		if got := originOK(cfg, r); got != tc.want {
			t.Fatalf("origin %q referer %q: got %v want %v", tc.origin, tc.referer, got, tc.want)
		}
	}
	open := Config{}
	if !originOK(open, httptest.NewRequest(http.MethodPost, "/api/contact", nil)) {
		t.Fatal("empty allow list must allow")
	}
}

func TestValidateEmail(t *testing.T) {
	base := contactRequest{Name: "Max", Message: "Hallo", Altcha: "x"}
	base.Email = "max@example.at"
	email, err := validateFields(Config{}, base)
	if err != nil || email != "max@example.at" {
		t.Fatalf("bare address: %q %v", email, err)
	}
	base.Email = "Max <max@example.at>"
	if _, err := validateFields(Config{}, base); err == nil || err.Error() != "invalid_email" {
		t.Fatalf("display name: %v", err)
	}
}

func TestAltchaExpires(t *testing.T) {
	cfg := Config{AltchaSecret: "0123456789abcdef", AltchaMaxNumber: 10, AltchaExpiresSecs: 600}
	ch, err := newAltchaChallenge(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ch.Salt, "expires=") {
		t.Fatalf("salt %q", ch.Salt)
	}
}

func TestRateLimitBothStages(t *testing.T) {
	window := newIPLimiter(RateCfg{RPS: 0, PerIPWindowSeconds: 60, PerIPMax: 2})
	if !window.allow("1.2.3.4") || !window.allow("1.2.3.4") || window.allow("1.2.3.4") {
		t.Fatal("window cap")
	}
	bucket := newIPLimiter(RateCfg{RPS: 0.01, Burst: 1, PerIPWindowSeconds: 60, PerIPMax: 10})
	if !bucket.allow("1.2.3.4") || bucket.allow("1.2.3.4") {
		t.Fatal("token bucket")
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("X-Real-IP", "203.0.113.9")
	if got := clientIP(r, false); got != "127.0.0.1" {
		t.Fatalf("untrusted header: %s", got)
	}
	if got := clientIP(r, true); got != "203.0.113.9" {
		t.Fatalf("trusted header: %s", got)
	}
	r.Header.Set("X-Real-IP", "203.0.113.9, 198.51.100.1")
	if got := clientIP(r, true); got != "127.0.0.1" {
		t.Fatalf("list header must be ignored: %s", got)
	}
	ctx := context.WithValue(r.Context(), ctxProxyClient{}, true)
	r = r.WithContext(ctx)
	r.RemoteAddr = "198.51.100.20:443"
	r.Header.Set("X-Real-IP", "203.0.113.9")
	if got := clientIP(r, true); got != "198.51.100.20" {
		t.Fatalf("proxy protocol wins: %s", got)
	}
}

func TestFormatMailHTMLBreaks(t *testing.T) {
	html := formatMailHTML(Config{SiteName: "example.at"}, contactRequest{
		Name: "Max", Email: "max@example.at", Message: "Zeile 1\nZeile 2",
	})
	if !strings.Contains(html, "Zeile 1<br>\nZeile 2") {
		t.Fatalf("html %s", html)
	}
	if strings.Contains(html, "<script>") {
		t.Fatal("raw markup")
	}
	html = formatMailHTML(Config{SiteName: "example.at"}, contactRequest{
		Name: "Max", Email: "max@example.at", Message: "<script>",
	})
	if strings.Contains(html, "<script>") {
		t.Fatal("unescaped")
	}
}

func TestLimiterPrunesIdle(t *testing.T) {
	l := newIPLimiter(RateCfg{RPS: 0, PerIPWindowSeconds: 1, PerIPMax: 5})
	if !l.allow("9.9.9.9") {
		t.Fatal("allow")
	}
	l.mu.Lock()
	l.m["9.9.9.9"].times[0] = time.Now().Add(-2 * time.Second)
	l.mu.Unlock()
	if !l.allow("8.8.8.8") {
		t.Fatal("second")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.m["9.9.9.9"]; ok {
		t.Fatal("idle ip kept")
	}
}

func TestMConEndpointPolicy(t *testing.T) {
	for _, raw := range []string{"http://example.test", "https://user@example.test", "https://example.test/path", "http://localhost:9000"} {
		if validateMConURL(raw) == nil {
			t.Fatalf("accepted unsafe endpoint: %s", raw)
		}
	}
	for _, raw := range []string{"https://example.test", "http://127.0.0.1:9000"} {
		if err := validateMConURL(raw); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCanonicalV2BindsIdempotency(t *testing.T) {
	a := canonicalV2("client", "POST", "/v1/messages", "123", "nonce", "a", []byte("body"))
	b := canonicalV2("client", "POST", "/v1/messages", "123", "nonce", "b", []byte("body"))
	if a == b || !strings.HasPrefix(a, "mcon-request-v2\nclient\n") {
		t.Fatal("canonical version or idempotency not bound")
	}
}
