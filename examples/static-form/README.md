# Beispiel: statisches Kontaktformular

1. `tannbru-contact` starten (Config mit `allowed_origins` für Ihre Test-URL).
2. Proxy oder lokaler Dev-Proxy: `/api/` → `http://127.0.0.1:8690`.
3. Diesen Ordner als Static Root ausliefern, z. B.:

```bash
cd examples/static-form
python -m http.server 8000
```

Ohne Proxy schlägt `/api/altcha/challenge` fehl – dann z. B. Caddy/Nginx vorne oder einen kleinen Reverse-Proxy nutzen.

ALTCHA-Widget: `assets/js/altcha.min.js` (vendored 1.2.0).
