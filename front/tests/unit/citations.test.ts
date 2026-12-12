import { describe, expect, it } from 'vitest'
import { superscriptCitations } from '@/utils/citations'
import { renderContent } from '@/utils/content'

describe('assistant citation markers', () => {
  it('turns in-range markers into superscripts and leaves the rest untouched', () => {
    const source = '包含 **Go 语言** 的示例 [1]\n- 标签为「开发」[2]\n- 越界引用 [3]'

    expect(superscriptCitations(source, 2)).toBe(
      '包含 **Go 语言** 的示例 <sup class="chat-cite">1</sup>\n' +
        '- 标签为「开发」<sup class="chat-cite">2</sup>\n' +
        '- 越界引用 [3]',
    )
  })

  it('keeps array subscripts inside fenced and inline code but still marks prose citations', () => {
    const source = '```go\nfmt.Println(args[1])\n```\n\n行内代码 `args[1]` 同样不动\n\n正文引用 [1]'

    expect(superscriptCitations(source, 1)).toBe(
      '```go\nfmt.Println(args[1])\n```\n\n行内代码 `args[1]` 同样不动\n\n正文引用 <sup class="chat-cite">1</sup>',
    )
  })

  it('does nothing without sources', () => {
    expect(superscriptCitations('结果见 [1]', 0)).toBe('结果见 [1]')
  })

  it('survives the shared sanitizer so the marker renders as markup', () => {
    const html = renderContent(superscriptCitations('见参考文章 [1]', 1), 'markdown')

    expect(html).toContain('<sup class="chat-cite">1</sup>')
    expect(html).not.toContain('[1]')
  })
})