// Edit all: selecting feeds by interval group, name filter and select all.
(function (P) {
  "use strict";

  P.initBulkEdit = function () {
    var form = document.getElementById("bulk-form");
    if (!form) return;
    var items = Array.prototype.slice.call(form.querySelectorAll("#bulk-list li"));
    var boxes = function () { return items.map(function (li) { return li.querySelector("input"); }); };
    var count = document.getElementById("bulk-count");
    var submit = document.getElementById("bulk-submit");
    var search = document.getElementById("bulk-search");
    var toggle = document.getElementById("bulk-change-interval");
    var intervalRow = document.getElementById("bulk-interval");
    var chips = Array.prototype.slice.call(form.querySelectorAll(".js-pick-interval"));

    function update() {
      var n = boxes().filter(function (b) { return b.checked; }).length;
      count.textContent = n + " of " + items.length + " selected";
      submit.textContent = n ? "Apply to " + n + " feed" + (n === 1 ? "" : "s") : "Apply";
      submit.disabled = n === 0;
      chips.forEach(function (c) {
        var group = items.filter(function (li) { return li.dataset.seconds === c.dataset.seconds; });
        var all = group.length && group.every(function (li) { return li.querySelector("input").checked; });
        c.setAttribute("aria-pressed", all ? "true" : "false");
      });
    }
    function syncInterval() {
      intervalRow.querySelectorAll("input, select").forEach(function (i) { i.disabled = !toggle.checked; });
    }
    function visible() { return items.filter(function (li) { return !li.hidden; }); }
    function setVisible(checked) {
      visible().forEach(function (li) { li.querySelector("input").checked = checked; });
      update();
    }

    form.addEventListener("change", function (e) {
      if (e.target === toggle) syncInterval();
      update();
    });
    chips.forEach(function (c) {
      c.addEventListener("click", function (e) {
        items.forEach(function (li) {
          var input = li.querySelector("input");
          if (li.dataset.seconds === c.dataset.seconds) input.checked = true;
          else if (!e.shiftKey) input.checked = false;
        });
        update();
      });
    });
    document.getElementById("bulk-all").addEventListener("click", function () { setVisible(true); });
    document.getElementById("bulk-none").addEventListener("click", function () { setVisible(false); });
    search.addEventListener("input", function () {
      var q = search.value.trim().toLowerCase();
      items.forEach(function (li) { li.hidden = !!q && li.dataset.text.indexOf(q) === -1; });
    });
    syncInterval();
    update();
  };
})(window.PRSS = window.PRSS || {});
