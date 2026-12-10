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

# tannbru-contact API

Basis-URL hinter dem Proxy typisch `https://Ihre-Domain` mit Pfaden `/api/…`.  
Direkt am Dienst (nur Loopback): `http://127.0.0.1:8690`.

---

## `GET /healthz`

Antwort: `200` Text `ok`

---

## `GET /version`

```json
{"version":"0.1.0.7","service":"tannbru-contact"}
```

---

## `GET /api/altcha/challenge`

Erzeugt eine ALTCHA-Challenge (JSON). CORS laut `allowed_origins`.

`salt` enthält `expires` (Unix-Sekunden) aus `altcha_expires_seconds` (Default 600). Das Widget kann mit `refetchonexpire` neu laden. `VerifySolution` lehnt abgelaufene Lösungen ab.

Erwartung: Felder `algorithm`, `challenge`, `salt`, `signature`, `maxNumber`, …

---

## `POST /api/contact`

`Content-Type: application/json`, Body max. 64 KiB.

### Request

```json
{
  "name": "Max Muster",
  "email": "max@example.at",
  "phone": "+43 …",
  "topic": "sonstiges",
  "message": "Hallo …",
  "privacy": true,
  "website": "",
  "altcha": "<Lösung vom Widget>",
  "issued_at": 1733220000
}
```

| Feld | Pflicht | Hinweis |
|---|---|---|
| `name` | ja | 1–120 Zeichen |
| `email` | ja | nackte Adresse (`max@example.at`). `Name <…>` ist `invalid_email` |
| `message` | ja | 1–5000 Zeichen |
| `privacy` | ja | muss `true` |
| `altcha` | ja | VerifySolution serverseitig |
| `issued_at` | ja | Unix-Sekunden beim Formular-Laden |
| `phone` | nein | max. 40 |
| `topic` | nein | wenn `allowed_topics` gesetzt: nur diese Werte |
| `website` | nein | **Honeypot** – wenn nicht leer: still `202`, keine Mail |

### Antworten

| HTTP | `error` / Status | Bedeutung |
|---|---|---|
| 202 | `status: accepted` (+ optional `id`) | OK / Honeypot |
| 400 | `invalid_json`, `privacy_required`, `invalid_*`, `too_fast`, `form_expired`, `captcha_failed`, `captcha_required`, `captcha_reused_or_capacity` | Validierung. `captcha_reused_or_capacity`: dieselbe Challenge wurde schon verbraucht, oder der Prozesscache (10 000 Einträge) ist voll |
| 403 | `forbidden` | `Origin` fehlt oder passt nicht. Ohne `Origin` zählt `Referer` nur bei exaktem Origin oder Prefix `Origin/` bzw. `Origin?`. Leeres `allowed_origins` lässt alles zu |
| 429 | `rate_limited` | Token-Bucket (`rps`/`burst`) oder Fenster (`per_ip_max`) |
| 502 | `send_failed` | M-Con-Fehler. Der Dienst signiert nur HMAC v2 (`X-MCon-Signature-Version: 2`). M-Con vor 0.2.7 lehnt das ab |

---

## Sicherheit

- Listen nur Loopback
- HMAC-SHA-256, Vertrag `mcon-request-v2`: Key-ID, Methode, Pfad, Zeit, Nonce, Idempotency-Key, SHA-256 des Bodys. Kein Fallback auf die alte Signatur
- `altcha_secret` und `mcon.hmac_secret` je mindestens 32 Zeichen und verschieden
- `mcon.base_url`: `https`, oder `http` nur mit literaler Loopback-Adresse. Keine Weiterleitungen
- Eine geprüfte ALTCHA-Lösung gilt im Prozess nur einmal, höchstens 10 000 Einträge, nicht über Neustarts oder mehrere Instanzen hinweg
- M-Con-Antwort höchstens 1 MiB, JSON mit `id`, sonst `send_failed`
- HMAC-Secret für M-Con und ALTCHA nur serverseitig
- Rate-Limit, Timing, Honeypot, Origin-Check
- Client-IP aus PROXY Protocol, sonst Socket. `X-Real-IP` nur bei `trust_real_ip: true` und Loopback-Verbindung, genau eine Adresse ohne Komma

`rps: 0` schaltet den Token-Bucket ab. Das Fenster bleibt. `rps` > 0 und `burst` 0 wird zu Burst 3.
