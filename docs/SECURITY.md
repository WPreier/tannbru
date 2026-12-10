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

# Sicherheit: Algorithmen, Bibliotheken, Report

Stand der Bewertung: **2026-12-09**. Die Live-Prüfung erzeugt der Report neu.

```powershell
cd contact
.\security-report.ps1
```

```bash
cd contact
./security-report.sh
```

Der Report schreibt auf die Standardausgabe: Go-Version, Modulstand, `govulncheck` und die Algorithmusliste unten. `govulncheck` braucht Netz für die Vulnerability-Datenbank. Fehlt das Programm: `go install golang.org/x/vuln/cmd/govulncheck@latest`.

---

## Eigener Code

| Verwendung | Algorithmus | Lage | Bewertung |
|---|---|---|---|
| M-Con-Signatur | HMAC-SHA-256 | `contact/main.go` `sendMCon` | Bleibt. Das ist die M-Con-Norm. Gegen Grover bleibt etwa 128 Bit. |
| ALTCHA-Challenge | SHA-256, HMAC-SHA-256 | `newAltchaChallenge` | Bleibt. Die Bibliothek kann auch SHA-1 und SHA-512. Der Dienst setzt nur SHA-256. |
| Zufall | `crypto/rand` | Nonce | Bleibt. |
| TLS, RSA, ECDSA, Ed25519 | — | nicht im Dienst | Zertifikat und Schlüsselvereinbarung macht der Reverse-Proxy. SSH-Hostschlüssel liegen auf dem Server, nicht in diesem Repo. |

RSA und ECDSA kommen in tannbru nicht vor. Es gibt hier nichts, das durch ML-DSA ersetzt werden müsste. Ein Austausch im Dienst würde die M-Con-Prüfung ungültig machen.

### Rand: Zertifikate und SSH

Das betrifft SeDat, nginx oder Caddy und den SSH-Zugang, nicht dieses Binary.

1. Schlüsselvereinbarung zuerst: hybride Gruppen, sobald der Proxy sie anbietet (X25519 zusammen mit ML-KEM, FIPS 203). Das schützt aufgezeichnete Sitzungen vor einem späteren Quantenrechner.
2. Signaturen der Zertifikate danach: ML-DSA (FIPS 204), sobald die ausstellende Stelle und der Proxy das Zertifikat verarbeiten. Bis dahin bleiben die heutigen RSA- oder ECDSA-Zertifikate am Proxy. Ein Stichtag steht in diesem Repo nicht.
3. SSH-Hostschlüssel des Servers sind eine eigene Entscheidung des Betreibers. tannbru liest sie nicht.

---

## Bibliotheken

Prüfung mit `govulncheck` am 2026-12-09 nach dem Wechsel auf `altcha-lib-go` v1.0.0: keine vom eigenen Code aufgerufene Schwachstelle.

| Modul | Eingebunden | Aktueller Stand | Pflege | Nächster Schritt |
|---|---|---|---|---|
| `github.com/altcha-org/altcha-lib-go` | v1.0.0 | v1-Linie endet bei v1.0.0. v2.5.0 (2026-11-17) ist ein anderes Protokoll | aktiv, v1 ist Legacy | v1.0.0 behalten, solange das Widget 1.2.0 bleibt |
| `github.com/pires/go-proxyproto` | v0.8.1 | v0.16.0 (2026-10-19), aktiv gepflegt | aktiv | nicht blind heben. Ab v0.15 ist der Default `REQUIRE`. Der Dienst setzt `ConnPolicy` auf `USE` |
| `go.yaml.in/yaml/v3` | v3.0.5 | Nachfolger der archivierten Zeile, gleiche API, Sicherheitsfixes | gepflegt | v4 erst nach stabilem Release |
| ALTCHA-Widget `examples/static-form/assets/js/altcha.min.js` | 1.2.0 (2025-02-20), MIT | npm `altcha` 3.8.0 (2026-12-02) | 3.x aktiv, 1.2.0 nicht mehr die aktuelle Linie | nur zusammen mit Server-Bibliothek v2 wechseln |

`go list -m all` nennt zusätzlich `golang.org/x/net`, `golang.org/x/text` und `gopkg.in/check.v1`. Das Binary importiert sie nicht. `govulncheck` prüft den Aufrufgraph, nicht nur die Modulliste.

`GO-2026-7011` liegt in `parseServerSignature` von `altcha-lib-go` v1.0.0. Der Dienst ruft das nicht auf. `govulncheck` meldet es als Paketfund, nicht als Treffer im eigenen Aufruf. Ein Fix in der v1-Linie ist nicht genannt.

### Bekannte Lücke, geschlossen im Arbeitsbaum

`GO-2025-4239` / CVE-2025-68113 ist seit 0.1.0.6 mit `altcha-lib-go` v1.0.0 geschlossen. Das Widget 1.2.0 löst den Salt, den der Server schickt.

### 0.1.0.7

Der Dienst signiert M-Con nur noch mit HMAC v2. Die kanonische Zeile, ohne abschließendes LF, ist `mcon-request-v2`, Key-ID, Methode in Großbuchstaben, Pfad, Zeitstempel, Nonce, Idempotency-Key, SHA-256 des Bodys in Kleinbuchstaben. Header: `X-MCon-Signature-Version: 2`. Es gibt keinen Fallback auf die alte Signatur.

Eine verifizierte ALTCHA-Lösung wird im Prozess einmal verbraucht, höchstens 10 000 Einträge, und überlebt keinen Neustart. Mehrere Instanzen teilen den Cache nicht.

Ausrollen auf kmbhelp ist mit dem Stand vom 2026-12-10 blockiert. Dort läuft M-Con 0.2.1 ohne `mcon-request-v2`. M-Con 0.2.7 verlangt dieselbe Signatur, startet aber nicht, solange `smtp-relay` `tls_insecure_skip_verify: true` setzt. Der laufende Kontakt-Dienst bleibt deshalb auf 0.1.0.6.

---

## Migrationspfad

1. **Jetzt:** `altcha-lib-go` v1.0.0. SHA-256 bleibt. SHA-1 nicht einschalten.
2. **Erledigt in 0.1.0.6:** Import ist `go.yaml.in/yaml/v3`. Config-Dateien bleiben gleich. v4 erst nach stabilem Release.
3. **PROXY-Bibliothek:** vor einem Sprung auf v0.16 den Report und einen Start mit und ohne PROXY-Vorspann prüfen. `ConnPolicy` bleibt `USE`, solange `curl` auf Loopback ohne PROXY funktionieren soll.
4. **ALTCHA v2:** Server-Modul `github.com/altcha-org/altcha-lib-go/v2` und Widget 3.x im selben Schritt. Das Challenge-Format ändert sich. Formular, Verify und Ablauf neu prüfen. Die v2-Versionen v2.0.0 bis v2.3.0 sind vom Hersteller zurückgezogen.
5. **Proxy-TLS:** hybride Schlüsselvereinbarung, danach ML-DSA-Zertifikate, sobald SeDat oder der andere Proxy und die Zertifizierungsstelle sie können. Kein Umbau in tannbru.
6. **Nach jedem Schritt:** `contact/security-report.ps1` oder `security-report.sh` und das Ergebnis ablegen.
