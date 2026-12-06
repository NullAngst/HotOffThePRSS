// Dashboard wiring. This file owns the order the dashboard features start
// in and what they share; each feature lives in its own dashboard_*.js.
(function (P) {
  "use strict";

  P.initDashboard = function () {
    var board = document.getElementById("board");
    if (!board) return;
    var list = document.getElementById("feed-list");
    var d = P.dashboard;
    var ctx = {
      board: board,
      list: list,
      feeds: function () { return list ? Array.prototype.slice.call(list.querySelectorAll(".feed")) : []; },
      state: { dragging: null }
    };

    var filter = d.filter(ctx);
    var sort = d.sort(ctx);
    d.density(ctx);
    var expand = d.expand(ctx);
    ctx.afterLiveUpdate = function () {
      filter.apply();
      if (!sort.isManual() && !ctx.state.dragging) sort.apply();
    };
    var live = d.live(ctx);
    d.checkNow(ctx, live);
    d.reorder(ctx);
    var viewState = d.viewState(filter, expand);

    live.updateCounts();
    sort.apply();
    filter.apply();
    viewState.restore();
    d.autoRefresh(ctx, viewState);
    live.schedulePoll(10000);
  };
})(window.PRSS = window.PRSS || {});
