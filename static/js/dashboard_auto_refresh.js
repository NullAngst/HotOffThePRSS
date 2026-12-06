// Dashboard: reloading the whole page on a timer. Live polling keeps
// existing rows current; a reload also picks up feeds added, removed or
// renamed elsewhere. Uses the same localStorage keys as earlier versions.
(function (P) {
  "use strict";
  P.dashboard = P.dashboard || {};
  var MIN = 5, MAX = 86400, DEFAULT = 30;

  function fmt(n) {
    if (n < 60) return n + "s";
    var m = Math.floor(n / 60), r = n % 60;
    if (m < 60) return m + ":" + (r < 10 ? "0" : "") + r;
    var h = Math.floor(m / 60), mm = m % 60;
    return h + ":" + (mm < 10 ? "0" : "") + mm + ":" + (r < 10 ? "0" : "") + r;
  }

  P.dashboard.autoRefresh = function (ctx, viewState) {
    var toggle = document.getElementById("refresh-toggle");
    var sel = document.getElementById("refresh-interval");
    var count = document.getElementById("refresh-countdown");
    var customWrap = document.getElementById("refresh-custom");
    var customIn = document.getElementById("refresh-custom-secs");
    if (!toggle || !sel || !count) return;

    var active = P.store.get("autoRefreshActive") === "true";
    var seconds = parseInt(P.store.get("autoRefreshInterval"), 10);
    if (!(seconds >= MIN && seconds <= MAX)) seconds = DEFAULT;
    var remaining = seconds, timer = null;

    function presetFor(n) { return sel.querySelector('option[value="' + n + '"]') ? String(n) : "custom"; }
    // Hold the reload while someone is typing, dragging or picking a value,
    // so it never yanks the page out from under them.
    function busy() {
      if (ctx.state.dragging) return true;
      var a = document.activeElement;
      return !!(a && a !== document.body && /^(INPUT|SELECT|TEXTAREA)$/.test(a.tagName));
    }
    function render() {
      toggle.setAttribute("aria-pressed", active ? "true" : "false");
      toggle.title = active ? "Auto-refresh is on. Click to stop." : "Auto-refresh this page";
      count.hidden = !active;
      if (active) count.textContent = remaining > 0 ? fmt(remaining) : "wait";
      count.dataset.waiting = active && remaining <= 0 ? "true" : "false";
      if (customWrap) customWrap.hidden = sel.value !== "custom";
    }
    function tick() {
      if (document.hidden) return;          // the countdown pauses in a background tab
      if (remaining > 0) remaining--;
      if (remaining <= 0 && !busy()) {
        clearInterval(timer);
        viewState.save();
        window.location.reload();
        return;
      }
      render();
    }
    function start() {
      clearInterval(timer);
      remaining = seconds;
      timer = setInterval(tick, 1000);
      render();
    }
    function stop() {
      clearInterval(timer);
      timer = null;
      render();
    }
    function setSeconds(n) {
      n = Math.round(n);
      if (!(n >= MIN)) n = MIN;
      if (n > MAX) n = MAX;
      seconds = n;
      P.store.set("autoRefreshInterval", String(n));
      if (customIn) customIn.value = n;
      if (active) start(); else render();
    }

    sel.value = presetFor(seconds);
    if (customIn) customIn.value = seconds;
    toggle.addEventListener("click", function () {
      active = !active;
      P.store.set("autoRefreshActive", active ? "true" : "false");
      if (active) start(); else stop();
    });
    sel.addEventListener("change", function () {
      if (sel.value === "custom") {
        render();
        if (customIn) { customIn.focus(); customIn.select(); }
        return;
      }
      setSeconds(parseInt(sel.value, 10));
      sel.blur();
    });
    if (customIn) {
      customIn.addEventListener("change", function () {
        var n = parseInt(customIn.value, 10);
        if (isNaN(n)) { customIn.value = seconds; return; }
        setSeconds(n);
      });
      customIn.addEventListener("keydown", function (e) {
        if (e.key === "Enter") { e.preventDefault(); customIn.blur(); }
        if (e.key === "Escape") { customIn.value = seconds; customIn.blur(); }
      });
    }
    if (active) start(); else render();
  };
})(window.PRSS = window.PRSS || {});
