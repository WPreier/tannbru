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

# Maintaining tannbru

See the [publisher and license](README.md#publisher-and-license),
[installation guide](docs/INSTALL.md), [API](docs/API.md), [security notes](docs/SECURITY.md)
and [frontend guide](docs/FRONTEND.md). This service generalizes the PPCWeb
server/contact-bridge for static sites. Keep signing keys on the server.

## Releases

The local checkout is under Meine Ablage/tannbru. Check the main branch
against https://github.com/WPreier/tannbru.git with git remote -v and git status -sb.
Increment the final component of 0.1.0.x for each release, beginning with 1.
Update VERSION, the fallback in contact/main.go, CHANGELOG.md, examples and
documentation. Save a source archive outside the checkout. Commit and push
the reviewed changes and, when appropriate, tag the release v0.1.0.x.

## Configuration

Copy contact/config.example.yaml to /etc/tannbru-contact/config.yaml.

| Setting | Meaning |
|---|---|
| listen | Loopback only, normally 127.0.0.1:8690 |
| site_name, subject_prefix | Display name in the body and prefix for the subject |
| altcha_secret, mcon.hmac_secret | Independent random secrets of at least 32 bytes each |
| mcon.base_url | HTTPS, or plain HTTP on a literal loopback IP |
| allowed_origins | Origin and CORS policy. A matching Referer can substitute for a missing Origin. |
| allowed_topics | Accepted topic identifiers. An empty list permits free text. |
| form_min_seconds | Minimum elapsed time based on the client timestamp |
| altcha_expires_seconds | Challenge lifetime, normally 600 seconds |
| trust_real_ip | Accept X-Real-IP only on trusted loopback connections. Leave off with SeDat PROXY v2. |
| rate_limit.rps, burst | Per-IP token bucket. Zero rps disables the bucket. |
| rate_limit.per_ip_* | Independent per-IP window limit |

Environment overrides include TANNBRU_CONTACT_CONFIG, TANNBRU_ALTCHA_SECRET,
TANNBRU_MCON_HMAC and TANNBRU_MCON_URL. The PPC_CONTACT_* aliases support PPCWeb.

## Integration checks

Build a trusted M-Con binary, then run the following in contact on Linux.

```bash
MCON_TEST_BINARY=/absolute/path/to/mcon go test -race -count=1 -v ./...
```

The optional integration test starts a temporary discard-only M-Con instance
with fresh credentials. It verifies acceptance of a signed request and a
nonempty message ID. It does not send mail or access production data.

Use GET /healthz and GET /version on loopback. Proxy /api/ to the service,
test GET /api/altcha/challenge, then integrate the sample form for POST /api/contact.
Keep secrets out of Git. Apply deploy/tannbru-contact.service and check rate
limits, timing, origin policy and the honeypot. See the [0.1.0.7 review](docs/SECURITY_REMEDIATION_0.1.0.7.md).
