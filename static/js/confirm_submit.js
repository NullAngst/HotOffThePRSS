// Forms with data-confirm ask before submitting (delete, restore).
(function (P) {
  "use strict";
  P.initConfirmSubmit = function () {
    document.addEventListener("submit", function (e) {
      var msg = e.target.getAttribute("data-confirm");
      if (msg && !window.confirm(msg)) e.preventDefault();
    }, true);
  };
})(window.PRSS = window.PRSS || {});
