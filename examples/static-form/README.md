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

# Static contact form example

1. Start tannbru-contact with your test origin in allowed_origins.
2. Route /api/ to http://127.0.0.1:8690 while preserving the prefix.
3. Serve this directory as the static root.

```bash
cd examples/static-form
python -m http.server 8000 --bind 127.0.0.1
```

The static server alone cannot answer /api/altcha/challenge. Use the
[SeDat example](../../deploy/sedat-snippet.toml) with PROXY v2. With Nginx
or Caddy, enable trust_real_ip only if the proxy overwrites X-Real-IP.
The ALTCHA widget in assets/js/altcha.min.js is version 1.2.0.
