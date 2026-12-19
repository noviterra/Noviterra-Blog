import { marked } from 'marked'
import { contentImageMarkdown, parseContentImageLine } from './contentImage'

export interface MarkdownHeading {
  id: string
  text: string
  level: 1 | 2 | 3
}

export interface MarkdownBlock {
  type: 'heading' | 'paragraph' | 'list' | 'code' | 'text' | 'image'
  level?: 1 | 2 | 3
  language?: string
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

function escapeInlineHtml(value: string): string {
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
  const label = escapeInlineHtml(display)
  if (!href) return `<span class="inline-link">${label}</span>`
  return (
    `<a class="inline-link" href="${escapeInlineHtml(href)}" target="_blank" ` +
    `rel="noopener noreferrer">${label}</a>`
  )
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

/** 将正文中的自定义颜色/链接语法渲染为安全 HTML，跳过围栏代码块。 */
export function normalizeCustomInlineSyntax(source: string): string {
  const lines = source.replace(/\r\n?/g, '\n').split('\n')
  let inCode = false
  return lines
    .map((line) => {
      if (/^\s*```/.test(line)) {
        inCode = !inCode
        return line
      }
      return inCode ? line : normalizeInlineSegment(line)
    })
    .join('\n')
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

const fencePattern = /^\s*```/
const tripleOpenPattern = /^\s*"""([A-Za-z0-9_+#.-]*)(?:""")?\s*$/
const tripleClosePattern = /^\s*"""\s*$/
const inlineColorLinePattern = /^\s*"""(?:red|orange|green|purple|gray|black).+"""\s*$/

function normalizeLanguage(language: string): string {
  const value = language.trim().toLowerCase()
  if (textLanguagePattern.test(value)) {
    const color = value.match(textLanguagePattern)?.[1]
    return !color || (textBlockColors as readonly string[]).includes(color) ? value : 'text'
  }
  const aliases: Record<string, string> = {
    cxx: 'cpp',
    golang: 'go',
    javascript: 'js',
    python3: 'python',
    shell: 'bash',
    typescript: 'ts',
  }
  return aliases[value] || value || 'text'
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

function plainHeadingText(value: string): string {
  return value
    .replace(/<[^>]+>/g, '')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, '')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/[*_~`]/g, '')
    .replace(/\s+#+\s*$/, '')
    .trim()
}

/** Extract h1–h3 headings from the same rendered tree used by ArticleBody. */
export function extractMarkdownHeadings(source: string): MarkdownHeading[] {
  const template = document.createElement('template')
  template.innerHTML = marked.parse(normalizeCustomInlineSyntax(normalizeMarkdownBlocks(source)), {
    async: false,
    gfm: true,
  })
  return [...template.content.querySelectorAll<HTMLHeadingElement>('h1, h2, h3')].map((heading, index) => ({
    id: `article-heading-${index + 1}`,
    text: plainHeadingText(heading.textContent || ''),
    level: Number(heading.tagName.slice(1)) as 1 | 2 | 3,
  }))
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
    const heading = line.match(/^(#{1,3})\s+(.+)$/)
    if (heading) {
      blocks.push({
        type: 'heading',
        level: (heading[1]?.length || 1) as 1 | 2 | 3,
        content: heading[2] || '',
      })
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
    if (fencePattern.test(line)) {
      const language = normalizeLanguage(line.replace(/^\s*```/, '').trim())
      const body: string[] = []
      index += 1
      while (index < lines.length && !fencePattern.test(lines[index] ?? '')) {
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
    if (/^-\s+/.test(line)) {
      const items: string[] = []
      while (index < lines.length && /^-\s+/.test(lines[index] ?? '')) {
        items.push((lines[index] ?? '').replace(/^-\s+/, ''))
        index += 1
      }
      blocks.push({ type: 'list', content: items.join('\n') })
      continue
    }
    const paragraph: string[] = [line]
    index += 1
    while (
      index < lines.length &&
      (lines[index] ?? '').trim() &&
      !/^(#{1,3})\s+/.test(lines[index] ?? '') &&
      !/^-\s+/.test(lines[index] ?? '') &&
      !fencePattern.test(lines[index] ?? '') &&
      !tripleOpenPattern.test(lines[index] ?? '')
    ) {
      paragraph.push(lines[index] ?? '')
      index += 1
    }
    blocks.push({ type: 'paragraph', content: paragraph.join('\n') })
  }
  return blocks
}

/** Serialize editable blocks back to the Markdown stored by the project. */
export function serializeMarkdownBlocks(blocks: MarkdownBlock[]): string {
  return blocks
    .map((block) => {
      if (block.type === 'heading') return `${'#'.repeat(block.level || 1)} ${block.content}`
      if (block.type === 'list') {
        return block.content
          .split('\n')
          .map((item) => `- ${item}`)
          .join('\n')
      }
      if (block.type === 'code' || block.type === 'text') {
        return `"""${block.language || 'text'}"""\n${block.content}\n"""`
      }
      if (block.type === 'image') return contentImageMarkdown(block.content)
      return block.content
    })
    .join('\n\n')
}
