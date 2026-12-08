/*
 * Copyright 2026 Ing. Wolfgang Preier
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
(() => {
  const form = document.getElementById('contact-form');
  if (!form) return;

  const statusEl = document.getElementById('contact-status');
  const helpEl = document.getElementById('altcha-help');
  const submitBtn = document.getElementById('contact-submit');
  const issuedAt = document.getElementById('issued_at');
  issuedAt.value = String(Math.floor(Date.now() / 1000));

  const setStatus = (msg, kind) => {
    statusEl.textContent = msg || '';
    statusEl.dataset.kind = kind || '';
    statusEl.className = 'status' + (kind === 'error' ? ' err' : kind === 'ok' ? ' ok' : '');
    statusEl.hidden = !msg;
  };

  const setHelp = (msg) => {
    if (!helpEl) return;
    helpEl.textContent = msg || '';
    helpEl.hidden = !msg;
  };

  (async () => {
    try {
      const res = await fetch('/api/altcha/challenge', {
        method: 'GET',
        headers: { Accept: 'application/json' },
        credentials: 'same-origin',
        cache: 'no-store'
      });
      const ct = (res.headers.get('content-type') || '').toLowerCase();
      if (!res.ok) {
        setHelp('Challenge-API HTTP ' + res.status + ' – läuft tannbru-contact? Proxy /api/ gesetzt?');
        return;
      }
      if (!ct.includes('application/json')) {
        setHelp('/api/altcha/challenge liefert kein JSON (Static-404?). Reverse-Proxy prüfen.');
        return;
      }
      const data = await res.json();
      if (!data.algorithm || !data.challenge || !data.signature) {
        setHelp('Challenge-JSON unvollständig – ALTCHA-Config prüfen.');
        return;
      }
      setHelp('');
    } catch (e) {
      setHelp('Challenge nicht erreichbar. curl -sS http://127.0.0.1:8690/api/altcha/challenge');
    }
  })();

  form.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    setStatus('', '');

    if (!form.reportValidity()) return;

    const privacy = form.querySelector('#privacy');
    if (!privacy.checked) {
      setStatus('Bitte Datenzustimmung setzen.', 'error');
      return;
    }

    const altchaInput = form.querySelector('input[name="altcha"]');
    if (!altchaInput || !altchaInput.value) {
      setStatus('Bitte die Bot-Prüfung abschließen.', 'error');
      return;
    }

    const payload = {
      name: form.name.value.trim(),
      email: form.email.value.trim(),
      phone: form.phone.value.trim(),
      topic: form.topic.value,
      message: form.message.value.trim(),
      privacy: true,
      website: form.website.value,
      altcha: altchaInput.value,
      issued_at: Number(issuedAt.value || 0)
    };

    submitBtn.disabled = true;
    setStatus('Wird gesendet …', 'info');

    try {
      const res = await fetch('/api/contact', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify(payload),
        credentials: 'same-origin'
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        const map = {
          captcha_failed: 'Bot-Prüfung fehlgeschlagen – Seite neu laden.',
          rate_limited: 'Zu viele Versuche – bitte warten.',
          too_fast: 'Bitte etwas langsamer absenden.',
          form_expired: 'Formular abgelaufen – Seite neu laden.',
          privacy_required: 'Datenzustimmung erforderlich.',
          send_failed: 'Versand vorübergehend nicht möglich.',
          invalid_email: 'Ungültige E-Mail.',
          invalid_message: 'Nachricht fehlt.',
          invalid_name: 'Name fehlt.',
          invalid_topic: 'Ungültiges Thema.',
          forbidden: 'Origin nicht erlaubt (allowed_origins).'
        };
        setStatus(map[data.error] || ('Fehler: ' + (data.error || res.status)), 'error');
        submitBtn.disabled = false;
        return;
      }
      form.reset();
      issuedAt.value = String(Math.floor(Date.now() / 1000));
      setStatus('Danke! Ihre Nachricht ist eingegangen.', 'ok');
      submitBtn.disabled = false;
    } catch (err) {
      setStatus('Netzwerkfehler.', 'error');
      submitBtn.disabled = false;
    }
  });
})();
