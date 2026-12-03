;(function () {
  var preference = 'system'
  try {
    preference = localStorage.getItem('noviterra:theme') || 'system'
  } catch (_) {
    /* Storage can be unavailable in private mode. */
  }
  var dark =
    preference === 'dark' || (preference !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.toggle('dark', dark)
  document.documentElement.style.colorScheme = dark ? 'dark' : 'light'
  var themeColor = document.querySelector('meta[name="theme-color"]')
  if (themeColor) themeColor.setAttribute('content', dark ? '#1e2c37' : '#f6f3ec')
})()
