// Dashboard: the Order menu. "Your order" is the saved server-side order,
// which dragging changes.
(function (P) {
  "use strict";
  P.dashboard = P.dashboard || {};
  var RANK = { error: 0, redirected: 1, queued: 2, checking: 2, pending: 3, ok: 4, paused: 5 };

  P.dashboard.sort = function (ctx) {
    var sel = document.getElementById("feed-sort");

    function apply() {
      if (!ctx.list || !sel) return;
      var mode = sel.value;
      var sorted = mode === "manual" ? "false" : "true";
      if (ctx.board.dataset.sorted !== sorted) ctx.board.dataset.sorted = sorted;
      var current = ctx.feeds();
      var rows = current.slice();
      rows.sort(function (a, b) {
        if (mode === "name") return a.dataset.name.localeCompare(b.dataset.name);
        if (mode === "post") return (parseFloat(b.dataset.post) || 0) - (parseFloat(a.dataset.post) || 0);
        if (mode === "status") {
          var ra = a.dataset.attention === "true" ? -1 : RANK[a.dataset.status];
          var rb = b.dataset.attention === "true" ? -1 : RANK[b.dataset.status];
          if (ra !== rb) return ra - rb;
        }
        return a.dataset.order - b.dataset.order;
      });
      // Moving rows makes the browser lay out the whole list again, so rows
      // are only moved when the order really changed. Live updates call
      // this every few seconds.
      if (rows.every(function (r, i) { return r === current[i]; })) return;
      rows.forEach(function (r) { ctx.list.appendChild(r); });
    }

    if (sel) {
      var saved = P.store.get("prss.sort");
      if (saved && sel.querySelector('option[value="' + saved + '"]')) sel.value = saved;
      sel.addEventListener("change", function () {
        P.store.set("prss.sort", sel.value);
        apply();
      });
    }
    return {
      apply: apply,
      isManual: function () { return !sel || sel.value === "manual"; }
    };
  };
})(window.PRSS = window.PRSS || {});
