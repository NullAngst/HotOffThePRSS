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

  P.refreshTimes = function (scope) {
    (scope || document).querySelectorAll("time[data-ts]").forEach(function (t) {
      var ts = parseFloat(t.getAttribute("data-ts"));
      if (!ts) return;
      t.textContent = P.ago(ts, t.hasAttribute("data-future"));
      t.title = new Date(ts * 1000).toLocaleString();
    });
  };

  P.initRelativeTimes = function () {
    P.refreshTimes();
    setInterval(P.refreshTimes, 20000);
  };
})(window.PRSS = window.PRSS || {});
