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

# Security and dependency maintenance

From contact, run ./security-report.sh on Linux or .\security-report.ps1
in PowerShell. Save the output with each dependency review. The report
includes the Go version, module list, govulncheck and algorithm inventory.
Install the scanner with `go install golang.org/x/vuln/cmd/govulncheck@latest`.
The advisory database requires network access.

## Boundaries

| Operation | Implementation |
|---|---|
| Mail requests | sendMCon uses HMAC-SHA-256 with the [M-Con v2 contract](SECURITY_REMEDIATION_0.1.0.7.md). |
| ALTCHA | newAltchaChallenge uses SHA-256 and HMAC-SHA-256. Keep SHA-1 disabled. |
| Nonces | The service reads random bytes from crypto/rand. |
| Public TLS and SSH | The reverse proxy terminates inbound TLS. The operator manages SSH host keys separately. |

Plan hybrid key exchange (X25519 with ML-KEM) at the proxy when available.
Evaluate ML-DSA certificates when both the issuer and proxy support them.
Keep the M-Con signature contract compatible during infrastructure changes.

## Dependencies in 0.1.0.8

| Component | Version | Maintenance notes |
|---|---|---|
| Go | 1.27.5 minimum | Rebuild after standard library security updates. |
| github.com/altcha-org/altcha-lib-go | 1.0.0 | Legacy v1 protocol paired with widget 1.2.0. |
| github.com/pires/go-proxyproto | 0.16.0 | Keep ConnPolicy set to USE. The default changed to REQUIRE in 0.15. Test both direct HTTP and PROXY v2. |
| go.yaml.in/yaml/v3 | 3.0.6 | The maintained import replaced gopkg.in/yaml.v3 in 0.1.0.6. Test configuration compatibility before a major upgrade. |
| ALTCHA browser widget | 1.2.0 | The bundled MIT component requires a separate browser review. |

The 2026-12-09 review recorded GO-2025-4239 (CVE-2025-68113) as fixed
by altcha-lib-go 1.0.0. It also recorded GO-2026-7011 in parseServerSignature
as a package finding outside the service call graph. Check the current
report before deployment. Review module inventory and reachable calls separately.

## Migration plan

Upgrade the ALTCHA Go module to /v2 and the widget to 3.x together in a
test environment. The earlier review identified withdrawn versions 2.0.0
through 2.3.0 and referenced 2.5.0. Check release status before choosing a
version. Retest the form, challenge format, verification and expiry. Preserve
the client IP checks, process-local replay limit and independent credentials.
See the [deployment history](SECURITY_REMEDIATION_0.1.0.7.md) for the temporary
SMTP certificate exception and remaining replay limitations.
