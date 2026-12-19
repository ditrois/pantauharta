// Core navigation, search and filters are server-rendered and require no JavaScript.
document.addEventListener('keydown', event => {
  if (event.key !== 'Escape') return;
  const menu = document.querySelector('.mobile-menu[open]');
  if (!menu) return;
  menu.open = false;
  menu.querySelector('summary')?.focus();
});

const analyticsID = document.body.dataset.ga4Id;
if (analyticsID) {
  const key = 'pantauharta-analytics';
  const privacySignal = navigator.globalPrivacyControl === true || navigator.doNotTrack === '1';
  const preference = document.querySelector('#analytics-preference');

  try {
    const allowed = !privacySignal && localStorage.getItem(key) === 'on';
    if (preference && !privacySignal) {
      preference.hidden = false;
      preference.textContent = allowed ? 'Nonaktifkan analytics' : 'Izinkan analytics';
      preference.addEventListener('click', () => {
        localStorage.setItem(key, allowed ? 'off' : 'on');
        if (allowed) {
          window[`ga-disable-${analyticsID}`] = true;
          for (const cookie of document.cookie.split(';')) {
            const name = cookie.split('=', 1)[0].trim();
            if (/^_ga(?:_[A-Za-z0-9]+)?$/.test(name)) {
              document.cookie = `${name}=; Max-Age=0; Path=/; Secure; SameSite=Lax`;
            }
          }
        }
        location.reload();
      });
    }
    if (allowed) {
      window.dataLayer = window.dataLayer || [];
      function gtag() { window.dataLayer.push(arguments); }
      gtag('js', new Date());
      gtag('config', analyticsID, {
        allow_google_signals: false,
        allow_ad_personalization_signals: false,
        cookie_domain: 'none',
        page_location: document.querySelector('link[rel="canonical"]').href,
        page_referrer: document.referrer ? new URL(document.referrer).origin : '',
      });
      const tag = document.createElement('script');
      tag.async = true;
      tag.src = `https://www.googletagmanager.com/gtag/js?id=${analyticsID}`;
      document.head.append(tag);
    }
  } catch {
    // Keep the catalog usable and analytics off when browser storage is unavailable.
  }
}
