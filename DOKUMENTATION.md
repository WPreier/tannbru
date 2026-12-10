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

# Dokumentation – tannbru

Stand: **2026-12-10** · Version: [`VERSION`](VERSION) (`0.1.0.7`)

**Hersteller:** Ing. Wolfgang Preier, Penguin Power Communication, Sportplatzgasse 3, 7441 Pilgersdorf, Österreich · [ppc.at](https://ppc.at) · preier@ppc.at · +43 664 8585826  
**Co-Autor:** Grok 4.7 (SpaceXSI)  
**Lizenz:** [Apache License 2.0](LICENSE) · Copyright 2026 Ing. Wolfgang Preier · [`NOTICE`](NOTICE)  
**Sicherheit:** [`docs/SECURITY.md`](docs/SECURITY.md)  
**Install:** [`docs/INSTALL.md`](docs/INSTALL.md)  
**API:** [`docs/API.md`](docs/API.md)  
**Frontend:** [`docs/FRONTEND.md`](docs/FRONTEND.md)

---

## 1. Zweck

`tannbru-contact` ist die **sichere Schnittstelle** zwischen:

1. einer **statischen HTML-Seite** (Formular),
2. **ALTCHA** (self-hosted Proof-of-Work Captcha),
3. **M-Con** (HMAC-signierter Mailversand).

Das HMAC-Secret von M-Con darf nie im Browser liegen – deshalb signiert nur der Server-Dienst.

Referenz-Implementierung in PPCWeb (`server/contact-bridge`); tannbru ist die **wiederverwendbare** Variante für andere Sites.

---

## 2. Lokal ↔ GitHub

| | |
|---|---|
| Lokaler Pfad | `…\Meine Ablage\tannbru` |
| Remote | `origin` → https://github.com/WPreier/tannbru.git |
| Branch | `main` |
| Schema | `0.1.0.<Patch>` |

```powershell
git remote -v
git status -sb
Get-Content VERSION
```

---

## 3. Versionierung / Release-Checkliste

1. Änderungen vornehmen  
2. `VERSION` erhöhen (z. B. `0.1.0.1` → `0.1.0.2`)  
3. `CHANGELOG.md` oben ergänzen  
4. Doku-Stand/Beispiele anpassen falls nötig  
5. ZIP-Backup außerhalb des Repos (optional, empfohlen)  
6. Commit, Tag `v0.1.0.x`, Push  

---

## 4. Konfiguration (Wichtigstes)

Datei: `/etc/tannbru-contact/config.yaml` (siehe `contact/config.example.yaml`)

| Schlüssel | Bedeutung |
|---|---|
| `listen` | nur Loopback, Default `127.0.0.1:8690` |
| `site_name` | Text in Mail-Body |
| `subject_prefix` | Betreff-Prefix |
| `altcha_secret` | ALTCHA HMAC, mindestens 32 Zeichen, anderes Geheimnis als `mcon.hmac_secret` |
| `mcon.*` | Base-URL nur `https` oder literales Loopback-`http` (`127.0.0.1`, `::1`). HMAC v2, Geheimnis mindestens 32 Zeichen |
| `allowed_origins` | CORS und Pflicht-Origin; ohne Origin zählt nur ein passender Referer |
| `allowed_topics` | Whitelist Themen (leer = freier Text) |
| `form_min_seconds` | Anti-Bot Timing (Client-Zeitstempel) |
| `altcha_expires_seconds` | Ablauf der Challenge, Default 600 |
| `trust_real_ip` | `X-Real-IP` nur von Loopback; Default false. SeDat nutzt PROXY v2 |
| `rate_limit.rps` / `burst` | Token-Bucket pro IP; `rps: 0` schaltet ihn ab |
| `rate_limit.per_ip_*` | hartes Fenster pro IP |

Env: `TANNBRU_CONTACT_CONFIG`, `TANNBRU_ALTCHA_SECRET`, `TANNBRU_MCON_HMAC`, `TANNBRU_MCON_URL`  
Aliase kompatibel zu PPCWeb: `PPC_CONTACT_*`.

---

## 5. Endpunkte

| Methode | Pfad | Zweck |
|---|---|---|
| GET | `/healthz` | Liveness |
| GET | `/version` | Versions-JSON |
| GET | `/api/altcha/challenge` | ALTCHA Challenge |
| POST | `/api/contact` | Formular → Verify → M-Con |

Details: [`docs/API.md`](docs/API.md)

---

## 6. Einbau in eine andere Lösung

1. Repo klonen oder Binary bauen  
2. Config + Secrets + M-Con-Client  
3. systemd / Prozess starten  
4. Proxy: `/api/` → Dienst  
5. Formular aus `examples/static-form/` übernehmen und anpassen  

---

## 7. Sicherheit

- Keine öffentlichen Ports für den Dienst  
- Secrets nicht committen  
- Rate-Limit (Bucket und Fenster), Honeypot, Timing, Origin  
- Client-IP über PROXY Protocol; `X-Real-IP` nur mit `trust_real_ip`  
- systemd Hardening in `deploy/tannbru-contact.service`
- Prüfung 0.1.0.7: [`docs/SECURITY_REMEDIATION_0.1.0.7.md`](docs/SECURITY_REMEDIATION_0.1.0.7.md)  
