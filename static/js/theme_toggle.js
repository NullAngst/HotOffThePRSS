// The light/dark button. theme.js applies the saved choice before paint.
(function (P) {
  "use strict";
  P.initThemeToggle = function () {
    var btn = document.getElementById("theme-toggle");
    if (!btn) return;
    var root = document.documentElement;
    btn.addEventListener("click", function () {
      var current = root.getAttribute("data-theme") ||
        (window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
      var next = current === "dark" ? "light" : "dark";
      root.setAttribute("data-theme", next);
      P.store.set("theme", next);
      // Lets the Appearance panel in Settings show the new choice.
      document.dispatchEvent(new CustomEvent("prss:theme"));
    });
  };
})(window.PRSS = window.PRSS || {});
