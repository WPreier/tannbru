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

# Changelog – tannbru

## 0.1.0.8

- Preserve /api/ and scope PROXY v2 to the contact backend in the SeDat example.
- Require Go 1.27.5. Update go-proxyproto from 0.8.1 to 0.16.0 and YAML from 3.0.5 to 3.0.6.
- Test concurrent message routing and the sample route. No production deployment is implied.

**Versionsschema:** `0.1.0.<Patchnummer>`  
Beispiel: `0.1.0.1` = erste Patch-Veröffentlichung.

Bei jeder Veröffentlichung:
1. Patchnummer in `VERSION` erhöhen
2. Eintrag hier mit **Datum** und **Versionsnummer**
3. Optional: `git tag v0.1.0.x` und pushen

---

## [0.1.0.7] – 2026-12-10

### Security
- Verified HTTPS for remote M-Con endpoint; explicit literal-loopback HTTP only, no redirects.
- Minimum 32-byte independent random secret policy, bounded JSON response, fail on malformed ID.
- Bind authenticated request to versioned shared HMAC v2 contract including key ID and idempotency key.
- Single-use verified ALTCHA challenge cache bounded in process; durable distributed replay protection still pending.
- Dokumentation in API, INSTALL, SECURITY und der Beispielkonfiguration an den Vertrag angepasst.
- Auf kmbhelp zusammen mit M-Con 0.2.8 ausgerollt. Das abgelaufene Relay-Zertifikat bleibt über `tls_allow_expired` prüfbar.

## [0.1.0.6] – 2026-12-09

### Fixed
- ALTCHA-Bibliothek v1.0.0 gegen Challenge-Splicing (CVE-2025-68113)
- YAML-Import auf `go.yaml.in/yaml/v3`, die gepflegte Nachfolge von `gopkg.in/yaml.v3`

### Added
- `docs/SECURITY.md` mit Algorithmusliste und Migrationspfad
- `contact/security-report.ps1` und `security-report.sh` für `govulncheck` und den Modulstand
- PROXY-Policy ausdrücklich `USE`, damit ein späteres `go-proxyproto` lokale Verbindungen ohne PROXY-Header nicht abbricht

---

## [0.1.0.5] – 2026-12-08

### Added
- Hersteller Ing. Wolfgang Preier (Adresse, Website, E-Mail, Telefon) und Co-Autor Grok 4.7 in NOTICE, README, Dokumentation und Dienst

---

## [0.1.0.4] – 2026-12-08

### Changed
- Apache-2.0-Hinweis in den eigenen Quelldateien und in der Dokumentation. ALTCHA-Widget bleibt MIT

---

## [0.1.0.3] – 2026-12-03

### Changed
- Lizenz: Apache License 2.0, Copyright 2026 Ing. Wolfgang Preier. ALTCHA-Widget bleibt MIT (`NOTICE`)

---

## [0.1.0.2] – 2026-12-03

### Fixed
- Client-IP: optionales PROXY Protocol; `X-Real-IP` nur mit `trust_real_ip` und Loopback-Socket
- `allowed_origins` lehnt Requests ohne passenden `Origin` oder `Referer` ab
- ALTCHA-Challenge setzt `expires` aus `altcha_expires_seconds`
- Rate-Limit: Token-Bucket (`rps`/`burst`) und Fenster (`per_ip_max`) gelten beide
- E-Mail muss die nackte Adresse sein, sonst `invalid_email` (wie M-Con)
- HTML-Mail behält Zeilenumbrüche als `<br>`

---

## [0.1.0.1] – 2026-12-03

### Added
- Go-Dienst `contact/tannbru-contact`: ALTCHA Challenge/Verify, Kontakt-API, HMAC → M-Con
- Konfigurierbare Site (`site_name`, `subject_prefix`, Topics, M-Con-Tags/Metadata, Origins)
- Env-Overrides `TANNBRU_*` inkl. Aliase `PPC_CONTACT_*`
- Deploy: systemd Unit, M-Con-/SeDat-Vorlagen
- Doku: INSTALL, API, FRONTEND, DOKUMENTATION
- Beispiel `examples/static-form/` inkl. vendored ALTCHA 1.2.0 Widget
