// The close button on flash messages.
(function (P) {
  "use strict";
  P.initNoticeClose = function () {
    document.addEventListener("click", function (e) {
      var close = e.target.closest(".notice-close");
      if (close) close.closest(".notice").remove();
    });
  };
})(window.PRSS = window.PRSS || {});
