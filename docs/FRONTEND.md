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

# Connect a static form to tannbru-contact

The [complete example](../examples/static-form/) bundles ALTCHA 1.2.0.
Use the local module or the pinned CDN URL
https://cdn.jsdelivr.net/npm/altcha@1.2.0/dist/altcha.min.js.
Upgrade the widget and server protocol together. See [Security](SECURITY.md).

```html
<script async defer src="assets/js/altcha.min.js" type="module"></script>
<form id="contact-form" novalidate>
  <input type="hidden" id="issued_at" name="issued_at" value="">

  <!-- Honeypot: hide with CSS -->
  <div class="hp" aria-hidden="true">
    <label for="website">Website</label>
    <input type="text" id="website" name="website" tabindex="-1" autocomplete="off">
  </div>

  <label>Name <input name="name" required maxlength="120"></label>
  <label>E-Mail <input name="email" type="email" required></label>
  <label>Phone <input name="phone"></label>
  <label>Topic
    <select name="topic">
      <option value="sonstiges">Other</option>
      <option value="rueckruf">Callback</option>
    </select>
  </label>
  <label>Message <textarea name="message" required maxlength="5000"></textarea></label>
  <label><input type="checkbox" id="privacy" name="privacy" required> I agree to the privacy policy</label>

  <altcha-widget
    challengeurl="/api/altcha/challenge"
    name="altcha"
    language="en"
    hidelogo
    refetchonexpire
  ></altcha-widget>

  <button type="submit">Send</button>
  <p id="contact-status" hidden></p>
</form>
<script src="contact.js"></script>
```

Keep configured topic identifiers unchanged when translating labels.
Serve the challenge as JSON through /api/ on the same origin. On a separate
origin, use absolute URLs and configure CORS through allowed_origins.
refetchonexpire requests a new challenge after altcha_expires_seconds.

In contact.js record issued_at when loading the form. Check the altcha input,
then POST JSON including altcha, privacy, website and issued_at to /api/contact.
See the [API response table](API.md). Hide the honeypot with CSS.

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
