// Counts page views and clicks in the operator's own Umami. No cookies, nothing stored in the browser.
// Umami's script is not loaded, because pages with passwords should not run outside code.
(function () {
  if (navigator.globalPrivacyControl || navigator.doNotTrack === '1' || /^\/embed\//.test(location.pathname)) return;
  var last = null;
  // the ID of a scale or of a shared chart is not sent
  function mask(path) { return path.replace(/\/+$/, '').replace(/^((?:\/en)?\/(?:app\/[^/]+|s))\/.*/, '$1') || '/'; }
  function post(extra) {
    var payload = {
      website: 'UMAMI_WEBSITE_ID', hostname: location.hostname, url: last,
      language: navigator.language, screen: screen.width + 'x' + screen.height
    };
    for (var k in extra) payload[k] = extra[k];
    fetch('UMAMI_URL' + '/api/send', {
      method: 'POST', keepalive: true, credentials: 'omit', referrerPolicy: 'no-referrer',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ type: 'event', payload: payload })
    }).catch(function () {});
  }
  function view() {
    var path = mask(location.pathname);
    if (path === last) return;
    var first = last === null, extra = {};
    last = path;
    if (first) {
      // of the query only campaign tags
      var query = location.search.slice(1).split('&').filter(function (p) { return /^utm_[a-z]+=/.test(p); }).join('&');
      if (query) extra.url = path + '?' + query;
      try {
        var from = new URL(document.referrer);
        if (from.origin !== location.origin) extra.referrer = from.origin + from.pathname;
      } catch (e) {}
    }
    post(extra);
  }
  // Names of scales and apiaries must not be sent. They are in links to a scale, in the choice of
  // an apiary, and in .sr-only texts; mark any other such button with data-private.
  function label(el, target) {
    if (el.closest('[data-private],[role=combobox],[role=option]') || /^(\/en)?\/app\/vaha$/.test(target)) return '';
    var copy = el.cloneNode(true);
    copy.querySelectorAll('.sr-only,.sr,svg').forEach(function (x) { x.remove(); });
    var img = copy.querySelector('img[alt]');
    return (copy.textContent.replace(/\s+/g, ' ').trim() || (img && img.alt) || '').slice(0, 40);
  }
  function click(e) {
    if (e.type === 'auxclick' && e.button !== 1) return;
    var el = e.target.closest && e.target.closest('a[href],button,summary,[role=option]');
    if (!el) return;
    var target = '';
    if (el.href) {
      var to = new URL(el.href);
      if (to.protocol !== 'https:' && to.protocol !== 'http:') target = to.protocol;
      else if (to.origin !== location.origin) target = to.host + to.pathname;
      else if (!/^\/api\//.test(to.pathname)) target = mask(to.pathname);
    }
    if (el.dataset.shop) {
      var part = el.closest('li[id]');
      post({ name: ('Obchod: ' + el.dataset.shop).slice(0, 50), data: { dil: part ? part.id : '', odkaz: target.slice(0, 200), partnersky: /sponsored/.test(el.rel) ? 'ano' : 'ne' } });
      return;
    }
    var text = label(el, target) || target;
    if (text) post({ name: ('Klik: ' + text).slice(0, 50), data: { cil: target.slice(0, 200) } });
  }
  var push = history.pushState, replace = history.replaceState;
  history.pushState = function () { push.apply(this, arguments); view(); };
  history.replaceState = function () { replace.apply(this, arguments); view(); };
  addEventListener('popstate', view);
  // captured first, so that the click belongs to the page it was made on
  addEventListener('click', click, true);
  addEventListener('auxclick', click, true);
  view();
})();
