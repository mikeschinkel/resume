// Theme toggle (Auto → Light → Dark), the same as mikeschinkel.com's. The
// stored choice is applied before paint by the inline script in <head>.
(() => {
  const root = document.documentElement;
  const btn = document.getElementById('themeBtn');
  const svg = body => '<svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2">' + body + '</svg>';
  const icons = {
    auto: svg('<circle cx="12" cy="12" r="9"/><path d="M12 3a9 9 0 0 1 0 18z" fill="currentColor"/>'),
    light: svg('<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>'),
    dark: svg('<path d="M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z"/>'),
  };
  let theme = 'auto';
  try { theme = localStorage.getItem('ms-theme') || 'auto'; } catch (_) {}
  if (!icons[theme]) theme = 'auto';
  const apply = () => {
    if (theme === 'auto') root.removeAttribute('data-ms'); else root.setAttribute('data-ms', theme);
    btn.innerHTML = icons[theme] + '<span>' + theme[0].toUpperCase() + theme.slice(1) + '</span>';
    btn.setAttribute('aria-label', 'Color theme: ' + theme + '. Click to change.');
  };
  btn.hidden = false;
  btn.addEventListener('click', () => {
    theme = { auto: 'light', light: 'dark', dark: 'auto' }[theme];
    try { localStorage.setItem('ms-theme', theme); } catch (_) {}
    apply();
  });
  apply();
})();
