import { marked } from 'marked'
import {
  contentImageFilename,
  contentImageMarkdown,
  contentImageUrl,
  normalizeContentImageMarkdown,
  parseContentImageLine,
} from './contentImage'

export type HeadingLevel = 1 | 2 | 3 | 4 | 5 | 6
export const headingSelector = 'h1, h2, h3, h4, h5, h6'
export type BlockAlignment = 'left' | 'center' | 'right'

export interface MarkdownHeading {
  id: string
  text: string
  level: HeadingLevel
}

export interface MarkdownBlock {
  type: 'heading' | 'paragraph' | 'list' | 'ordered-list' | 'quote' | 'code' | 'text' | 'rule' | 'image'
  level?: HeadingLevel
  language?: string
  description?: string
  align?: BlockAlignment
  content: string
}

/** 正文内联文字颜色，蓝色只用于链接。 */
export const inlineTextColors = ['red', 'orange', 'green', 'purple', 'gray', 'black'] as const
export type InlineTextColor = (typeof inlineTextColors)[number]

export function isInlineTextColor(value: string | undefined): value is InlineTextColor {
  return Boolean(value && (inlineTextColors as readonly string[]).includes(value))
}

export interface InlineLinkPayload {
  text: string
  url: string
}

export function parseInlineLinkPayload(payload: string): InlineLinkPayload {
  const value = payload.trim()
  const separator = value.indexOf('：')
  if (separator < 0) return { text: '', url: value }
  return {
    text: value.slice(0, separator).trim(),
    url: value.slice(separator + 1).trim(),
  }
}

export function escapeInlineHtml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function inlineLinkHref(value: string): string {
  const url = value.trim()
  if (!url) return ''
  if (/^(https?:\/\/|mailto:)/i.test(url)) return url
  if (/^[a-z][a-z0-9+.-]*:/i.test(url)) return ''
  if (/^\/(?!\/)/.test(url) || url.startsWith('#')) return url
  return `https://${url.replace(/^\/+/, '')}`
}

function renderInlineLink(payload: string): string {
  const { text, url } = parseInlineLinkPayload(payload)
  const display = text || url
  if (!display) return ''
  const href = inlineLinkHref(url)
  if (!href) return escapeInlineHtml(display)
  const label = display
    .replace(/[\\[\]]/g, '\\$&')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
  return `[${label}](<${href.replace(/>/g, '%3E')}>)`
}

function normalizeInlineSegment(source: string): string {
  const pattern = /"""link\{([\s\S]*?)\}"""|"""([a-z]+)([\s\S]*?)"""/g
  const output: string[] = []
  let lastIndex = 0
  for (const match of source.matchAll(pattern)) {
    const index = match.index ?? 0
    output.push(source.slice(lastIndex, index))
    const linkPayload = match[1]
    const color = match[2]?.toLowerCase()
    const coloredText = match[3] || ''
    if (linkPayload !== undefined) {
      output.push(renderInlineLink(linkPayload))
    } else if (isInlineTextColor(color)) {
      output.push(
        `<span class="inline-text-color" data-inline-color="${color}">` +
          `${normalizeInlineSegment(coloredText)}</span>`,
      )
    } else {
      output.push(match[0])
    }
    lastIndex = index + match[0].length
  }
  output.push(source.slice(lastIndex))
  return output.join('')
}

/**
 * 将旧版自定义颜色/链接占位转换为标准 Markdown 可承载的写法。
 * 颜色使用 Markdown 允许的内联 HTML，链接使用 [文字](地址)，跳过围栏代码块。
 */
export function normalizeCustomInlineSyntax(source: string): string {
  const lines = source.replace(/\r\n?/g, '\n').split('\n')
  let inCode = false
  let fenceMarker = ''
  return lines
    .map((line) => {
      const fence = line.match(/^\s*(`{3,}|~{3,})/)
      if (fence?.[1]) {
        const marker = fence[1][0] || '`'
        if (!inCode) {
          inCode = true
          fenceMarker = marker
        } else if (marker === fenceMarker) {
          inCode = false
          fenceMarker = ''
        }
        return line
      }
      return inCode ? line : normalizeInlineSegment(line)
    })
    .join('\n')
}

/**
 * 裸链接的边界修正。
 * GFM 自动链接会把「直到下一个空白」全部算进链接，而中文正文几乎没有空格，
 * 于是 https://a.com。如果你… 会连同后面的整句一起变成链接。
 * 这里先把裸链接换成边界明确的写法：http(s) 链接写成自动链接 <url>，www 链接写成
 * [url](https://url)，并把尾巴上属于正文的标点留在链接外。代码片段与已有的
 * Markdown 链接、自动链接保持原样。
 */
const codeSegmentPattern = /(```[\s\S]*?```|~~~[\s\S]*?~~~|`[^`\n]*`)/
const inlineTokenPattern =
  /(!?\[[^\]\n]*\]\([^)\n]*\))|(<[^<>\n]*>)|((?:https?:\/\/|www\.)[A-Za-z0-9\-._~:/?#@!$&*+,;=%()]+)/g
const trailingUrlPunctuation = /[.,;:!?*]+$/

function trimUrlTail(url: string): string {
  let value = url
  for (;;) {
    const last = value.slice(-1)
    if (!last) return value
    if (trailingUrlPunctuation.test(last)) {
      value = value.slice(0, -1)
      continue
    }
    const opens = (value.match(/\(/g) || []).length
    const closes = (value.match(/\)/g) || []).length
    if (last === ')' && closes > opens) {
      value = value.slice(0, -1)
      continue
    }
    return value
  }
}

export function normalizeBareLinks(source: string): string {
  if (!source.includes('http') && !source.includes('www.')) return source
  return source
    .split(codeSegmentPattern)
    .map((part, index) =>
      index % 2 === 1
        ? part
        : part.replace(inlineTokenPattern, (match, link, autolink, bare) => {
            if (link || autolink) return match
            const url = trimUrlTail(String(bare || ''))
            if (!url) return match
            const tail = String(bare).slice(url.length)
            if (/^www\./i.test(url)) return `[${url}](https://${url})${tail}`
            return `<${url}>${tail}`
          }),
    )
    .join('')
}

/** 文本框支持的配色 默认蓝色 写法是在三引号语言位写 text_<color> */
export const textBlockColors = ['blue', 'green', 'amber', 'red', 'purple', 'gray'] as const
export type TextBlockColor = (typeof textBlockColors)[number]
const textLanguagePattern = /^text(?:_([a-z]+))?$/

/** 语言位是否为文本框 兼容旧草稿里裸写的 text */
export function isTextLanguage(language: string): boolean {
  return textLanguagePattern.test(language.trim().toLowerCase())
}

/** 取文本框配色 未写或写错都回落到默认蓝 */
export function textBlockColor(language: string | undefined): TextBlockColor {
  const matched = (language || '').trim().toLowerCase().match(textLanguagePattern)
  const color = matched?.[1] as TextBlockColor | undefined
  return color && (textBlockColors as readonly string[]).includes(color) ? color : 'blue'
}

const tripleOpenPattern = /^\s*"""([A-Za-z0-9_+#.-]*)(?:""")?\s*$/
const tripleClosePattern = /^\s*"""\s*$/
const inlineColorLinePattern = /^\s*"""(?:red|orange|green|purple|gray|black).+"""\s*$/
const unorderedListPattern = /^\s*[-+*][ \t]+(.*)$/
const orderedListPattern = /^\s*\d+[.)][ \t]+(.*)$/
const quoteLinePattern = /^\s{0,3}>[ \t]?(.*)$/
const horizontalRulePattern = /^\s{0,3}([-*_])(?:[ \t]*\1){2,}[ \t]*$/

export function normalizeLanguage(language: string): string {
  const value = language.trim().toLowerCase().replace(/^\./, '')
  if (textLanguagePattern.test(value)) {
    const color = value.match(textLanguagePattern)?.[1]
    return !color || (textBlockColors as readonly string[]).includes(color) ? value : 'text'
  }
  const aliases: Record<string, string> = {
    'c++': 'cpp',
    cxx: 'cpp',
    golang: 'go',
    javascript: 'js',
    py: 'python',
    python3: 'python',
    typescript: 'ts',
    bash: 'shell',
    sh: 'shell',
    ps1: 'powershell',
    bat: 'cmd',
    protobuf: 'proto',
    yml: 'yaml',
    dotenv: 'env',
    plaintext: 'text',
  }
  return Object.hasOwn(aliases, value) ? aliases[value]! : value || 'text'
}

/**
 * Convert the editor's triple-quote blocks into standard fenced code blocks.
 * Both `"""go"""` and an unclosed `"""go` opening line are accepted so old
 * drafts remain readable while users learn the new shortcut.
 */
export function normalizeMarkdownBlocks(source: string): string {
  const lines = source.replace(/\r\n?/g, '\n').split('\n')
  const output: string[] = []
  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index] ?? ''
    if (parseContentImageLine(line)) {
      output.push(line)
      continue
    }
    const opening = inlineColorLinePattern.test(line) ? null : line.match(tripleOpenPattern)
    if (!opening) {
      output.push(line)
      continue
    }
    const language = normalizeLanguage(opening[1] || 'text')
    const body: string[] = []
    index += 1
    while (index < lines.length && !tripleClosePattern.test(lines[index] ?? '')) {
      body.push(lines[index] ?? '')
      index += 1
    }
    output.push(`\`\`\`${language}`, ...body, '```')
  }
  return output.join('\n')
}

/** 说明存在围栏信息行中，编码后可包含反引号、链接或 Markdown 标记。 */
export function fenceDescription(info: string): string {
  const title = info.trimEnd().match(/\s+title=(\S+)$/)?.[1]
  if (!title) return ''
  try {
    return decodeURIComponent(title)
  } catch {
    return title
  }
}

function openingFence(line: string) {
  const matched = line.match(/^\s*(`{3,}|~{3,})\s*([^\s`~]*)(?:\s+title=\S+)?\s*$/)
  if (!matched?.[1]) return null
  return {
    description: fenceDescription(line),
    marker: matched[1],
    length: matched[1].length,
    language: normalizeLanguage(matched[2] || 'text'),
  }
}

function isClosingFence(line: string, marker: string, length: number): boolean {
  const matched = line.match(/^\s*(`+|~+)\s*$/)
  return Boolean(matched?.[1] && matched[1][0] === marker[0] && matched[1].length >= length)
}

function startsBlock(lines: string[], index: number): boolean {
  const line = lines[index] ?? ''
  return Boolean(
    parseContentImageLine(line) ||
    /^#{1,6}[ \t]+/.test(line) ||
    inlineColorLinePattern.test(line) ||
    tripleOpenPattern.test(line) ||
    openingFence(line) ||
    unorderedListPattern.test(line) ||
    orderedListPattern.test(line) ||
    quoteLinePattern.test(line) ||
    horizontalRulePattern.test(line),
  )
}

function plainHeadingText(value: string): string {
  return value
    .replace(/<[^>]+>/g, '')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, '')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/[*_~`]/g, '')
    .replace(/\s+#+\s*$/, '')
    .trim()
}

/** Extract h1–h6 headings from the same rendered tree used by ArticleBody. */
export function extractMarkdownHeadings(source: string): MarkdownHeading[] {
  const template = document.createElement('template')
  template.innerHTML = marked.parse(normalizeCustomInlineSyntax(normalizeMarkdownBlocks(source)), {
    async: false,
    gfm: true,
  })
  return [...template.content.querySelectorAll<HTMLHeadingElement>(headingSelector)].map(
    (heading, index) => ({
      id: `article-heading-${index + 1}`,
      text: plainHeadingText(heading.textContent || ''),
      level: Number(heading.tagName.slice(1)) as HeadingLevel,
    }),
  )
}

function markdownTemplate(source: string): HTMLTemplateElement {
  const template = document.createElement('template')
  template.innerHTML = marked.parse(
    normalizeCustomInlineSyntax(normalizeContentImageMarkdown(normalizeMarkdownBlocks(source))),
    { async: false, gfm: true, breaks: true },
  )
  return template
}

function uploadedContentImageName(src: string): string {
  const name = contentImageFilename(src)
  if (name) return name
  // 编辑时可能将文件名改成同一图片的完整地址，或附带缓存参数。
  if (!src.includes('article_content_')) return ''
  try {
    const url = new URL(src, window.location.origin)
    const filename = contentImageFilename(url.pathname.split('/').pop() || '')
    if (!filename) return ''
    const local = new URL(contentImageUrl(filename), window.location.origin)
    return url.origin === local.origin && url.pathname === local.pathname ? filename : ''
  } catch {
    return ''
  }
}

/** 按实际图片引用去重，忽略代码示例、待上传占位符和外部图片。 */
function uploadedContentImages(source: string): Set<string> {
  const names = new Set<string>()
  for (const image of markdownTemplate(source).content.querySelectorAll('img')) {
    const name = uploadedContentImageName(image.getAttribute('src') || '')
    if (name.startsWith('article_content_')) names.add(name)
  }
  return names
}

export function removedContentImages(previous: string, current: string): string[] {
  if (previous === current || !previous.includes('article_content_')) return []
  const removed = uploadedContentImages(previous)
  for (const name of uploadedContentImages(current)) removed.delete(name)
  return [...removed]
}

/** 返回渲染后的纯文本，用于公告字数等不应计算 Markdown 控制符的场景。 */
export function markdownPlainText(source: string): string {
  const template = markdownTemplate(source)
  for (const br of template.content.querySelectorAll('br')) br.replaceWith('\n')
  for (const block of template.content.querySelectorAll(`${headingSelector},p,li,blockquote,pre`)) {
    block.append(document.createTextNode('\n'))
  }
  return (template.content.textContent || '')
    .replace(/\u200b/g, '')
    .replace(/[ \t]+\n/g, '\n')
    .replace(/\n{2,}/g, '\n')
    .trim()
}

/**
 * Parse a Markdown string into editable blocks. Inline Markdown remains in
 * paragraph/list content and is rendered by the normal Markdown renderer.
 */
export function parseMarkdownBlocks(source: string): MarkdownBlock[] {
  const lines = source.replace(/\r\n?/g, '\n').split('\n')
  const blocks: MarkdownBlock[] = []
  let index = 0
  while (index < lines.length) {
    const line = lines[index] ?? ''
    const imageReference = parseContentImageLine(line)
    if (imageReference) {
      blocks.push({ type: 'image', content: imageReference })
      index += 1
      continue
    }
    if (!line.trim()) {
      index += 1
      continue
    }
    // 对齐容器内保留原始 Markdown，空行让通用渲染器也能识别标题和列表。
    const aligned = line.match(/^<div align="(center|right)">$/)
    if (aligned && !lines[index + 1]) {
      let end = index + 2
      while (lines[end]?.trim()) end++
      if (lines[end + 1] === '</div>') {
        const inner = parseMarkdownBlocks(lines.slice(index + 2, end).join('\n'))
        for (const block of inner) blocks.push({ ...block, align: aligned[1] as BlockAlignment })
        index = end + 2
        continue
      }
    }
    const heading = line.match(/^(#{1,6})[ \t]+(.*)$/)
    if (heading) {
      blocks.push({
        type: 'heading',
        level: (heading[1]?.length || 1) as HeadingLevel,
        content: heading[2] || '',
      })
      index += 1
      continue
    }
    if (horizontalRulePattern.test(line)) {
      blocks.push({ type: 'rule', content: '' })
      index += 1
      continue
    }
    const triple = inlineColorLinePattern.test(line) ? null : line.match(tripleOpenPattern)
    if (triple) {
      const language = normalizeLanguage(triple[1] || 'text')
      const body: string[] = []
      index += 1
      while (index < lines.length && !tripleClosePattern.test(lines[index] ?? '')) {
        body.push(lines[index] ?? '')
        index += 1
      }
      index += index < lines.length ? 1 : 0
      blocks.push({
        type: isTextLanguage(language) ? 'text' : 'code',
        language,
        content: body.join('\n'),
      })
      continue
    }
    const fence = openingFence(line)
    if (fence) {
      const body: string[] = []
      index += 1
      while (index < lines.length && !isClosingFence(lines[index] ?? '', fence.marker, fence.length)) {
        body.push(lines[index] ?? '')
        index += 1
      }
      index += index < lines.length ? 1 : 0
      blocks.push({
        type: isTextLanguage(fence.language) ? 'text' : 'code',
        language: fence.language,
        ...(fence.description && { description: fence.description }),
        content: body.join('\n'),
      })
      continue
    }
    if (unorderedListPattern.test(line)) {
      const items: string[] = []
      while (index < lines.length) {
        const matched = (lines[index] ?? '').match(unorderedListPattern)
        if (!matched) break
        items.push(matched[1] || '')
        index += 1
      }
      blocks.push({ type: 'list', content: items.join('\n') })
      continue
    }
    if (orderedListPattern.test(line)) {
      const items: string[] = []
      while (index < lines.length) {
        const matched = (lines[index] ?? '').match(orderedListPattern)
        if (!matched) break
        items.push(matched[1] || '')
        index += 1
      }
      blocks.push({ type: 'ordered-list', content: items.join('\n') })
      continue
    }
    if (quoteLinePattern.test(line)) {
      const quoted: string[] = []
      while (index < lines.length) {
        const matched = (lines[index] ?? '').match(quoteLinePattern)
        if (!matched) break
        quoted.push(matched[1] || '')
        index += 1
      }
      while (quoted.length && !quoted[quoted.length - 1]) quoted.pop()
      blocks.push({ type: 'quote', content: quoted.join('\n') })
      continue
    }
    const paragraph: string[] = [line]
    index += 1
    while (index < lines.length && (lines[index] ?? '').trim() && !startsBlock(lines, index)) {
      paragraph.push(lines[index] ?? '')
      index += 1
    }
    blocks.push({ type: 'paragraph', content: paragraph.join('\n') })
  }
  return blocks
}

/** Serialize editable blocks back to the Markdown stored by the project. */
export function serializeMarkdownBlocks(blocks: MarkdownBlock[]): string {
  return blocks.map((block) => alignMarkdown(serializeBlock(block), block.align)).join('\n\n')
}

export function alignMarkdown(content: string, align?: string) {
  return align === 'center' || align === 'right' ? `<div align="${align}">\n\n${content}\n\n</div>` : content
}

function serializeBlock(block: MarkdownBlock): string {
  if (block.type === 'heading') return `${'#'.repeat(block.level || 1)} ${block.content}`
  if (block.type === 'list') {
    return block.content
      .split('\n')
      .map((item) => `- ${item}`)
      .join('\n')
  }
  if (block.type === 'ordered-list') {
    return block.content
      .split('\n')
      .map((item, index) => `${index + 1}. ${item}`)
      .join('\n')
  }
  if (block.type === 'quote') {
    return block.content
      .split('\n')
      .map((line) => (line ? `> ${line}` : '>'))
      .join('\n')
  }
  if (block.type === 'code' || block.type === 'text') {
    const title = block.description ? ' title=' + encodeURIComponent(block.description) : ''
    return `\`\`\`${block.language || 'text'}${title}\n${block.content}\n\`\`\``
  }
  if (block.type === 'rule') return '---'
  if (block.type === 'image') return contentImageMarkdown(block.content)
  return block.content
}
