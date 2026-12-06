// Feed form: source address rows and Preview.
(function (P) {
  "use strict";

  P.initFeedFormSources = function () {
    var form = document.getElementById("feed-form");
    if (!form) return;
    var sources = document.getElementById("sources");
    var tpl = document.getElementById("source-template");
    var nameInput = document.getElementById("feed-name");

    function rows() { return Array.prototype.slice.call(sources.querySelectorAll(".source-row")); }
    function renumber() {
      var all = rows();
      all.forEach(function (row, i) {
        row.querySelector(".js-src-label").textContent = all.length === 1 ? "Feed address" : "Source " + (i + 1);
        row.querySelector(".js-src-url").required = i === 0;
        row.querySelector(".js-remove-source").hidden = all.length === 1;
      });
    }

    function showPreview(box, urlInput, res) {
      box.appendChild(P.el("h4", null, (res.title || "Untitled feed") + ", " + res.count + " article" + (res.count === 1 ? "" : "s")));
      if (res.redirected_to) {
        var p = P.el("p", null, "This address redirects to " + res.redirected_to + ". ");
        var use = P.el("button", "linklike", "Use that address instead");
        use.type = "button";
        use.addEventListener("click", function () { urlInput.value = res.redirected_to; p.remove(); });
        p.appendChild(use);
        box.appendChild(p);
      }
      var ol = P.el("ol");
      res.items.forEach(function (it) {
        var li = P.el("li", null, it.title);
        if (it.published) li.appendChild(P.el("small", null, P.ago(it.published)));
        ol.appendChild(li);
      });
      box.appendChild(ol);
      if (!nameInput.value.trim() && res.title) nameInput.value = res.title;
    }

    function preview(row) {
      var urlInput = row.querySelector(".js-src-url");
      var btn = row.querySelector(".js-preview");
      var box = row.querySelector(".js-preview-box");
      var ck = document.getElementById("feed-cookies"), ua = document.getElementById("feed-ua");
      box.hidden = false;
      box.className = "preview js-preview-box";
      box.textContent = "Loading the feed...";
      btn.disabled = true;
      P.post(form.dataset.previewUrl, {
        url: urlInput.value.trim(), cookies: ck ? ck.value : "", user_agent: ua ? ua.value : ""
      }).then(function (res) {
        btn.disabled = false;
        box.textContent = "";
        if (!res.ok) {
          box.className = "preview bad js-preview-box";
          box.textContent = res.error || "The feed could not be loaded.";
          return;
        }
        showPreview(box, urlInput, res);
      });
    }

    document.getElementById("add-source").addEventListener("click", function () {
      var node = tpl.content.firstElementChild.cloneNode(true);
      sources.appendChild(node);
      renumber();
      node.querySelector(".js-src-url").focus();
    });
    sources.addEventListener("click", function (e) {
      var row = e.target.closest(".source-row");
      if (!row) return;
      if (e.target.closest(".js-remove-source")) {
        if (rows().length > 1) row.remove();
        renumber();
        return;
      }
      if (e.target.closest(".js-preview")) preview(row);
    });
    renumber();
  };
})(window.PRSS = window.PRSS || {});
