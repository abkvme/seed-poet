// Seed Poet /last-word: lists every valid final BIP39 word for 11 or 23 words.
// The words are read from the text box and checked right here, in this page.
// Nothing is sent (the site's Content-Security-Policy has connect-src 'none'),
// stored or put in the URL. The box and the result are wiped after the time
// limit, on "Clear now", and whenever the page is left.
(function () {
  'use strict';

  var box = document.getElementById('lastword');
  if (!box || !window.SeedPoet || !window.SeedPoetData) return;

  var $ = function (id) { return document.getElementById(id); };
  var input = $('lw-input');
  var runBtn = $('lw-run');
  var clearBtn = $('lw-clear');
  var status = $('lw-status');
  var result = $('lw-result');
  var list = $('lw-list');
  var count = $('lw-count');
  var ttl = parseInt(box.getAttribute('data-ttl'), 10) || 900;
  var expiresAt = 0;
  var ticker = 0;
  var bip39 = String(window.SeedPoetData.bip39).split(' ');

  box.hidden = false;
  var nojs = $('lw-nojs');
  if (nojs) nojs.hidden = true;

  function setStatus(msg, bad) {
    status.textContent = msg;
    status.className = bad ? 'poem-status expired' : 'poem-status';
  }

  function wipe(msg) {
    input.value = '';
    while (list.firstChild) list.removeChild(list.firstChild);
    result.hidden = true;
    count.textContent = '';
    expiresAt = 0;
    if (ticker) { clearInterval(ticker); ticker = 0; }
    setStatus(msg || '', false);
  }

  function tick() {
    if (!expiresAt) return;
    if (Date.now() >= expiresAt) wipe('Time is up: the words were removed from this page.');
  }

  function arm() {
    expiresAt = Date.now() + ttl * 1000;
    if (!ticker) ticker = setInterval(tick, 1000);
  }

  function run() {
    var words = input.value.toLowerCase().split(/[^a-z]+/).filter(Boolean);
    arm();
    if (words.length !== 11 && words.length !== 23) {
      result.hidden = true;
      setStatus('Enter 11 words (for a 12-word phrase) or 23 words (for 24). You entered ' + words.length + '.', true);
      return;
    }
    var r = window.SeedPoet.finalWords(window.SeedPoetData, words);
    words = null;
    if (r.error) {
      result.hidden = true;
      setStatus(r.error.replace(/^bip39: /, '').replace(/^"(.*)" is not/, 'One word is not') + '. Check the spelling: every word must be on the BIP39 English list.', true);
      return;
    }
    while (list.firstChild) list.removeChild(list.firstChild);
    r.words.forEach(function (w) {
      var li = document.createElement('li');
      var n = document.createElement('span');
      n.className = 'n';
      n.textContent = String(bip39.indexOf(w) + 1);
      var c = document.createElement('b');
      c.className = 'c';
      c.textContent = w.slice(0, 4);
      li.appendChild(n);
      li.appendChild(document.createTextNode(' '));
      li.appendChild(c);
      li.appendChild(document.createTextNode(w.slice(4)));
      list.appendChild(li);
    });
    count.textContent = String(r.words.length);
    result.hidden = false;
    setStatus('Checked on this device. Nothing was sent or stored.', false);
  }

  input.addEventListener('input', arm);
  runBtn.addEventListener('click', function (e) { e.preventDefault(); run(); });
  clearBtn.addEventListener('click', function (e) {
    e.preventDefault();
    wipe('Cleared. Nothing was stored.');
  });

  // Leaving the page always removes the words, so Back or history never shows them.
  window.addEventListener('pagehide', function () { wipe(); });
  window.addEventListener('pageshow', function (e) { if (e.persisted) wipe(); });
  document.addEventListener('visibilitychange', tick);
  window.addEventListener('focus', tick);
  wipe();
})();
