// Service worker registration: makes the site installable and usable offline.
// Nothing here touches the poem.
(function () {
  'use strict';
  if ('serviceWorker' in navigator && (location.protocol === 'https:' || location.hostname === 'localhost')) {
    window.addEventListener('load', function () {
      navigator.serviceWorker.register('/sw.js').catch(function () {});
    });
  }
})();

// /wordlist: "Print the list" button (the print stylesheet keeps only the numbered list).
(function () {
  'use strict';
  var btn = document.getElementById('print-list');
  if (!btn || typeof window.print !== 'function') return;
  btn.hidden = false;
  btn.addEventListener('click', function () { window.print(); });
})();
