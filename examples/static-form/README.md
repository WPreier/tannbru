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

# Beispiel: statisches Kontaktformular

1. `tannbru-contact` starten (Config mit `allowed_origins` für Ihre Test-URL).
2. Proxy oder lokaler Dev-Proxy: `/api/` → `http://127.0.0.1:8690`.
3. Diesen Ordner als Static Root ausliefern, z. B.:

```bash
cd examples/static-form
python -m http.server 8000
```

Ohne Proxy schlägt `/api/altcha/challenge` fehl – dann z. B. Caddy/Nginx vorne oder einen kleinen Reverse-Proxy nutzen. Hinter SeDat: PROXY v2 laut `deploy/sedat-snippet.toml`. Hinter Nginx/Caddy mit gesetztem `X-Real-IP`: `trust_real_ip: true`.

ALTCHA-Widget: `assets/js/altcha.min.js` (vendored 1.2.0).
