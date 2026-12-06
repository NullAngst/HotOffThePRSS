// JSON POSTs to the app with the CSRF token. `transport: true` in the result
// marks failures where the request never got a real answer from the app, as
// opposed to the app replying with an error.
(function (P) {
  "use strict";
  var csrf = (document.querySelector('meta[name="csrf-token"]') || {}).content || "";

  P.post = function (url, body) {
    return fetch(url, {
      method: "POST",
      credentials: "same-origin",
      redirect: "manual",
      headers: { "Content-Type": "application/json", "X-Requested-With": "fetch", "X-CSRF-Token": csrf },
      body: JSON.stringify(body || {})
    }).then(function (r) {
      // The app never redirects these requests. A redirect comes from a layer
      // in front of it, typically an authentication proxy whose sign-in expired.
      if (r.type === "opaqueredirect" || (r.status >= 300 && r.status < 400)) {
        return { ok: false, transport: true, error: "The request was redirected before it reached Hot Off The PRSS. " +
          "An authentication layer in front of the app (Cloudflare Access, Authelia, Authentik) probably needs you to sign in again. Reload the page." };
      }
      // The app answers with JSON, including its own errors. Anything else
      // came from something in front of it.
      return r.json().catch(function () {
        return { ok: false, transport: true, error: "The request was blocked before it reached Hot Off The PRSS (HTTP " + r.status +
          "). A reverse proxy, firewall or security filter in front of the app is the likely cause." };
      });
    }, function () {
      return { ok: false, transport: true, error: "Could not reach the server. Check your connection and reload the page." };
    });
  };
})(window.PRSS = window.PRSS || {});
