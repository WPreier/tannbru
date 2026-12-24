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

# tannbru changelog

Increment the last component of 0.1.0.x for each release. Update VERSION
and record the release date. Tags follow v0.1.0.x.

## 0.1.0.8

- Preserve /api/ and scope PROXY v2 to the contact backend in the SeDat example.
- Require Go 1.27.5. Update go-proxyproto from 0.8.1 to 0.16.0 and YAML from 3.0.5 to 3.0.6.
- Test concurrent message routing, LF and CRLF fixtures, and optional integration with a discard-only M-Con.
- Translate the manuals and rename the maintenance guide to DOCUMENTATION.md.

## 0.1.0.7 — 2026-12-10

- Verify remote M-Con HTTPS, restrict HTTP to literal loopback addresses and refuse redirects.
- Require independent secrets of at least 32 bytes, bounded JSON and a valid message ID.
- Sign HMAC v2 requests including key ID and idempotency key. Update the API, installation, security and configuration examples.
- Add a bounded process-local challenge cache. Shared durable replay protection remains open.
- Deploy with M-Con 0.2.8 on kmbhelp. The relay used tls_allow_expired.

## 0.1.0.6 — 2026-12-09

- Update ALTCHA to 1.0.0 for CVE-2025-68113. Switch YAML imports to go.yaml.in/yaml/v3.
- Document algorithms and migration. Add PowerShell and shell reports for govulncheck and module versions.
- Set PROXY policy to USE to preserve local plain HTTP.

## 0.1.0.5 — 2026-12-08

- Add publisher contact details and credit Ing. Wolfgang Preier and Grok 4.7 in NOTICE, README, documentation and service sources.

## 0.1.0.4 — 2026-12-08

- Add Apache 2.0 headers to project sources and documentation. Retain the MIT widget license.

## 0.1.0.3 — 2026-12-03

- Adopt Apache License 2.0, copyright 2026 Ing. Wolfgang Preier. Record the ALTCHA MIT license in NOTICE.

## 0.1.0.2 — 2026-12-03

- Support optional PROXY protocol. Limit X-Real-IP to trusted loopback connections.
- Enforce configured origins or matching referrers and include expires in ALTCHA challenges.
- Apply both per-IP rate limits, require bare email addresses and preserve HTML mail line breaks.

## 0.1.0.1 — 2026-12-03

- Introduce the contact API, ALTCHA verification and signed M-Con requests.
- Configure site name, subject prefix, topics, tags, metadata and origins.
- Support TANNBRU_* overrides and PPC_CONTACT_* aliases.
- Ship systemd, M-Con and SeDat templates, manuals and the static example with ALTCHA 1.2.0.
