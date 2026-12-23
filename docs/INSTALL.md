<!--
Copyright 2026 Ing. Wolfgang Preier

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
-->

# Install tannbru-contact

Run the service on Linux behind an HTTPS reverse proxy. Keep the listener on
loopback. Serve the static form separately (see [Frontend](FRONTEND.md) and
examples/static-form). You need SSH, sudo, Go 1.27.5 or later on the build
machine and a running [M-Con](https://github.com/WPreier/M-Con) instance.

## Build a reviewed revision

Set RELEASE_COMMIT to the full reviewed Git commit ID. For an existing checkout,
skip the clone and run git fetch origin instead. Use a clean build directory.

```bash
git clone https://github.com/WPreier/tannbru.git
cd tannbru
git checkout --detach "${RELEASE_COMMIT:?Set the reviewed commit ID}"
test "$(git rev-parse HEAD)" = "$RELEASE_COMMIT" || exit 1
cd contact
go mod verify && go vet ./... && go test ./... && go test -race ./... || exit 1
go build -trimpath -ldflags "-X main.Version=$(tr -d '\r\n' < ../VERSION)" -o tannbru-contact .
```

The race detector requires CGO and a C compiler. Alternatively run the race
suite on Linux and cross-compile from PowerShell in contact for Linux amd64.

```powershell
$env:GOOS="linux"; $env:GOARCH="amd64"
go build -trimpath -ldflags "-X main.Version=$((Get-Content ../VERSION).Trim())" -o tannbru-contact .
scp ./tannbru-contact USER@SERVER:/tmp/
```

## First installation only

Run from contact on the target. For an upgrade, skip to the update section.

```bash
id tannbru-contact >/dev/null 2>&1 || sudo useradd --system --home-dir /nonexistent --shell /usr/sbin/nologin tannbru-contact
sudo install -d -o root -g tannbru-contact -m 0750 /etc/tannbru-contact
sudo install -m 0755 tannbru-contact /usr/local/bin/tannbru-contact
sudo test -e /etc/tannbru-contact/config.yaml || sudo install -o root -g tannbru-contact -m 0640 config.example.yaml /etc/tannbru-contact/config.yaml
sudoedit /etc/tannbru-contact/config.yaml
```

Set site_name, allowed_origins, sender and recipients. Generate independent
ALTCHA and M-Con secrets with two separate runs of openssl rand -hex 24.
Keep secrets out of Git. Match the M-Con key ID and HMAC secret to the client
entry. See ../deploy/mcon-client.example.yaml and ../deploy/mcon-secrets.example.yaml.
Since tannbru 0.1.0.7, M-Con 0.2.7 or later must verify signature v2.
Older versions return 401 and the form reports send_failed. Use HTTP only for
a plain loopback listener such as http://127.0.0.1:8687. Otherwise use HTTPS.

```bash
sudo install -m 0644 ../deploy/tannbru-contact.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now tannbru-contact
sudo systemctl status tannbru-contact --no-pager
```

For temporary operation without M-Con, change Requires=mcon.service to
Wants=mcon.service. Delivery still requires M-Con.

## Routing

Merge [the SeDat example](../deploy/sedat-snippet.toml) into the intended host.
Verify that the installed SeDat supports both path settings before reloading.
Preserve /api/ and enable PROXY v2 only for that path. Keep trust_real_ip false.
Leave the static Seda route and its protocol unchanged.

With a trusted local Nginx or Caddy proxy using plain HTTP instead, enable
trust_real_ip only if the proxy overwrites X-Real-IP with the client address.
For Nginx use `proxy_set_header X-Real-IP $remote_addr;`. Otherwise all clients
may share the loopback address for rate limiting.

## Update and rollback

Rebuild the reviewed revision as above. Preserve the existing configuration.
Check that the backup name is unused before proceeding.

```bash
set -e
bin=/usr/local/bin/tannbru-contact
sudo test ! -e "$bin.previous"
sudo cp -p "$bin" "$bin.previous"
sudo install -m 0755 tannbru-contact "$bin.new"
sudo mv "$bin.new" "$bin"
sudo systemctl restart tannbru-contact
```

After installation or update, set PUBLIC_HOST to the intended hostname and run

```bash
curl -fsS http://127.0.0.1:8690/healthz
curl -fsS http://127.0.0.1:8690/version
curl -fsS "https://${PUBLIC_HOST:?Set the public host}/api/altcha/challenge"
```

Verify the returned version against [VERSION](../VERSION) and check that the
challenge is JSON. Test delivery only with a dedicated test recipient. If the
update fails, restore the previous executable and any changed proxy configuration.

```bash
sudo mv /usr/local/bin/tannbru-contact.previous /usr/local/bin/tannbru-contact
sudo systemctl restart tannbru-contact
```

## Security report

Install govulncheck with `go install golang.org/x/vuln/cmd/govulncheck@latest`.
From contact run ./security-report.sh or .\security-report.ps1.
See [Security](SECURITY.md) for the migration plan.
