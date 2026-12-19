export const CONTENT_IMAGE_MAX_BYTES = 5 * 1024 * 1024

// 兼容编辑期占位名、旧文章ID命名与当前 operator_id 命名；只允许固定格式的 JPG 文件名。
const contentImageFilenameSource = String.raw`(?:content_image\d+|content_\d+_image_time_\d+|article_content_[A-Za-z0-9_-]{1,10}_time_\d+)\.jpg`
const contentImageFilenamePattern = new RegExp(`^${contentImageFilenameSource}$`, 'i')
const standaloneContentImagePattern = new RegExp(
  String.raw`(^|\n)[ \t]*(${contentImageFilenameSource})[ \t]*(?=\n|$)`,
  'gi',
)
const contentImageTokenPattern = /"""image_([^"]+)"""/g
const contentImageLinePattern = /^"""image_([^"]+)"""$/
let lastContentImageTimestamp = 0

export interface ContentImagePaste {
  file: File
  filename: string
  previewUrl: string
}

export function isContentImageFilename(value: string): boolean {
  return contentImageFilenamePattern.test(value.trim())
}

/** 生成编辑器内部临时引用；file服务成功后会替换为后端返回的最终文件名。 */
export function newContentImageFilename(now = Date.now()): string {
  lastContentImageTimestamp = Math.max(Math.trunc(now), lastContentImageTimestamp + 1)
  return `content_image${lastContentImageTimestamp}.jpg`
}

/** Only project-generated content-image names can reach the public static path. */
export function contentImageUrl(reference: string): string {
  const filename = contentImageFilename(reference)
  if (!filename) return ''
  const base = import.meta.env.VITE_ARTICLE_CONTENT_IMAGE_BASE_URL || '/static/articlecontent/'
  return `${base.endsWith('/') ? base : `${base}/`}${filename}`
}

/** Prefer the uploaded static image, then fall back to the local Blob preview. */
export function contentImagePreviewSources(
  reference: string,
  temporaryPreviewUrl = '',
): { primary: string; fallback: string } {
  const staticUrl = contentImageUrl(reference)
  if (staticUrl) return { primary: staticUrl, fallback: temporaryPreviewUrl }
  return { primary: temporaryPreviewUrl, fallback: '' }
}

export function contentImageFilename(reference: string): string {
  const value = reference.trim()
  if (isContentImageFilename(value)) return value

  const prefix = '/static/articlecontent/'
  const normalized = value.startsWith(prefix) ? value.slice(prefix.length) : ''
  return isContentImageFilename(normalized) ? normalized : ''
}

/** Convert standalone content-image filenames into regular Markdown images. */
export function normalizeContentImageMarkdown(source: string): string {
  return source
    .replace(contentImageTokenPattern, (token, reference: string) => {
      const filename = contentImageFilename(reference)
      return filename ? `![正文图片](${filename})` : token
    })
    .replace(standaloneContentImagePattern, '$1![正文图片]($2)')
}

/** 新图片语法："""image_文件名""" */
export function contentImageMarkdown(reference: string): string {
  const filename = contentImageFilename(reference)
  return filename ? `"""image_${filename}"""` : ''
}

/** 识别独占一行的新图片语法，供块解析和编辑器复用。 */
export function parseContentImageLine(line: string): string {
  const matched = line.trim().match(contentImageLinePattern)
  if (!matched?.[1]) return ''
  return contentImageFilename(matched[1])
}

/** 知识载入暂不保存图片，提交前统一替换成文本占位，原图和图片地址都不会进入后端。 */
export function replaceContentImagesWithPlaceholder(source: string, placeholder = 'imagex'): string {
  return source
    .replace(contentImageTokenPattern, placeholder)
    .replace(/<img\b[^>]*>/gi, placeholder)
    .replace(/!\[[^\]]*\]\([^)]*\)/g, placeholder)
    .replace(standaloneContentImagePattern, `$1${placeholder}`)
    .replace(/[ \t]+\n/g, '\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim()
}
