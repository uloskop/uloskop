// Header behaviour for the static pages (/navod/, /flash/), as in app/layouts/default.vue:
// the app menu for a logged-in user, and a phone menu that closes on Escape or an outside click.
(function () {
  var en = document.documentElement.lang === 'en';
  var menu = document.querySelector('.site-menu');
  document.addEventListener('click', function (e) { if (!menu.contains(e.target)) menu.open = false; });
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape' && menu.open) { menu.open = false; menu.querySelector('summary').focus(); }
  });

  var links = en
    ? [['/en/app', 'My scales'], ['/en/flash/', 'Scale setup'], ['/en/manual/', 'Manual'], ['/en/app/account', 'My account']]
    : [['/app', 'Moje váhy'], ['/flash/', 'Nastavení váhy'], ['/navod/', 'Návod'], ['/app/ucet', 'Můj účet']];

  function logoutButton() {
    var b = document.createElement('button');
    b.type = 'button';
    b.className = 'site-logout';
    b.textContent = en ? 'Sign out' : 'Odhlásit';
    b.onclick = function () {
      b.disabled = true;
      fetch('/api/v1/auth/logout', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' }).then(function (r) {
        if (!r.ok) throw new Error();
        try { localStorage.removeItem('uloskop-wifi'); } catch (e) {}
        location.href = en ? '/en/' : '/';
      }).catch(function () { b.disabled = false; b.textContent = en ? 'Could not sign out, try again' : 'Odhlášení se nepodařilo, zkuste to znovu'; });
    };
    return b;
  }

  fetch('/api/v1/me').then(function (r) { return r.json().then(function () { return r.ok; }); }).then(function (loggedIn) {
    if (!loggedIn) return;
    document.querySelectorAll('.site-nav, .site-menu nav').forEach(function (nav) {
      var lang = nav.querySelector('.site-lang');
      nav.replaceChildren.apply(nav, links.map(function (l) {
        var a = document.createElement('a');
        a.href = l[0];
        a.textContent = l[1];
        if (location.pathname.indexOf(l[0]) === 0) a.setAttribute('aria-current', 'page');
        return a;
      }));
      if (lang) nav.append(lang);
    });
    menu.querySelector('nav').append(logoutButton());
    var out = logoutButton();
    out.classList.add('site-logout-wide');
    document.querySelector('.site-actions > .button').replaceWith(out);
  }).catch(function () {}); // offline or no server: keep the public menu
})();
