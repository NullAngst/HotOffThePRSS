// Selects inside .js-autosubmit save on change (the role picker).
(function (P) {
  "use strict";
  P.initAutoSubmit = function () {
    document.querySelectorAll(".js-autosubmit select").forEach(function (s) {
      s.addEventListener("change", function () { s.form.submit(); });
    });
  };
})(window.PRSS = window.PRSS || {});
