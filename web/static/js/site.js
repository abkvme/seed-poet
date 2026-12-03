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

// /wordlist "Find a word": number, 4-letter code or word -> word, number and code.
// Looks up the numbered list already on this page. Nothing is sent (CSP has
// connect-src 'none'), stored or put in the URL; the box is wiped after the time
// limit, on "Clear now" and whenever the page is left.
(function () {
  'use strict';
  var box = document.getElementById('find');
  if (!box) return;
  var $ = function (id) { return document.getElementById(id); };
  var input = $('wf-input');
  var zero = $('wf-zero');
  var status = $('wf-status');
  var result = $('wf-result');
  var wordEl = $('wf-word');
  var info = $('wf-info');
  var rows = Array.prototype.slice.call(document.querySelectorAll('ol.word-index li'));
  var words = rows.map(function (li) {
    var c = li.querySelector('.c');
    var rest = c && c.nextSibling && c.nextSibling.nodeType === 3 ? c.nextSibling.textContent : '';
    return c ? (c.textContent + rest).trim() : '';
  });
  if (words.length !== 2048) return;
  var ttl = parseInt(box.getAttribute('data-ttl'), 10) || 900;
  var expiresAt = 0;
  var ticker = 0;
  var hit = -1;

  box.hidden = false;

  function bin11(i) {
    var s = i.toString(2);
    return '00000000000'.slice(s.length) + s;
  }

  function setStatus(msg, bad) {
    status.textContent = msg;
    status.className = bad ? 'poem-status expired' : 'poem-status';
  }

  function unmark() {
    if (hit >= 0) rows[hit].classList.remove('hit');
    hit = -1;
  }

  function wipe(msg) {
    input.value = '';
    wordEl.textContent = '';
    info.textContent = '';
    result.hidden = true;
    unmark();
    expiresAt = 0;
    if (ticker) { clearInterval(ticker); ticker = 0; }
    setStatus(msg || '', false);
  }

  function tick() {
    if (expiresAt && Date.now() >= expiresAt) wipe('Time is up: the box was emptied.');
  }

  function arm() {
    expiresAt = Date.now() + ttl * 1000;
    if (!ticker) ticker = setInterval(tick, 1000);
  }

  function fail(msg) {
    unmark();
    result.hidden = true;
    setStatus(msg, true);
  }

  function find() {
    var q = input.value.trim().toLowerCase();
    arm();
    if (!q) return fail('Type a number, an 11-digit binary, a 4-letter code or a word.');
    if (/\s/.test(q)) return fail('One entry at a time: type a single number, code or word.');
    var i = -1;
    var how = '';
    if (/^[01]{11}$/.test(q)) {
      i = parseInt(q, 2);
      how = ' (read as 11-bit binary)';
    } else if (/^\d+$/.test(q)) {
      var n = parseInt(q, 10);
      i = zero.checked ? n : n - 1;
      if (i < 0 || i > 2047) {
        return fail(zero.checked ? 'Software indexes run from 0 to 2047.'
          : (n === 0 ? 'Numbers here start at 1. For a software index, tick "count from 0".' : 'Numbers run from 1 to 2048.'));
      }
    } else if (/^[a-z]+$/.test(q)) {
      i = words.indexOf(q);
      if (i < 0 && q.length >= 3) {
        var c = q.slice(0, 4);
        for (var k = 0; k < words.length; k++) {
          if (words[k].slice(0, 4) === c) { i = k; break; }
        }
        if (i >= 0 && q !== c) how = ' (matched by its first 4 letters, ' + c + ')';
      }
      if (i < 0) return fail('No BIP39 word has the code "' + q.slice(0, 4) + '". Check the letters: every word is known by its first 4.');
    } else {
      return fail('Use digits for a number or letters for a code or word.');
    }
    var w = words[i];
    unmark();
    hit = i;
    rows[i].classList.add('hit');
    wordEl.textContent = w;
    info.textContent = 'is number ' + (i + 1) + ' of 2048 (software index ' + i + '), 4-letter code ' + w.slice(0, 4) + ', binary ' + bin11(i) + how + '.';
    result.hidden = false;
    setStatus('Looked up on this page. Nothing was sent or stored.', false);
  }

  input.addEventListener('input', arm);
  input.addEventListener('keydown', function (e) {
    if (e.key === 'Enter') { e.preventDefault(); find(); }
  });
  $('wf-run').addEventListener('click', function (e) { e.preventDefault(); find(); });
  $('wf-show').addEventListener('click', function (e) {
    e.preventDefault();
    if (hit >= 0) rows[hit].scrollIntoView({ block: 'center' });
  });
  $('wf-clear').addEventListener('click', function (e) {
    e.preventDefault();
    wipe('Cleared. Nothing was stored.');
  });
  window.addEventListener('pagehide', function () { wipe(); });
  window.addEventListener('pageshow', function (e) { if (e.persisted) wipe(); });
  document.addEventListener('visibilitychange', tick);
  window.addEventListener('focus', tick);
  wipe();
})();
