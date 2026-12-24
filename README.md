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

Connect static contact forms to [ALTCHA](https://altcha.org) and
[M-Con](https://github.com/WPreier/M-Con). This standalone Go service adapts
the contact bridge from [PPCWeb](https://github.com/WPreier/PPCWeb).
The server verifies the challenge and signs the mail request. The browser
never receives the M-Con credentials.

## Request flow

1. The browser gets a challenge at /api/altcha/challenge and submits JSON to /api/contact.
2. SeDat terminates HTTPS and forwards /api/ to 127.0.0.1:8690 with PROXY v2.
3. tannbru-contact verifies the solution and sends a signed request to M-Con.
4. M-Con queues the message for its configured provider, such as SMTP or Graph.

## Getting started

See [Installation](docs/INSTALL.md), [API](docs/API.md), [Frontend](docs/FRONTEND.md),
[Security](docs/SECURITY.md), [Maintenance](DOCUMENTATION.md) and the
[static form](examples/static-form/). The contact directory contains the Go
service, build scripts and sample configuration. The deploy directory contains
the systemd unit and M-Con and SeDat examples.

```bash
cd contact
go mod verify && go test ./... && go build -o tannbru-contact .
./tannbru-contact -config /etc/tannbru-contact/config.yaml
```

Set independent secrets and real sender and recipient addresses before startup.
See [VERSION](VERSION) for the current patch and [Changelog](CHANGELOG.md) for releases.

## Publisher and license

Ing. Wolfgang Preier, Penguin Power Communication, Sportplatzgasse 3,
7441 Pilgersdorf, Austria. [Website](https://ppc.at) ·
[Email](mailto:preier@ppc.at) · [Phone](tel:+436648585826).

Co-author — Grok 4.7 (SpaceXSI).

Copyright 2026 Ing. Wolfgang Preier. The [Apache License 2.0](LICENSE)
permits use, modification and distribution without warranty. Keep the license
and [NOTICE](NOTICE) and identify modified files. The bundled ALTCHA 1.2.0
widget in examples/static-form/assets/js/altcha.min.js retains its MIT license.
