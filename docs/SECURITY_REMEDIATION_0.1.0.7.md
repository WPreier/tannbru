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

# Security review for 0.1.0.7

The review started at 1dd17a2 (0.1.0.6). Commit e60f523 changed service
behavior and 6f1121b added the source snapshot workflow.

## Request and response contract

- Sign M-Con requests with HMAC-SHA-256 v2 only. Join these UTF-8 fields
  with LF and omit the final LF: mcon-request-v2, key ID, uppercase method,
  path, timestamp, nonce, idempotency key and lowercase hexadecimal body
  SHA-256. Send `X-MCon-Signature-Version: 2`. No fallback is attempted.
- Generate independent random altcha_secret and mcon.hmac_secret values
  of at least 32 bytes each. Length alone cannot establish randomness.
- Use HTTPS for mcon.base_url. HTTP is accepted only with a literal loopback
  address. Omit user information, queries, fragments and paths other than /.
  The HTTP client refuses redirects.
- Limit M-Con responses to 1 MiB. Require HTTP 200 or 202 and a nonempty
  JSON id. Keep response bodies out of logs.
- Reject a second JSON document with invalid_json.
- Consume each verified ALTCHA challenge once in a process-local cache of
  at most 10,000 entries. Restarts clear the cache. Replicas do not share it.

## Remaining work

The browser supplies issued_at. The replay check protects the challenge
only within one process. Multiple instances need a shared persistence layer.

## Deployment history

Use M-Con 0.2.7 or later. On 2026-12-10 kmbhelp ran tannbru 0.1.0.7 with
M-Con 0.2.8. The deployment removed tls_insecure_skip_verify and used
tls_ca_bundle, tls_allow_expired and a matching tls_server_name for an expired
relay certificate. Replace that certificate and retire the exception.
The two tannbru secrets already met the length and separation requirements.
