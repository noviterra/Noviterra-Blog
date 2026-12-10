import { marked } from 'marked'

export interface MarkdownHeading {
  id: string
  text: string
  level: 1 | 2 | 3
}

export interface MarkdownBlock {
  type: 'heading' | 'paragraph' | 'list' | 'code' | 'text'
  level?: 1 | 2 | 3
  language?: string
  content: string
}

const fencePattern = /^\s*```/
const tripleOpenPattern = /^\s*"""([A-Za-z0-9_+#.-]*)(?:""")?\s*$/
const tripleClosePattern = /^\s*"""\s*$/

function normalizeLanguage(language: string): string {
  const value = language.trim().toLowerCase()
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
    const opening = line.match(tripleOpenPattern)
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
  template.innerHTML = marked.parse(normalizeMarkdownBlocks(source), {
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
    const triple = line.match(tripleOpenPattern)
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
        type: language === 'text' ? 'text' : 'code',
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
        type: language === 'text' ? 'text' : 'code',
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

/** Serialize editable blocks back to the Markdown stored by the backend. */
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
        return `"""${block.language || (block.type === 'text' ? 'text' : 'text')}"""\n${block.content}\n"""`
      }
      return block.content
    })
    .join('\n\n')
}

export const markdownCommands = [
  { label: '一级标题', hint: '# 标题', level: 1 },
  { label: '二级标题', hint: '## 标题', level: 2 },
  { label: '三级标题', hint: '### 标题', level: 3 },
  { label: '无序列表', hint: '- 列表项' },
  { label: '代码块', hint: '"""go"""' },
  { label: '文本框', hint: '"""text"""' },
] as const
