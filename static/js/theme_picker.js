// Settings, Appearance: palette (verdigris or standard) and mode (match the
// system, light or dark). Saved per browser, like the masthead button,
// and applied before paint by theme.js. The panel stays hidden without
// JavaScript, since there is nothing it could do.
(function (P) {
  "use strict";
  var root = document.documentElement;

  function apply(name, value) {
    var attr = name === "palette" ? "data-palette" : "data-theme";
    var keep = name === "palette" ? value === "standard" : value === "light" || value === "dark";
    if (keep) {
      root.setAttribute(attr, value);
      P.store.set(name, value);
    } else {
      root.removeAttribute(attr);
      P.store.del(name);
    }
  }

  function sync(panel) {
    var palette = root.getAttribute("data-palette") || "verdigris";
    var theme = root.getAttribute("data-theme") || "system";
    panel.querySelectorAll("input[type=radio]").forEach(function (input) {
      input.checked = input.value === (input.name === "palette" ? palette : theme);
    });
  }

  P.initThemePicker = function () {
    var panel = document.getElementById("appearance");
    if (!panel) return;
    panel.hidden = false;
    sync(panel);
    panel.addEventListener("change", function (e) {
      var input = e.target;
      if (input.type === "radio" && (input.name === "palette" || input.name === "theme")) apply(input.name, input.value);
    });
    document.addEventListener("prss:theme", function () { sync(panel); });
  };
})(window.PRSS = window.PRSS || {});
