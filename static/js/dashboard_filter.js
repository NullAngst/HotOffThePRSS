// Dashboard: the All / Healthy / Needs attention / Paused chips and search.
(function (P) {
  "use strict";
  P.dashboard = P.dashboard || {};

  P.dashboard.filter = function (ctx) {
    var search = document.getElementById("feed-search");
    var emptyFilter = document.getElementById("empty-filter");
    var current = "all";

    function apply() {
      var q = search ? search.value.trim().toLowerCase() : "";
      var shown = 0;
      ctx.feeds().forEach(function (f) {
        var active = f.dataset.active === "true";
        var attn = f.dataset.attention === "true";
        var okFilter = current === "all" ||
          (current === "paused" && !active) ||
          (current === "attention" && attn) ||
          (current === "ok" && active && !attn);
        var okSearch = !q || f.dataset.name.indexOf(q) !== -1 || f.dataset.url.indexOf(q) !== -1;
        var hide = !(okFilter && okSearch);
        if (f.hidden !== hide) f.hidden = hide;
        if (!hide) shown++;
      });
      var hideEmpty = shown !== 0 || ctx.feeds().length === 0;
      if (emptyFilter && emptyFilter.hidden !== hideEmpty) emptyFilter.hidden = hideEmpty;
    }

    document.querySelectorAll(".chip[data-filter]").forEach(function (chip) {
      chip.addEventListener("click", function () {
        current = chip.dataset.filter;
        document.querySelectorAll(".chip[data-filter]").forEach(function (c) {
          c.setAttribute("aria-pressed", c === chip ? "true" : "false");
        });
        apply();
      });
    });
    if (search) search.addEventListener("input", apply);
    var clear = document.getElementById("clear-filters");
    if (clear) clear.addEventListener("click", function () {
      if (search) search.value = "";
      document.querySelector('.chip[data-filter="all"]').click();
    });

    return {
      apply: apply,
      current: function () { return current; },
      query: function () { return search ? search.value : ""; },
      restore: function (name, q) {
        if (search && typeof q === "string") search.value = q;
        var chip = document.querySelector('.chip[data-filter="' + name + '"]');
        if (chip) chip.click(); else apply();
      }
    };
  };
})(window.PRSS = window.PRSS || {});
