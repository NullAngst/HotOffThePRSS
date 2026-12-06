// Feed form: showing the digest settings when "Collect them into a digest"
// is picked, and saving the browser's time zone with a digest time.
(function (P) {
  "use strict";

  P.initFeedFormDelivery = function () {
    var form = document.getElementById("feed-form");
    var fields = document.getElementById("digest-fields");
    if (!form || !fields) return;
    var tz = document.getElementById("digest-tz");
    var label = document.getElementById("digest-tz-label");

    function sync() {
      var picked = form.querySelector(".js-mode:checked");
      fields.hidden = !picked || picked.value !== "digest";
    }
    form.addEventListener("change", function (e) {
      if (e.target.classList.contains("js-mode")) sync();
    });
    // A digest time means this browser's local time, unless one was saved.
    if (tz && !tz.value) {
      try { tz.value = Intl.DateTimeFormat().resolvedOptions().timeZone || ""; } catch (e) { tz.value = ""; }
      if (label && tz.value) label.textContent = tz.value;
    }
    sync();
  };
})(window.PRSS = window.PRSS || {});
