import DOMPurify from 'dompurify'
import { marked } from 'marked'
import {
  contentImageFilename,
  contentImageUrl,
  isTemporaryContentImageReference,
  normalizeContentImageMarkdown,
} from './contentImage'
import { createCopyButton } from './blockCopy'
import { highlightCode } from './highlight'
import {
  escapeInlineHtml,
  fenceDescription,
  headingSelector,
  isTextLanguage,
  normalizeBareLinks,
  normalizeCustomInlineSyntax,
  normalizeLanguage,
  normalizeMarkdownBlocks,
  textBlockColor,
} from './markdown'

export interface RenderContentOptions {
  /** 把 Markdown 段落里的单个换行也显示为换行 公告正文需要保留编辑时的回车 */
  breaks?: boolean
  /** 编辑器实时预览使用本地 Blob 地址替代待上传的 imageN 占位。 */
  previewImages?: Record<string, string>
}

// Marked 默认只输出围栏语言，说明作为转义后的属性经过消毒，再按纯文本展示。
const renderer = new marked.Renderer()
const renderCode = renderer.code.bind(renderer)
renderer.code = (token) => {
  const html = renderCode(token)
  const description = fenceDescription(token.lang || '')
  if (!description) return html
  return html.replace('<pre>', () => `<pre data-description="${escapeInlineHtml(description)}">`)
}

/** This is a display renderer, not an editor. All project/user HTML is sanitized before v-html. */
export function renderContent(
  source: string,
  format = import.meta.env.VITE_ARTICLE_CONTENT_FORMAT || 'markdown',
  options: RenderContentOptions = {},
): string {
  if (format === 'text') {
    const text = document.createElement('div')
    text.textContent = source
    return '<p>' + text.innerHTML.replace(/\n/g, '<br>') + '</p>'
  }
  const markdown = normalizeBareLinks(
    normalizeCustomInlineSyntax(normalizeContentImageMarkdown(normalizeMarkdownBlocks(source))),
  )
  const html =
    format === 'html'
      ? source
      : marked.parse(markdown, { renderer, async: false, gfm: true, breaks: options.breaks === true })
  const clean = DOMPurify.sanitize(html, {
    USE_PROFILES: { html: true },
    FORBID_TAGS: ['form', 'input', 'button', 'style', 'iframe', 'video', 'audio'],
    FORBID_ATTR: ['style', 'id', 'name', 'srcset'],
  })
  const container = document.createElement('div')
  container.innerHTML = clean
  for (const anchor of container.querySelectorAll('a')) {
    const href = anchor.getAttribute('href') || ''
    if (!/^(https?:|mailto:|\/(?!\/)|#)/i.test(href)) {
      anchor.removeAttribute('href')
      continue
    }
    if (/^https?:/i.test(href)) {
      if (anchor.origin === window.location.origin && /^\/posts\/[1-9]\d*\/?$/i.test(anchor.pathname))
        continue
      anchor.target = '_blank'
      anchor.rel = 'noopener noreferrer'
      anchor.referrerPolicy = 'no-referrer'
    }
  }
  for (const image of container.querySelectorAll('img')) {
    const src = image.getAttribute('src') || ''
    const filename = contentImageFilename(src)
    const temporaryPreview =
      isTemporaryContentImageReference(src) && options.previewImages?.[src]?.startsWith('blob:')
        ? options.previewImages[src]
        : ''
    if (filename) {
      // 匹配正文图命名 从static对应领域加载 加载失败由ArticleBody替换为提示
      image.setAttribute('src', contentImageUrl(filename))
      image.classList.add('article-content-image')
    } else if (temporaryPreview) {
      image.setAttribute('src', temporaryPreview)
      image.classList.add('article-content-image')
    } else if (/^(https?:\/\/|\/(?!\/))/i.test(src)) {
      // 外部图片与站内绝对路径保持原样
    } else {
      // 文件名不符合命名规则 不渲染图片 直接显示原生字符串
      image.replaceWith(document.createTextNode(src))
      continue
    }
    image.setAttribute('loading', 'lazy')
    image.setAttribute('decoding', 'async')
    image.setAttribute('referrerpolicy', 'no-referrer')
  }
  let headingIndex = 0
  for (const heading of container.querySelectorAll(headingSelector)) {
    heading.id = `article-heading-${++headingIndex}`
  }
  for (const code of container.querySelectorAll('code')) {
    if (!code.closest('pre')) code.classList.add('inline-code')
  }
  for (const pre of container.querySelectorAll('pre')) {
    const code = pre.querySelector('code')
    const language = normalizeLanguage(
      [...(code?.classList || [])].find((name) => name.startsWith('language-'))?.replace('language-', '') ||
        '',
    )
    // text 与 text_<color> 都是文本框 不做代码着色 只记录配色供样式取用
    const textBlock = isTextLanguage(language)
    pre.setAttribute('data-language', textBlock ? 'text' : language || 'text')
    if (textBlock) pre.setAttribute('data-text-color', textBlockColor(language))
    if (code && !textBlock && language) {
      code.replaceChildren(highlightCode(code.textContent || '', language))
    }
    const header = document.createElement('span')
    header.className = 'fence-heading'
    const description = document.createElement('span')
    description.className = 'fence-description'
    description.textContent = pre.dataset.description || ''
    pre.removeAttribute('data-description')
    const label = document.createElement('span')
    label.className = 'fence-language'
    label.textContent = textBlock ? '文本框' : language
    header.append(description, label, createCopyButton(textBlock))
    pre.prepend(header)
  }
  return container.innerHTML
}
