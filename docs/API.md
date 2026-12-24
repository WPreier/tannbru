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

Publish /api/ through your HTTPS origin. The local service normally listens
at http://127.0.0.1:8690. Keep management endpoints on loopback.

## GET /healthz

Returns HTTP 200 with the text `ok`.

## GET /version

```json
{"version":"0.1.0.8","service":"tannbru-contact"}
```

## GET /api/altcha/challenge

Returns JSON with algorithm, challenge, salt, signature and maxNumber.
The salt contains an expires value in Unix seconds. The default lifetime is
600 seconds. The widget can use refetchonexpire to replace expired challenges.
VerifySolution rejects expired submissions. CORS follows allowed_origins.

## POST /api/contact

Send a single application/json document of at most 64 KiB.

```json
{
  "name": "Alex Example",
  "email": "alex@example.org",
  "phone": "",
  "topic": "sonstiges",
  "message": "Please contact me.",
  "privacy": true,
  "website": "",
  "altcha": "<widget output>",
  "issued_at": 1733220000
}
```

Replace the example timestamp with the Unix time when the form opened.
Provide a name of 1–120 characters, a bare email address, a message of
1–5000 characters, privacy consent set to true and a valid widget response.
Phone is optional and limited to 40 characters. A supplied topic must match
the configured list when present. Keep the website honeypot empty.

| HTTP | Result | Meaning |
|---|---|---|
| 202 | accepted | The response may contain an ID. A filled honeypot also returns 202 without sending mail. |
| 400 | invalid_json, privacy_required, invalid_*, too_fast, form_expired, captcha_failed, captcha_required, captcha_reused_or_capacity | Correct the form or request a new challenge. The replay cache may be full. |
| 403 | forbidden | Origin must match. Without Origin, Referer must equal an allowed origin or continue with / or ?. An empty list permits all origins. |
| 429 | rate_limited | The token bucket or the independent per-IP window rejected the request. |
| 502 | send_failed | M-Con rejected the signed request or returned an unusable response. Delivery may be uncertain. |

## Service boundary

Use M-Con 0.2.7 or later with HMAC v2. See the [signature and response rules](SECURITY_REMEDIATION_0.1.0.7.md).
Keep secrets on the server. Client identity comes from PROXY protocol or the
socket. A single X-Real-IP value without commas is accepted only with
trust_real_ip enabled on loopback. Setting rps to zero disables only the
token bucket. With positive rps and zero burst, the effective burst is three.
