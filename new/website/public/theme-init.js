// Applies the saved theme before the first paint so dark mode never flashes.
// Lives in its own file because the CSP forbids inline scripts.
;(function () {
  try {
    var theme = localStorage.getItem('theme')
    if (theme === 'light' || theme === 'dark') {
      document.documentElement.dataset.theme = theme
    }
  } catch {
    // Storage blocked: follow the system setting.
  }
})()
