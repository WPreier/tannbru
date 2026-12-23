// Copyright 2026 Ing. Wolfgang Preier
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestSeDatContactRoute(t *testing.T) {
	data, err := os.ReadFile("../deploy/sedat-snippet.toml")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "[[routes.hosts.paths]]")
	if len(parts) != 2 || strings.Contains(parts[0], "[proxy_protocol]") {
		t.Fatal("expected one path and no global protocol override")
	}
	for _, setting := range []string{`prefix = "/api/"`, `upstream = "http://127.0.0.1:8690"`, "strip_prefix = false", `proxy_protocol_outbound = "v2"`} {
		if !strings.Contains("\n"+parts[1]+"\n", "\n"+setting+"\n") {
			t.Errorf("missing active path setting %s", setting)
		}
	}
}

func TestConcurrentMConRouting(t *testing.T) {
	var nonces sync.Map
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var msg struct {
			Subject string
			To      []string
			Reply   string `json:"reply_to"`
		}
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			t.Error(err)
			http.Error(w, "bad JSON", 400)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/v1/messages" || r.Header.Get("X-MCon-Signature-Version") != "2" || r.Header.Get("X-MCon-Key") != msg.Subject || len(msg.To) != 1 || msg.To[0] != msg.Subject+"@example.org" || msg.Reply != msg.Subject+"@example.net" {
			t.Error("wrong route or message association")
		}
		nonce := r.Header.Get("X-MCon-Nonce")
		if _, loaded := nonces.LoadOrStore(nonce, true); loaded || nonce == "" {
			t.Error("missing or duplicate nonce")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"id": msg.Subject})
	}))
	defer server.Close()
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			key := fmt.Sprintf("site%d", i)
			cfg := Config{MCon: MConCfg{BaseURL: server.URL, KeyID: key, HMACSecret: "fixture-only", To: []string{key + "@example.org"}, TimeoutSeconds: 5}}
			id, err := sendMCon(cfg, key, "body", "", key+"@example.net")
			if err != nil || id != key {
				t.Errorf("%s received %q: %v", key, id, err)
			}
		})
	}
	wg.Wait()
}
