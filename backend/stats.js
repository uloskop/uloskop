// Counts page views in the operator's own Umami. No cookies, nothing stored in the browser.
// Umami's script is not loaded, because pages with passwords should not run outside code.
(function () {
  if (navigator.globalPrivacyControl || navigator.doNotTrack === '1' || /^\/embed\//.test(location.pathname)) return;
  var last = null;
  function send() {
    // the ID of a scale or of a shared chart is not sent, and of the query only campaign tags
    var path = location.pathname.replace(/\/+$/, '').replace(/^((?:\/en)?\/(?:app\/[^/]+|s))\/.*/, '$1') || '/';
    if (path === last) return;
    var first = last === null, referrer = '';
    last = path;
    var query = first ? location.search.slice(1).split('&').filter(function (p) { return /^utm_[a-z]+=/.test(p); }).join('&') : '';
    try {
      var from = new URL(document.referrer);
      if (first && from.origin !== location.origin) referrer = from.origin + from.pathname;
    } catch (e) {}
    fetch('UMAMI_URL' + '/api/send', {
      method: 'POST', keepalive: true, credentials: 'omit', referrerPolicy: 'no-referrer',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ type: 'event', payload: {
        website: 'UMAMI_WEBSITE_ID', hostname: location.hostname, url: path + (query && '?' + query), referrer: referrer,
        language: navigator.language, screen: screen.width + 'x' + screen.height
      } })
    }).catch(function () {});
  }
  var push = history.pushState, replace = history.replaceState;
  history.pushState = function () { push.apply(this, arguments); send(); };
  history.replaceState = function () { replace.apply(this, arguments); send(); };
  addEventListener('popstate', send);
  send();
})();
