// localStorage that never throws when storage is blocked.
(function (P) {
  "use strict";
  P.store = {
    get: function (k) { try { return localStorage.getItem(k); } catch (e) { return null; } },
    set: function (k, v) { try { localStorage.setItem(k, v); } catch (e) { /* ignore */ } },
    del: function (k) { try { localStorage.removeItem(k); } catch (e) { /* ignore */ } }
  };
})(window.PRSS = window.PRSS || {});
