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

# tannbru

**Wiederverwendbare Bridge** zwischen statischen HTML-Seiten, **ALTCHA** (self-hosted Captcha) und **M-Con** (HMAC-gesicherter Mailversand).

Entstanden aus dem PPCWeb-`ppc-contact`-Muster – hier als eigenständiges Produkt für beliebige Websites.

**Aktuelle Version:** [`VERSION`](VERSION) (`0.1.0.<Patch>`)  
**GitHub:** https://github.com/WPreier/tannbru  
**Lokal:** `Meine Ablage\tannbru`

## Architektur

```
Browser (static HTML)
   │  GET  /api/altcha/challenge
   │  POST /api/contact  { …, altcha }
   ▼
Reverse-Proxy (TLS, SeDat: PROXY v2)
   └── /api/*  →  tannbru-contact 127.0.0.1:8690
                      ├─ ALTCHA CreateChallenge / VerifySolution
                      └─ HMAC → M-Con → SMTP / Graph / …
```

## Schnellstart

| Schritt | Doku |
|---|---|
| Installieren & updaten | [`docs/INSTALL.md`](docs/INSTALL.md) |
| API | [`docs/API.md`](docs/API.md) |
| Frontend einbauen | [`docs/FRONTEND.md`](docs/FRONTEND.md) |
| Sicherheit und Bibliotheken | [`docs/SECURITY.md`](docs/SECURITY.md) |
| HTML-Beispiel | [`examples/static-form/`](examples/static-form/) |
| Projektpflege | [`DOKUMENTATION.md`](DOKUMENTATION.md) |

```bash
cd contact
go mod tidy
go build -ldflags "-X main.Version=$(cat ../VERSION)" -o tannbru-contact .
./tannbru-contact -config config.example.yaml   # Secrets vorher setzen!
```

## Struktur

```
tannbru/
├── LICENSE / NOTICE
├── VERSION / CHANGELOG.md / README.md / DOKUMENTATION.md
├── contact/                 ← Go-Dienst tannbru-contact
│   ├── main.go
│   ├── config.example.yaml
│   └── build.sh / build.ps1
├── deploy/                  ← systemd, M-Con-/SeDat-Vorlagen
├── docs/
└── examples/static-form/    ← fertiges Minimal-Formular + ALTCHA-Widget
```

## Versionierung

Schema: `0.1.0.<Patchnummer>` – Patch startet bei **1** und wird bei jeder Veröffentlichung erhöht.

## Verwandte Projekte

- M-Con: https://github.com/WPreier/M-Con  
- Referenz-Einsatz ppc.at: https://github.com/WPreier/PPCWeb  
- ALTCHA: https://altcha.org  

## Hersteller

Ing. Wolfgang Preier  
Penguin Power Communication  
Sportplatzgasse 3, 7441 Pilgersdorf, Österreich  
[ppc.at](https://ppc.at) · [preier@ppc.at](mailto:preier@ppc.at) · [+43 664 8585826](tel:+436648585826)

Co-Autor: Grok 4.7 (SpaceXSI)

## Lizenz

Copyright 2026 Ing. Wolfgang Preier.

Open Source unter der [Apache License 2.0](LICENSE): nutzen, ändern und weitergeben, so wie es ist, ohne Gewährleistung. Bedingung ist, die Lizenz und die Hinweise in [`NOTICE`](NOTICE) beizubehalten und Änderungen an Dateien zu kennzeichnen.

`examples/static-form/assets/js/altcha.min.js` ist ALTCHA 1.2.0 und bleibt unter der MIT-Lizenz.
