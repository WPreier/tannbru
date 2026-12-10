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

# tannbru-contact installieren

Ziel: Binary **`tannbru-contact`** auf einem Linux-Server, Loopback-only, Reverse-Proxy leitet `/api/` hierher.

Quelle: https://github.com/WPreier/tannbru  
Aktuelle Version: Datei [`VERSION`](../VERSION) / Tag `v0.1.0.x`

---

## 0. Voraussetzungen

- Linux, SSH + `sudo`
- Go **1.24+** (zum Bauen) oder fertiges Binary von Build-Maschine
- Laufendes **M-Con** (https://github.com/WPreier/M-Con)
- Reverse-Proxy (SeDat/Nginx/Caddy) für TLS + `/api/`-Routing
- Statische Website mit Formular (siehe [`FRONTEND.md`](FRONTEND.md) und `examples/static-form/`)

---

## 1. Repo klonen

```bash
sudo mkdir -p /opt/tannbru
sudo chown "$USER":"$USER" /opt/tannbru
git clone https://github.com/WPreier/tannbru.git /opt/tannbru
cd /opt/tannbru
git checkout v0.1.0.7
```

---

## 2. Bauen

```bash
cd /opt/tannbru/contact
go mod tidy
go build -ldflags "-X main.Version=$(cat ../VERSION)" -o tannbru-contact .
# oder: ./build.sh
```

Windows (Cross-Compile):

```powershell
cd contact
$env:GOOS="linux"; $env:GOARCH="amd64"
go build -ldflags "-X main.Version=0.1.0.7" -o tannbru-contact .
scp .\tannbru-contact USER@SERVER:/tmp/
```

---

## 3. Systemuser, Binary, Config

```bash
sudo useradd --system --home-dir /nonexistent --shell /usr/sbin/nologin tannbru-contact 2>/dev/null || true
sudo install -d -o root -g tannbru-contact -m 0750 /etc/tannbru-contact
sudo install -m 0755 /opt/tannbru/contact/tannbru-contact /usr/local/bin/tannbru-contact

sudo cp /opt/tannbru/contact/config.example.yaml /etc/tannbru-contact/config.yaml
sudo chown root:tannbru-contact /etc/tannbru-contact/config.yaml
sudo chmod 0640 /etc/tannbru-contact/config.yaml

openssl rand -hex 24   # altcha_secret, mindestens 32 Zeichen
openssl rand -hex 24   # mcon.hmac_secret, anderes Geheimnis, gleich lang in M-Con clients.<key_id>

sudo nano /etc/tannbru-contact/config.yaml
# site_name, from/to, allowed_origins, Secrets setzen
# mcon.base_url: http://127.0.0.1:8687 nur wenn M-Con dort ohne TLS lauscht,
# sonst die https-URL des Listeners.
```

M-Con-Client anlegen: Vorlagen in `deploy/mcon-client.example.yaml` und `deploy/mcon-secrets.example.yaml`.  
Ab tannbru 0.1.0.7 muss M-Con **0.2.7** die Signatur v2 prüfen. Ältere M-Con-Versionen antworten mit 401, das Formular mit `send_failed`.

---

## 4. systemd

```bash
sudo cp /opt/tannbru/deploy/tannbru-contact.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now tannbru-contact
sudo systemctl status tannbru-contact --no-pager
curl -sS http://127.0.0.1:8690/healthz
curl -sS http://127.0.0.1:8690/version
```

Ohne M-Con vorübergehend: in der Unit `Requires=mcon.service` → `Wants=mcon.service`.

---

## 5. Proxy `/api/`

SeDat: `deploy/sedat-snippet.toml`. `[proxy_protocol] outbound = "v2"` ist global. tannbru liest die Browser-Adresse daraus. `trust_real_ip` bleibt `false`.

Nginx oder Caddy, die `X-Real-IP` auf die Browser-Adresse setzen und einen mitgeschickten Wert überschreiben:

```nginx
proxy_set_header X-Real-IP $remote_addr;
```

Dazu in der tannbru-Config `trust_real_ip: true`. Ohne das gilt hinter dem Proxy für alle die Socket-Adresse `127.0.0.1`.

Danach öffentlich prüfen:

```bash
curl -sS https://IHRE-DOMAIN/api/altcha/challenge | head -c 200
```

---

## 6. Update

```bash
cd /opt/tannbru
git fetch --tags && git checkout v0.1.0.x
cd contact
go mod tidy
go build -ldflags "-X main.Version=$(cat ../VERSION)" -o tannbru-contact .
sudo install -m 0755 tannbru-contact /usr/local/bin/tannbru-contact
sudo systemctl restart tannbru-contact
```

Config unter `/etc/tannbru-contact/config.yaml` nicht blind überschreiben.

---

## 7. Sicherheitsreport

```powershell
cd contact
.\security-report.ps1
```

```bash
cd contact
./security-report.sh
```

Bewertung und Migrationspfad: [`SECURITY.md`](SECURITY.md). `govulncheck` einmalig mit `go install golang.org/x/vuln/cmd/govulncheck@latest`.
