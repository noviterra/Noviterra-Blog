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
  let value = input.trim()
  if (!value) return ''
  if (/^https?:\/\//i.test(value)) return safeImageUrl(value)
  // 后端也可能保存不带扩展名的资源标识，例如站主头像 writer。
  if (/^[A-Za-z0-9_-]+$/.test(value)) value += '.jpg'
  // 兼容旧命名 avatar<id>time<ms>.jpg 与 file服务命名 avatar_<id>_time_<ms>.jpg
  if (!/^avatar(?:[A-Za-z0-9_-]*?)time_?\d+\.jpg$/i.test(value) && !/^(?:writer|default)\.jpg$/i.test(value)) return ''
  return safeImageUrl(value, base)
}

/** 只清理本站文件服务生成且已被替换的图片，跳过默认图和外链。 */
export function replacedImageFilename(
  field: 'avatar' | 'cover',
  previousUrl: string,
  nextName: string,
  userId: string,
): string {
  if (!previousUrl || !nextName) return ''
  const name = previousUrl.split('/').pop() || ''
  const prefix = field === 'avatar' ? 'avatar_user_' : 'article_cover_'
  if (name === nextName || !name.startsWith(`${prefix}${userId}_time_`)) return ''
  const localUrl = field === 'avatar' ? safeAvatarUrl(name) : safeImageUrl(name)
  return previousUrl === localUrl ? name : ''
}

/** External navigation only accepts absolute HTTP(S) URLs. */
export function safeExternalUrl(input: string): string {
  try {
    const value = input.trim()
    if (!/^https?:\/\//i.test(value)) return ''
    const url = new URL(value)
    return ['http:', 'https:'].includes(url.protocol) ? url.href : ''
  } catch {
    return ''
  }
}
