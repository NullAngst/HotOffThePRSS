// Dashboard: opening a feed's detail row.
(function (P) {
  "use strict";
  P.dashboard = P.dashboard || {};

  P.dashboard.expand = function (ctx) {
    ctx.board.addEventListener("click", function (e) {
      var btn = e.target.closest(".expand");
      if (!btn) return;
      var detail = document.getElementById(btn.getAttribute("aria-controls"));
      var open = btn.getAttribute("aria-expanded") !== "true";
      btn.setAttribute("aria-expanded", open ? "true" : "false");
      detail.hidden = !open;
      if (open) P.refreshTimes(detail);
    });
    return {
      openIds: function () {
        return Array.prototype.slice.call(ctx.board.querySelectorAll('.expand[aria-expanded="true"]'))
          .map(function (b) { var f = b.closest(".feed"); return f && f.dataset.id; })
          .filter(Boolean);
      },
      open: function (id) {
        var f = ctx.list && ctx.list.querySelector('.feed[data-id="' + id + '"]');
        var b = f && f.querySelector(".expand");
        if (b && b.getAttribute("aria-expanded") !== "true") b.click();
      }
    };
  };
})(window.PRSS = window.PRSS || {});
