# Frontend: Formular + ALTCHA an tannbru-contact anbinden

Vollständiges Minimalbeispiel: Ordner [`examples/static-form/`](../examples/static-form/).

---

## 1. Widget laden

```html
<script async defer src="assets/js/altcha.min.js" type="module"></script>
```

Datei liegt unter `examples/static-form/assets/js/altcha.min.js` (ALTCHA 1.2.0, vendored).  
Alternativ CDN: `https://cdn.jsdelivr.net/npm/altcha@1.2.0/dist/altcha.min.js`

---

## 2. Markup

```html
<form id="contact-form" novalidate>
  <input type="hidden" id="issued_at" name="issued_at" value="">

  <!-- Honeypot: per CSS verstecken -->
  <div class="hp" aria-hidden="true">
    <label for="website">Website</label>
    <input type="text" id="website" name="website" tabindex="-1" autocomplete="off">
  </div>

  <label>Name <input name="name" required maxlength="120"></label>
  <label>E-Mail <input name="email" type="email" required></label>
  <label>Telefon <input name="phone"></label>
  <label>Thema
    <select name="topic">
      <option value="sonstiges">Sonstiges</option>
      <option value="rueckruf">Rückruf</option>
    </select>
  </label>
  <label>Nachricht <textarea name="message" required maxlength="5000"></textarea></label>
  <label><input type="checkbox" id="privacy" name="privacy" required> Datenschutz OK</label>

  <altcha-widget
    challengeurl="/api/altcha/challenge"
    name="altcha"
    language="de"
    hidelogo
    refetchonexpire
  ></altcha-widget>

  <button type="submit">Senden</button>
  <p id="contact-status" hidden></p>
</form>
<script src="contact.js"></script>
```

`challengeurl` muss JSON von tannbru-contact liefern (Proxy `/api/` → `:8690`). Die Challenge läuft nach `altcha_expires_seconds` ab. `refetchonexpire` holt dann eine neue.

---

## 3. Submit

Siehe `examples/static-form/contact.js`:

1. `issued_at` beim Laden setzen  
2. `input[name=altcha]` prüfen  
3. `POST /api/contact` mit JSON inkl. `altcha`, `privacy`, `website`, `issued_at`

Fehlercodes: [`API.md`](API.md).

---

## 4. Same-Origin vs. Cross-Origin

| Setup | Empfehlung |
|---|---|
| Proxy unter derselben Domain | relative URLs `/api/…` |
| API auf anderer Domain | absolute `challengeurl`, CORS/`allowed_origins` setzen |

---

## 5. CSS Honeypot

```css
.hp {
  position: absolute;
  left: -10000px;
  top: auto;
  width: 1px;
  height: 1px;
  overflow: hidden;
}
```
