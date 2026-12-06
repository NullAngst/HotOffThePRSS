// Dashboard: carrying the filter, search, open rows and scroll position
// across an auto-refresh reload.
(function (P) {
  "use strict";
  P.dashboard = P.dashboard || {};
  var KEY = "prss.view";

  P.dashboard.viewState = function (filter, expand) {
    return {
      save: function () {
        try {
          sessionStorage.setItem(KEY, JSON.stringify({
            filter: filter.current(), q: filter.query(), open: expand.openIds(), y: window.scrollY
          }));
        } catch (e) { /* storage blocked: reload without restoring */ }
      },
      restore: function () {
        var v = null;
        try { v = JSON.parse(sessionStorage.getItem(KEY) || "null"); sessionStorage.removeItem(KEY); } catch (e) { v = null; }
        if (!v) return;
        filter.restore(v.filter, v.q);
        (v.open || []).forEach(expand.open);
        if (v.y) window.scrollTo(0, v.y);
      }
    };
  };
})(window.PRSS = window.PRSS || {});
