// Destination rows (fields per service, add, remove, Send test), on the feed
// form and the Alerts page: every element with class js-dest-editor.
(function (P) {
  "use strict";

  P.initFeedFormDestinations = function () {
    document.querySelectorAll(".js-dest-editor").forEach(initEditor);
  };

  function initEditor(form) {
    var hooks = form.querySelector(".js-hooks");
    var tpl = form.querySelector(".js-hook-template");
    var types = {};
    try { types = JSON.parse(form.dataset.destTypes || "{}"); } catch (e) { types = {}; }

    // Show the fields the chosen service needs, with its own labels and help.
    function applyType(row) {
      var sel = row.querySelector(".js-dest-type");
      var meta = types[sel.value];
      if (!meta) return;
      row.dataset.type = sel.value;
      row.querySelectorAll(".hook-f").forEach(function (lab) {
        var spec = meta.fields[lab.dataset.field];
        lab.hidden = !spec;
        if (spec) {
          lab.querySelector(".js-flabel").textContent = spec[0];
          lab.querySelector("input").placeholder = spec[1];
        }
      });
      var help = row.querySelector(".js-dest-help");
      if (help) help.textContent = meta.help || "";
    }

    function sendTest(row, btn) {
      var out = row.querySelector(".hook-result");
      var val = function (n) { var i = row.querySelector('[name="dest_' + n + '"]'); return i ? i.value.trim() : ""; };
      out.className = "hook-result";
      out.textContent = "Sending a test message...";
      btn.disabled = true;
      P.post(form.dataset.testUrl, {
        type: val("type"), label: val("label"), url: val("url"), target: val("target"), token: val("token")
      }).then(function (res) {
        btn.disabled = false;
        out.className = "hook-result " + (res.ok ? "ok" : "bad");
        out.textContent = res.ok ? "Test message sent. Check the channel." : (res.error || "The test failed.");
      });
    }

    hooks.addEventListener("change", function (e) {
      if (!e.target.classList.contains("js-dest-type")) return;
      var row = e.target.closest(".hook-row");
      applyType(row);
      var res = row.querySelector(".hook-result");
      if (res) { res.textContent = ""; res.className = "hook-result"; }
    });
    form.querySelector(".js-add-hook").addEventListener("click", function () {
      var node = tpl.content.firstElementChild.cloneNode(true);
      hooks.appendChild(node);
      node.querySelector('select[name="dest_type"]').focus();
    });
    hooks.addEventListener("click", function (e) {
      var row = e.target.closest(".hook-row");
      if (!row) return;
      if (e.target.closest(".js-remove-hook")) {
        // The Alerts page may have no destination at all; a feed keeps one row.
        if (hooks.querySelectorAll(".hook-row").length > 1 || !form.matches("#feed-form")) {
          row.remove();
        } else {
          row.querySelectorAll("input, textarea").forEach(function (i) { i.value = ""; });
          applyType(row);
          row.querySelector(".hook-result").textContent = "";
        }
        return;
      }
      var testBtn = e.target.closest(".js-test-hook");
      if (testBtn) sendTest(row, testBtn);
    });
  }
})(window.PRSS = window.PRSS || {});
