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
      P.store.set("prss.sort", mode);
      ctx.board.dataset.sorted = mode === "manual" ? "false" : "true";
      var rows = ctx.feeds();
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
      rows.forEach(function (r) { ctx.list.appendChild(r); });
    }

    if (sel) {
      var saved = P.store.get("prss.sort");
      if (saved && sel.querySelector('option[value="' + saved + '"]')) sel.value = saved;
      sel.addEventListener("change", apply);
    }
    return {
      apply: apply,
      isManual: function () { return !sel || sel.value === "manual"; }
    };
  };
})(window.PRSS = window.PRSS || {});
