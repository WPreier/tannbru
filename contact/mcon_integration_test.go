// SPDX-License-Identifier: Apache-2.0
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"

	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Run with MCON_TEST_BINARY pointing to a trusted local M-Con build.
// An isolated working directory, random credentials and a discard-only
// provider keep this test independent of the installed mail service.
func TestMConDiscardIntegration(t *testing.T) {
	binary := os.Getenv("MCON_TEST_BINARY")
	if binary == "" {
		t.Skip("set MCON_TEST_BINARY to run the real M-Con integration")
	}
	binary, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	reserve := func() net.Listener {
		l, e := net.Listen("tcp4", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { l.Close() })
		return l
	}
	public, admin := reserve(), reserve()
	endpoint := "http://" + public.Addr().String()
	secret := func() string {
		var b [32]byte
		if _, err := rand.Read(b[:]); err != nil {
			t.Fatal(err)
		}
		return hex.EncodeToString(b[:])
	}
	key := secret()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("mcon.yaml", fmt.Sprintf(`server:
  public_addr: "%s"
  admin_addr: "%s"
  tls:
    enabled: false
paths:
  data_dir: ./var
  db_file: ./var/mcon.db
  archive_dir: ./var/archive
  tmp_dir: ./var/tmp
  backup_dir: ./var/backups
log:
  syslog:
    enabled: false
spam:
  enabled: false
providers:
  default: sink
  items:
    sink:
      type: discard
      mode: success
clients:
  integration:
    allowed_from: ["sender@example.org"]
    allowed_providers: ["sink"]
    max_recipients: 1
    max_message_bytes: 1048576
    rate_limit:
      rps: 2
      burst: 5
backup:
  enabled: false
test_ui:
  enabled: false
`, public.Addr(), admin.Addr()))
	write("secrets.yaml", fmt.Sprintf("admin:\n  token: %q\nclients:\n  integration:\n    hmac_secret: %q\n", secret(), key))
	cmd := exec.Command(binary, "-config", "mcon.yaml", "-secrets", "secrets.yaml")
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	public.Close()
	admin.Close()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()

	for deadline := time.Now().Add(8 * time.Second); ; {
		if time.Now().After(deadline) {
			t.Fatal("M-Con did not become ready")
		}
		conn, err := net.DialTimeout("tcp", public.Addr().String(), 200*time.Millisecond)
		if err == nil {
			conn.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	cfg := Config{MCon: MConCfg{BaseURL: endpoint, KeyID: "integration", HMACSecret: key, From: "sender@example.org", To: []string{"recipient@example.org"}, Provider: "sink", TimeoutSeconds: 3}}
	id, err := sendMCon(cfg, "Integration check", "Test body", "<p>Test body</p>", "reply@example.org")
	if err != nil || id == "" {
		t.Fatalf("expected a signed message to be accepted: %v", err)
	}
}
