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

# Prüfung 0.1.0.7

Basis: `1dd17a2` (0.1.0.6). Die Verhaltensänderung steht in `e60f523`, der Snapshot-Workflow in `6f1121b`.

## Was der Code jetzt tut

- M-Con-Signatur nur noch HMAC-SHA-256 Version 2. Kanonische Bytes, UTF-8, Felder mit LF verbunden, kein LF am Ende: `mcon-request-v2`, Key-ID, Methode in Großbuchstaben, Pfad, Zeitstempel, Nonce, Idempotency-Key, SHA-256 des Bodys in Kleinbuchstaben. Header `X-MCon-Signature-Version: 2`. Kein automatischer Fallback.
- `altcha_secret` und `mcon.hmac_secret` müssen je mindestens 32 Zeichen haben und verschieden sein. Die Länge allein sagt nichts über die Entropie.
- `mcon.base_url` ist `https`, oder `http` nur mit literaler Loopback-IP. Kein Benutzer, keine Query, kein Fragment, kein Pfad außer leer oder `/`. Weiterleitungen werden nicht verfolgt.
- Die M-Con-Antwort wird auf 1 MiB begrenzt. Erfolg nur bei HTTP 200 oder 202 und einem JSON-Feld `id`. Der Antworttext geht nicht mehr ins Log.
- Ein zweites JSON-Dokument im Kontakt-Request ist `invalid_json`.
- Geprüfte ALTCHA-Lösungen werden im Prozess einmal verbraucht. Der Cache hält höchstens 10 000 Einträge und liegt nicht auf der Platte. Mehrere Instanzen sehen ihn nicht.

## Was offen bleibt

`issued_at` kommt weiter vom Browser. Der Replay-Schutz gilt nur für den ALTCHA-Payload in diesem Prozess. Ein gemeinsamer Speicher für mehrere Instanzen fehlt.

## Ausrollen

Zusammen mit M-Con 0.2.7. Auf kmbhelp am 2026-12-10: M-Con 0.2.1, ohne die Zeichenkette `mcon-request-v2`. Die tannbru-Geheimnisse sind bereits mindestens 32 Zeichen und verschieden. `smtp-relay` setzt `tls_insecure_skip_verify: true`. M-Con 0.2.7 beendet sich damit beim Start. 0.1.0.7 wird dort nicht gestartet, sonst liefert das Formular `send_failed`, oder ein M-Con-Upgrade stoppt den Versand.
