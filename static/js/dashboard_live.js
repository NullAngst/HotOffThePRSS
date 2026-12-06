// Dashboard: polling /api/status and updating rows, counts, the scheduler
// badge and the Recent deliveries log in place.
(function (P) {
  "use strict";
  P.dashboard = P.dashboard || {};
  var LOG_ROWS = 40;
  var GLYPHS = {
    ok: '<circle cx="8" cy="8" r="5"/>',
    redirected: '<path d="M8 2.5 13.5 8 8 13.5 2.5 8z"/>',
    error: '<rect x="3" y="3" width="10" height="10" rx="1.5"/><path class="knock" d="M5.8 5.8l4.4 4.4M10.2 5.8l-4.4 4.4"/>',
    checking: '<circle class="spin" cx="8" cy="8" r="5"/>',
    queued: '<circle class="spin" cx="8" cy="8" r="5"/>',
    paused: '<path d="M5.5 3.5v9M10.5 3.5v9"/>',
    pending: '<circle class="ring" cx="8" cy="8" r="5"/>'
  };

  P.dashboard.live = function (ctx) {
    var logEl = document.getElementById("delivery-log");
    var pollTimer = null;

    function setStatus(feed, status, label) {
      if (!feed) return;
      feed.dataset.status = status;
      var pill = feed.querySelector(".status");
      pill.dataset.status = status;
      pill.querySelector("svg").innerHTML = GLYPHS[status] || GLYPHS.pending;   // fixed markup only
      var lab = pill.querySelector(".status-label");
      lab.textContent = label;
      lab.title = label;
    }

    function setTime(node, ts) {
      if (!node) return;
      node.setAttribute("data-ts", ts || "");
      node.textContent = ts ? P.ago(ts, node.hasAttribute("data-future")) : "";
      if (ts) node.setAttribute("datetime", new Date(ts * 1000).toISOString());
    }

    function updateFeed(v) {
      var feed = ctx.list && ctx.list.querySelector('.feed[data-id="' + v.id + '"]');
      if (!feed) return;
      setStatus(feed, v.status, v.label);
      if (typeof v.active === "boolean") feed.dataset.active = v.active ? "true" : "false";
      feed.dataset.attention = v.attention ? "true" : "false";
      feed.dataset.post = v.last_post_time || 0;
      var checked = feed.querySelector('[data-field="last_checked"]');
      setTime(checked, v.last_checked);
      if (!v.last_checked && checked) checked.textContent = "never";
      var ps = feed.querySelector('[data-field="last_post_status"]');
      ps.textContent = v.last_post_status || "Nothing posted yet";
      ps.title = ps.textContent;
      ps.classList.toggle("is-bad", !!v.delivery_failing);
      setTime(feed.querySelector('[data-field="last_post_time"]'), v.last_post_time);
      var nextT = feed.querySelector('time[data-future]:not([data-field="digest_next"])');
      if (nextT && v.next_check) setTime(nextT, v.next_check);
      if (v.digest) {
        setTime(feed.querySelector('[data-field="digest_next"]'), v.digest_next);
        var waiting = feed.querySelector('[data-field="digest_waiting"]');
        if (waiting) waiting.textContent = v.digest_waiting;
      }
    }

    function updateCounts() {
      var c = { all: 0, ok: 0, attention: 0, paused: 0 };
      ctx.feeds().forEach(function (f) {
        c.all++;
        var active = f.dataset.active === "true", attn = f.dataset.attention === "true";
        if (!active) c.paused++;
        if (attn) c.attention++;
        if (active && !attn) c.ok++;
      });
      Object.keys(c).forEach(function (k) {
        var n = document.querySelector('[data-count="' + k + '"]');
        if (n) n.textContent = c[k];
      });
      var attnChip = document.querySelector(".chip-attn");
      if (attnChip) attnChip.dataset.zero = c.attention === 0 ? "true" : "false";
    }

    function updateScheduler(s) {
      var p = document.getElementById("press-state");
      if (!p || !s) return;
      p.dataset.state = s.state;
      p.title = s.label + (s.age != null ? " (last heartbeat " + Math.round(s.age) + "s ago)" : "");
      p.querySelector(".press-label").textContent = s.label;
    }

    function logItem(d) {
      var li = P.el("li", "log-item is-new" + (d.ok ? "" : " is-bad"));
      var t = P.el("time");
      t.setAttribute("data-ts", d.ts);
      t.textContent = P.ago(d.ts);
      var body = P.el("div", "log-body");
      var title;
      if (d.link && /^https?:\/\//i.test(d.link)) {
        title = P.el("a", null, d.title);
        title.href = d.link;
        title.rel = "noopener noreferrer";
        title.target = "_blank";
      } else {
        title = P.el("span", "log-title", d.title);
      }
      body.appendChild(title);
      body.appendChild(P.el("small", null, d.feed_name + " to " + d.webhook_label + (d.ok ? "" : ": " + d.status)));
      li.appendChild(t);
      li.appendChild(body);
      return li;
    }

    function updateLog(items) {
      if (!logEl || !items || !items.length) return;
      var lastId = parseInt(logEl.dataset.lastId, 10) || 0;
      var fresh = items.filter(function (d) { return d.id > lastId; }).reverse();
      if (!fresh.length) return;
      var empty = logEl.querySelector(".log-empty");
      if (empty) empty.remove();
      fresh.forEach(function (d) { logEl.insertBefore(logItem(d), logEl.firstChild); });
      logEl.dataset.lastId = items[0].id;
      while (logEl.children.length > LOG_ROWS) logEl.lastElementChild.remove();
    }

    function poll() {
      if (document.hidden) { schedulePoll(10000); return; }
      fetch(ctx.board.dataset.statusUrl, { credentials: "same-origin", headers: { "X-Requested-With": "fetch" } })
        .then(function (r) {
          if (r.status === 401) { window.location.reload(); return null; }
          return r.ok ? r.json() : null;
        })
        .then(function (data) {
          if (!data) { schedulePoll(20000); return; }
          data.feeds.forEach(updateFeed);
          updateCounts();
          updateScheduler(data.scheduler);
          updateLog(data.deliveries);
          ctx.afterLiveUpdate();
          var busy = data.feeds.some(function (f) { return f.status === "checking" || f.status === "queued"; });
          schedulePoll(busy ? 2500 : 10000);
        })
        .catch(function () { schedulePoll(20000); });
    }

    function schedulePoll(ms) {
      clearTimeout(pollTimer);
      pollTimer = setTimeout(poll, ms);
    }

    document.addEventListener("visibilitychange", function () { if (!document.hidden) schedulePoll(200); });
    return { setStatus: setStatus, updateCounts: updateCounts, schedulePoll: schedulePoll };
  };
})(window.PRSS = window.PRSS || {});
