// Dashboard: reordering feeds by dragging the handle, or with the arrow keys
// when it has focus. The order is saved on the server for everyone.
(function (P) {
  "use strict";
  P.dashboard = P.dashboard || {};

  function visibleSibling(row, dir) {
    var n = dir < 0 ? row.previousElementSibling : row.nextElementSibling;
    while (n && n.hidden) n = dir < 0 ? n.previousElementSibling : n.nextElementSibling;
    return n;
  }

  P.dashboard.reorder = function (ctx) {
    var list = ctx.list, board = ctx.board, moved = false, keyTimer = null;
    if (!list) return;

    function save() {
      var order = ctx.feeds().map(function (f) { return f.dataset.id; });
      ctx.feeds().forEach(function (f, i) { f.dataset.order = i; });
      P.post(board.dataset.reorderUrl, { order: order }).then(function (res) {
        if (!res.ok) window.alert(res.error || "Could not save the new order.");
      });
    }

    list.addEventListener("pointerdown", function (e) {
      var handle = e.target.closest(".drag");
      if (!handle || board.dataset.sorted === "true" || e.button !== 0) return;
      ctx.state.dragging = handle.closest(".feed");
      moved = false;
      handle.setPointerCapture(e.pointerId);
      ctx.state.dragging.classList.add("is-dragging");
      list.classList.add("dragging");
      e.preventDefault();
    });
    list.addEventListener("pointermove", function (e) {
      var row = ctx.state.dragging;
      if (!row) return;
      var prev = visibleSibling(row, -1), next = visibleSibling(row, 1);
      if (prev) {
        var pr = prev.getBoundingClientRect();
        if (e.clientY < pr.top + pr.height / 2) { list.insertBefore(row, prev); moved = true; return; }
      }
      if (next) {
        var nr = next.getBoundingClientRect();
        if (e.clientY > nr.top + nr.height / 2) { list.insertBefore(next, row); moved = true; }
      }
    });
    function endDrag() {
      var row = ctx.state.dragging;
      if (!row) return;
      row.classList.remove("is-dragging");
      list.classList.remove("dragging");
      ctx.state.dragging = null;
      if (moved) save();
    }
    list.addEventListener("pointerup", endDrag);
    list.addEventListener("pointercancel", endDrag);

    // Arrow keys skip rows hidden by a filter, like dragging does, so a row
    // never moves past feeds you can not see.
    list.addEventListener("keydown", function (e) {
      var handle = e.target.closest(".drag");
      if (!handle || board.dataset.sorted === "true") return;
      var row = handle.closest(".feed");
      var prev = visibleSibling(row, -1), next = visibleSibling(row, 1);
      if (e.key === "ArrowUp" && prev) {
        list.insertBefore(row, prev);
      } else if (e.key === "ArrowDown" && next) {
        list.insertBefore(row, next.nextElementSibling);
      } else { return; }
      e.preventDefault();
      handle.focus();
      clearTimeout(keyTimer);
      keyTimer = setTimeout(save, 600);
    });

    // One-time move of the old browser-only drag order onto the server.
    var legacy = P.store.get("feedSortOrder");
    if (legacy) {
      try {
        var ids = JSON.parse(legacy);
        var present = ctx.feeds().map(function (f) { return f.dataset.id; });
        ids = Array.isArray(ids) ? ids.filter(function (id) { return present.indexOf(id) !== -1; }) : [];
        if (ids.length > 1) {
          present.forEach(function (id) { if (ids.indexOf(id) === -1) ids.push(id); });
          ids.forEach(function (id) { list.appendChild(list.querySelector('.feed[data-id="' + id + '"]')); });
          save();
        }
      } catch (err) { /* unreadable legacy value, drop it */ }
      P.store.del("feedSortOrder");
      ["autoSortDate", "autoRefreshActive", "autoRefreshInterval"].forEach(P.store.del);
    }
  };
})(window.PRSS = window.PRSS || {});
