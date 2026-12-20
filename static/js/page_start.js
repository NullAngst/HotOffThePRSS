// Loaded last. Owns the order every page feature starts in; each feature
// lives in its own file and only starts when its part of the page exists.
(function (P) {
  "use strict";
  P.initThemeToggle();
  P.initThemePicker();
  P.initNoticeClose();
  P.initConfirmSubmit();
  P.initAutoSubmit();
  P.initRelativeTimes();
  P.initDashboard();
  P.initBulkEdit();
  P.initFeedFormDestinations();
  P.initFeedFormSources();
  P.initFeedFormDelivery();
})(window.PRSS = window.PRSS || {});
