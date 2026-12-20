// Runs before first paint so the page never flashes the wrong theme.
// "theme" is light, dark or unset (match the system), the same key as
// earlier versions. "palette" is standard or unset (verdigris).
(function () {
  try {
    var root = document.documentElement;
    var t = localStorage.getItem("theme");
    if (t === "dark" || t === "light") root.setAttribute("data-theme", t);
    if (localStorage.getItem("palette") === "standard") root.setAttribute("data-palette", "standard");
  } catch (e) { /* storage blocked: verdigris, following the OS setting */ }
})();
