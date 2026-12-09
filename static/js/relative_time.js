// "5m ago" and "in 2h" for every <time data-ts>, kept current.
(function (P) {
  "use strict";
  var UNITS = [[86400, "d"], [3600, "h"], [60, "m"]];

  P.ago = function (ts, future) {
    if (!ts) return "never";
    var d = future ? ts - Date.now() / 1000 : Date.now() / 1000 - ts;
    if (d < 0) return future ? "due now" : "just now";
    for (var i = 0; i < UNITS.length; i++) {
      if (d >= UNITS[i][0]) {
        var n = Math.floor(d / UNITS[i][0]) + UNITS[i][1];
        return future ? "in " + n : n + " ago";
      }
    }
    return future ? "in under a minute" : "just now";
  };

  // One formatter for every tooltip; toLocaleString() sets up a new one on
  // each call. Same fields as toLocaleString() shows by default.
  var full = null;
  function fullDate(ts) {
    try {
      full = full || new Intl.DateTimeFormat(undefined, {
        year: "numeric", month: "numeric", day: "numeric",
        hour: "numeric", minute: "numeric", second: "numeric"
      });
      return full.format(new Date(ts * 1000));
    } catch (e) {
      return new Date(ts * 1000).toLocaleString();
    }
  }

  // Touches only what changed: the tooltip when the time itself changes,
  // the text when "5m ago" becomes "6m ago".
  P.refreshTimes = function (scope) {
    (scope || document).querySelectorAll("time[data-ts]").forEach(function (t) {
      var raw = t.getAttribute("data-ts");
      var ts = parseFloat(raw);
      if (!ts) return;
      var text = P.ago(ts, t.hasAttribute("data-future"));
      if (t.textContent !== text) t.textContent = text;
      if (t.getAttribute("data-titled") !== raw) {
        t.title = fullDate(ts);
        t.setAttribute("data-titled", raw);
      }
    });
  };

  P.initRelativeTimes = function () {
    P.refreshTimes();
    setInterval(P.refreshTimes, 20000);
  };
})(window.PRSS = window.PRSS || {});
