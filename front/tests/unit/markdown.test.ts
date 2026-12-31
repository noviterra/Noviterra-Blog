import { describe, expect, it } from 'vitest'
import {
  extractMarkdownHeadings,
  isTextLanguage,
  normalizeBareLinks,
  markdownPlainText,
  textBlockColor,
  normalizeMarkdownBlocks,
  parseMarkdownBlocks,
  serializeMarkdownBlocks,
} from '@/utils/markdown'
import { renderContent } from '@/utils/content'
import { superscriptCitations } from '@/utils/citations'

describe('markdown editor blocks', () => {
  it('renders all heading anchors and keeps fence descriptions inert and separate', () => {
    const description = '代码说明 `a` <img src=x> & 100%'
    const source = serializeMarkdownBlocks([
      { type: 'heading', level: 4, content: '标题四', align: 'right' },
      { type: 'heading', level: 5, content: '标题五' },
      { type: 'heading', level: 6, content: '标题六' },
      { type: 'code', language: 'go', description, content: 'func main() {}' },
      { type: 'text', language: 'text_red', description, content: '文本' },
    ])
    expect(extractMarkdownHeadings(source).map((h) => h.level)).toEqual([4, 5, 6])
    const root = document.createElement('div')
    root.innerHTML = renderContent(source)
    expect(root.querySelector('[align=right] h4')?.textContent).toBe('标题四')
    expect(root.querySelector('h6')?.id).toBe('article-heading-3')
    expect(root.querySelector('img,input,select')).toBeNull()
    expect([...root.querySelectorAll('.fence-description')].map((el) => el.textContent)).toEqual([
      description,
      description,
    ])
    expect(root.querySelector('pre code')?.textContent?.trim()).toBe('func main() {}')
    expect(root.querySelector('pre[data-text-color="red"] code')?.textContent?.trim()).toBe('文本')
  })

  it('normalizes triple-quote language blocks and extracts headings outside code', () => {
    const source = `# 一级标题

## 二级标题

"""go"""
fmt.Println("hello")
"""

### 三级标题`

    expect(normalizeMarkdownBlocks(source)).toContain('```go')
    expect(extractMarkdownHeadings(source)).toEqual([
      { id: 'article-heading-1', text: '一级标题', level: 1 },
      { id: 'article-heading-2', text: '二级标题', level: 2 },
      { id: 'article-heading-3', text: '三级标题', level: 3 },
    ])
  })

  it('parses heading, list, code and text blocks without displaying markdown markers', () => {
    const blocks = parseMarkdownBlocks(`# 标题

- 第一项
- 第二项

"""python"""
print("hello")
"""

"""text"""
一段普通文本
"""`)

    expect(blocks).toMatchObject([
      { type: 'heading', level: 1, content: '标题' },
      { type: 'list', content: '第一项\n第二项' },
      { type: 'code', language: 'python', content: 'print("hello")' },
      { type: 'text', language: 'text', content: '一段普通文本' },
    ])
    expect(serializeMarkdownBlocks(blocks)).toContain('# 标题')
    expect(serializeMarkdownBlocks(blocks)).toContain('```python')
    expect(serializeMarkdownBlocks(blocks)).toContain('```text')
  })

  it('renders language labels and heading anchors in the article renderer', () => {
    const html = renderContent(`# 章节

"""cpp"""
int main() { return 0; }
"""

"""text"""
普通文本框
"""`)

    expect(html).toContain('id="article-heading-1"')
    expect(html).toContain('data-language="cpp"')
    expect(html).toContain('data-language="text"')
  })

  it('keeps text block colours in parse, serialize and render', () => {
    const source = [
      '"""text"""',
      '默认蓝',
      '"""',
      '',
      '"""text_red"""',
      '浅红文本框',
      '"""',
      '',
      '"""text_pink"""',
      '未知颜色',
      '"""',
    ].join('\n')

    const blocks = parseMarkdownBlocks(source)
    expect(blocks.map((block) => [block.type, block.language])).toEqual([
      ['text', 'text'],
      ['text', 'text_red'],
      ['text', 'text'],
    ])
    expect(textBlockColor('text')).toBe('blue')
    expect(textBlockColor('text_green')).toBe('green')
    expect(textBlockColor('text_pink')).toBe('blue')
    expect(isTextLanguage('text_amber')).toBe(true)
    expect(isTextLanguage('go')).toBe(false)
    expect(serializeMarkdownBlocks(blocks)).toContain('```text_red')

    const html = renderContent(source)
    expect(html).toContain('data-text-color="red"')
    expect((html.match(/data-text-color="blue"/g) || []).length).toBe(2)
    // 文本框不参与代码着色 语言位也不会漏到渲染层
    expect(html).not.toContain('data-language="text_red"')
  })

  it('closes standard backtick text fences before the paragraphs that follow', () => {
    const source = [
      '```text_blue',
      'Noviterra/',
      '├── front/',
      '├── server/',
      '└── static/',
      '```',
      '',
      '文档位于 doc/project/。',
      '',
      '仓库当前尚未添加 LICENSE 文件。',
    ].join('\n')

    const blocks = parseMarkdownBlocks(source)
    expect(blocks.map((block) => block.type)).toEqual(['text', 'paragraph', 'paragraph'])
    expect(blocks[0]).toMatchObject({
      type: 'text',
      language: 'text_blue',
      content: 'Noviterra/\n├── front/\n├── server/\n└── static/',
    })
    expect(blocks[1]?.content).toBe('文档位于 doc/project/。')
    expect(blocks[2]?.content).toBe('仓库当前尚未添加 LICENSE 文件。')

    const html = renderContent(source)
    expect((html.match(/<pre/g) || []).length).toBe(1)
    expect(html).toContain('<p>文档位于 doc/project/。</p>')
    expect(html).toContain('<p>仓库当前尚未添加 LICENSE 文件。</p>')
  })
})

describe('standard Markdown formats', () => {
  it('parses and serializes ordered lists, quotes and horizontal rules', () => {
    const source = ['1. 第一项', '2. 第二项', '', '> 引用内容', '> 第二行', '', '---'].join('\n')
    const blocks = parseMarkdownBlocks(source)

    expect(blocks.map((block) => block.type)).toEqual(['ordered-list', 'quote', 'rule'])
    expect(serializeMarkdownBlocks(blocks)).toBe(source)
  })

  it('renders inline Markdown and standard color HTML through the display boundary', () => {
    const html = renderContent(
      '**粗体**、*斜体*、~~删除线~~、`行内代码`、[项目](https://example.com) 与 ' +
        '<span class="inline-text-color" data-inline-color="red">红色文字</span>',
    )

    expect(html).toContain('<strong>粗体</strong>')
    expect(html).toContain('<em>斜体</em>')
    expect(html).toContain('<del>删除线</del>')
    expect(html).toContain('class="inline-code"')
    expect(html).toContain('href="https://example.com"')
    expect(html).toContain('class="inline-text-color" data-inline-color="red"')
  })

  it('counts rendered notice text without Markdown control characters', () => {
    expect(markdownPlainText('**公告**正文\n\n- 第一项')).toBe('公告正文\n第一项')
  })
})

describe('markdown list and heading round trip', () => {
  it('keeps unordered list items and heading levels when serializing back', () => {
    const source = '## 小标题\n\n- 内容1\n- 内容2\n- 内容3'
    const blocks = parseMarkdownBlocks(source)
    expect(blocks.map((block) => block.type)).toEqual(['heading', 'list'])
    expect(blocks[1]?.content.split('\n')).toEqual(['内容1', '内容2', '内容3'])
    expect(serializeMarkdownBlocks(blocks)).toBe(source)
  })

  it('round-trips the new image block syntax', () => {
    const source = '"""image_content_image1795265818002.jpg"""'
    const blocks = parseMarkdownBlocks(source)
    expect(blocks).toEqual([{ type: 'image', content: 'content_image1795265818002.jpg' }])
    expect(serializeMarkdownBlocks(blocks)).toBe(source)
  })

  it('renders colored text, bold text and links from custom inline syntax', () => {
    const html = renderContent(
      '普通 """red这是**加粗**文本""" 与 **独立加粗**\n\n' +
        '"""link{项目地址：www.example.com}"""\n\n' +
        '"""link{www.example.org}"""',
    )
    expect(html).toContain('class="inline-text-color" data-inline-color="red"')
    expect(html).toContain('<strong>加粗</strong>')
    expect(html).toContain('<strong>独立加粗</strong>')
    expect(html).toContain('href="https://www.example.com"')
    expect(html).toContain('href="https://www.example.org"')
    expect(html).toContain('项目地址')
    expect(html).toContain('www.example.org')
  })

  it('renders the new image token as a static content image', () => {
    const html = renderContent('"""image_content_image1795265818002.jpg"""')
    expect(html).toContain('src="/static/articlecontent/content_image1795265818002.jpg"')
  })
})

describe('bare link boundaries', () => {
  it('keeps Chinese text out of an autolink that has no trailing space', () => {
    const source =
      '源码在 https://github.com/noviterra/Noviterra-Blog[1]。如果你对其中某个模块（如单画布编辑器的实现原理）有疑问。'
    const html = renderContent(source)
    const anchor = /<a[^>]*href="([^"]+)"[^>]*>([^<]*)<\/a>/.exec(html)
    expect(anchor?.[1]).toBe('https://github.com/noviterra/Noviterra-Blog')
    expect(anchor?.[2]).toBe('https://github.com/noviterra/Noviterra-Blog')
    expect(html).toContain('。如果你对其中某个模块')
  })

  it('keeps the boundary when assistant citation markup follows the link', () => {
    const raw = '源码在 https://github.com/noviterra/Noviterra-Blog[1]。如果你对其中某个模块有疑问。'
    const html = renderContent(superscriptCitations(raw, 1), 'markdown')
    const anchor = /<a[^>]*href="([^"]+)"[^>]*>([^<]*)<\/a>/.exec(html)
    expect(anchor?.[1]).toBe('https://github.com/noviterra/Noviterra-Blog')
    expect(html).toContain('<sup class="chat-cite">1</sup>')
    expect(html).toContain('。如果你对其中某个模块有疑问。')
  })

  it('leaves markdown links, autolinks and code untouched', () => {
    expect(normalizeBareLinks('[项目地址](https://a.com/x)后续中文')).toBe(
      '[项目地址](https://a.com/x)后续中文',
    )
    expect(normalizeBareLinks('<https://a.com/x>后续中文')).toBe('<https://a.com/x>后续中文')
    expect(normalizeBareLinks('代码 `https://a.com。中文` 保持原样')).toBe(
      '代码 `https://a.com。中文` 保持原样',
    )
    const fenced = ['```md', 'https://a.com。中文', '```'].join('\n')
    expect(normalizeBareLinks(fenced)).toBe(fenced)
  })

  it('moves sentence punctuation out of the link and normalizes www hosts', () => {
    expect(normalizeBareLinks('见 https://a.com/docs。')).toBe('见 <https://a.com/docs>。')
    expect(normalizeBareLinks('见 https://a.com/a_(b)。')).toBe('见 <https://a.com/a_(b)>。')
    expect(normalizeBareLinks('见 www.example.com，欢迎。')).toBe(
      '见 [www.example.com](https://www.example.com)，欢迎。',
    )
  })
})
