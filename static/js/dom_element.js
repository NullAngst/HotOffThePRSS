// Creating elements with text set safely (never innerHTML).
(function (P) {
  "use strict";
  P.el = function (tag, cls, text) {
    var n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  };
})(window.PRSS = window.PRSS || {});
