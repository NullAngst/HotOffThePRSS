// Dashboard: Check now without a page reload.
(function (P) {
  "use strict";
  P.dashboard = P.dashboard || {};

  P.dashboard.checkNow = function (ctx, live) {
    ctx.board.addEventListener("submit", function (e) {
      var form = e.target;
      if (!form.classList.contains("js-check")) return;
      e.preventDefault();
      var btn = form.querySelector("button");
      btn.classList.add("is-busy");
      btn.disabled = true;
      var feed = form.closest(".feed");
      live.setStatus(feed, "queued", "Queued");
      live.watch(feed && feed.dataset.id);
      P.post(form.action).then(function (res) {
        btn.classList.remove("is-busy");
        btn.disabled = false;
        // If the background request could not get through, fall back to a
        // normal form post: the browser handles redirects and sign-in pages.
        if (res.transport) { form.submit(); return; }
        if (!res.ok) { live.setStatus(feed, "error", res.error || "Could not queue the check"); return; }
        if (res.warning) live.setStatus(feed, "queued", "Queued; scheduler not running");
        live.schedulePoll(1500);
      });
    });
  };
})(window.PRSS = window.PRSS || {});
