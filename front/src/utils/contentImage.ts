export const CONTENT_IMAGE_MAX_BYTES = 5 * 1024 * 1024

// 兼容编辑期占位名、旧文章ID命名与当前 operator_id 命名；只允许固定格式的 JPG 文件名。
const contentImageFilenameSource = String.raw`(?:content_image\d+|content_\d+_image_time_\d+|article_content_[A-Za-z0-9_-]{1,10}_time_\d+)\.jpg`
const contentImageFilenamePattern = new RegExp(`^${contentImageFilenameSource}$`, 'i')
const temporaryContentImagePattern = /^image([1-9]\d*)$/i
const standaloneContentImagePattern = new RegExp(
  String.raw`(^|\n)[ \t]*(${contentImageFilenameSource})[ \t]*(?=\n|$)`,
  'gi',
)
const contentImageTokenPattern = /"""image_([^"]+)"""/g
const contentImageTokenLinePattern = /^"""image_([^"]+)"""$/
const markdownContentImageLinePattern = /^!\[[^\]]*\]\(([^)]+)\)$/
let lastContentImageTimestamp = 0

export interface ContentImagePaste {
  file: File
  filename: string
  previewUrl: string
}

export interface UploadableContentImage {
  filename: string
  uploadedName?: string
}

export function isContentImageFilename(value: string): boolean {
  return contentImageFilenamePattern.test(value.trim())
}

export function isTemporaryContentImageReference(value: string): boolean {
  return temporaryContentImagePattern.test(value.trim())
}

/** 编辑器内部引用既可以是待上传的 imageN，也可以是服务端文件名。 */
export function isContentImageReference(value: string): boolean {
  return isContentImageFilename(value) || isTemporaryContentImageReference(value)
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

function contentImageReference(reference: string): string {
  const filename = contentImageFilename(reference)
  if (filename) return filename
  const value = reference.trim()
  return isTemporaryContentImageReference(value) ? value.toLowerCase() : ''
}

/** 按当前草稿中已占用的编号依次生成 image1、image2… */
export function nextContentImagePlaceholder(used: Iterable<string>): string {
  const occupied = new Set<number>()
  for (const value of used) {
    const index = value.trim().match(temporaryContentImagePattern)?.[1]
    if (index) occupied.add(Number(index))
  }
  let next = 1
  while (occupied.has(next)) next += 1
  return `image${next}`
}

/** 发布时按占位编号逐个上传；上一张完成后才请求下一张。 */
export async function uploadContentImagesSequentially<T extends UploadableContentImage>(
  images: readonly T[],
  upload: (image: T) => Promise<void>,
): Promise<void> {
  const ordered = images
    .filter((image) => !image.uploadedName)
    .slice()
    .sort((left, right) => {
      const leftIndex = Number(
        left.filename.match(temporaryContentImagePattern)?.[1] || Number.MAX_SAFE_INTEGER,
      )
      const rightIndex = Number(
        right.filename.match(temporaryContentImagePattern)?.[1] || Number.MAX_SAFE_INTEGER,
      )
      return leftIndex - rightIndex
    })
  for (const image of ordered) await upload(image)
}

/** Convert standalone content-image filenames into regular Markdown images. */
export function normalizeContentImageMarkdown(source: string): string {
  return source
    .replace(contentImageTokenPattern, (token, reference: string) => {
      const normalized = contentImageReference(reference)
      return normalized ? `![正文图片](${normalized})` : token
    })
    .replace(standaloneContentImagePattern, '$1![正文图片]($2)')
}

/** 新图片语法："""image_文件名""" */
export function contentImageMarkdown(reference: string): string {
  const normalized = contentImageReference(reference)
  return normalized ? `"""image_${normalized}"""` : ''
}

/** 识别独占一行的新图片语法，供块解析和编辑器复用。 */
export function parseContentImageLine(line: string): string {
  const value = line.trim()
  const token = value.match(contentImageTokenLinePattern)?.[1]
  if (token) return contentImageReference(token)
  const markdownImage = value.match(markdownContentImageLinePattern)?.[1]
  if (markdownImage) return contentImageReference(markdownImage)
  return contentImageFilename(value) ? contentImageFilename(value) : ''
}

/** 只替换完整图片引用，避免 image1 误伤 image10。 */
export function replaceContentImageReference(source: string, from: string, to: string): string {
  const fromReference = contentImageReference(from)
  const toReference = contentImageReference(to)
  if (!fromReference || !toReference) return source
  const escaped = fromReference.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  return source
    .split(`"""image_${fromReference}"""`)
    .join(`"""image_${toReference}"""`)
    .replace(
      new RegExp(`(!\\[[^\\]]*\\]\\()${escaped}(\\))`, 'gi'),
      (_match, left: string, right: string) => {
        return `${left}${toReference}${right}`
      },
    )
    .replace(
      new RegExp(`(^|\\n)[ \\t]*${escaped}[ \\t]*(?=\\n|$)`, 'gi'),
      (_match, lineStart: string) => `${lineStart}${toReference}`,
    )
}

/** 知识载入暂不保存图片，提交前统一替换成文本占位，原图和图片地址都不会进入后端。 */
export function replaceContentImagesWithPlaceholder(source: string, placeholder = 'imagex'): string {
  return source
    .replace(contentImageTokenPattern, (_token, reference: string) =>
      contentImageReference(reference) ? placeholder : _token,
    )
    .replace(/<img\b[^>]*>/gi, placeholder)
    .replace(/!\[[^\]]*\]\([^)]*\)/g, placeholder)
    .replace(standaloneContentImagePattern, `$1${placeholder}`)
    .replace(/[ \t]+\n/g, '\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim()
}
