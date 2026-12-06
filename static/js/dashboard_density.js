// Dashboard: compact rows (same localStorage key as earlier versions).
(function (P) {
  "use strict";
  P.dashboard = P.dashboard || {};

  P.dashboard.density = function (ctx) {
    var btn = document.getElementById("density-toggle");
    function apply(on) {
      ctx.board.classList.toggle("compact", on);
      if (btn) btn.setAttribute("aria-pressed", on ? "true" : "false");
    }
    apply(P.store.get("compactMode") === "true");
    if (btn) btn.addEventListener("click", function () {
      var on = !ctx.board.classList.contains("compact");
      P.store.set("compactMode", on ? "true" : "false");
      apply(on);
    });
  };
})(window.PRSS = window.PRSS || {});
