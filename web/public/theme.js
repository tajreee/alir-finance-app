// Before the first paint, so the page never flashes in the wrong theme. The rest is in src/theme.ts.
// A file of its own, because the web server only allows scripts from files (see Caddyfile).
try {
  document.querySelector('meta[name="color-scheme"]').content = localStorage.getItem('alir.theme') ?? 'light dark'
} catch {}
