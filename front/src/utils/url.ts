/** Accept only HTTP(S) image URLs. Never permit javascript:, data: or arbitrary local schemes. */
export function safeImageUrl(input: string, base = import.meta.env.VITE_MEDIA_BASE_URL || '/media/'): string {
  // Reject control characters before URL parsing can collapse them into another path.
  if (
    !input ||
    input.startsWith('//') ||
    input.includes('\\') ||
    Array.from(input).some((char) => char.charCodeAt(0) < 32)
  )
    return ''
  try {
    const origin = window.location.origin
    const root = new URL(base.endsWith('/') ? base : base + '/', origin)
    const isAbsolute = /^https?:\/\//i.test(input)
    const url = isAbsolute ? new URL(input) : new URL(input.replace(/^\/+/, ''), root)
    if (!['https:', 'http:'].includes(url.protocol)) return ''
    // A cover filename cannot escape its configured media directory.
    if (!isAbsolute && (!url.href.startsWith(root.href) || input.includes(':'))) return ''
    return url.href
  } catch {
    return ''
  }
}

/** Resolve stored avatar filenames through the dedicated avatar media path. */
export function safeAvatarUrl(
  input: string,
  base = import.meta.env.VITE_USER_AVATAR_BASE_URL || '/media/useravatar/',
): string {
  const value = input.trim()
  if (!value) return ''
  if (/^https?:\/\//i.test(value)) return safeImageUrl(value)
  if (!/^avatar[A-Za-z0-9_-]+time\d+\.jpg$/i.test(value)) return ''
  return safeImageUrl(value, base)
}
