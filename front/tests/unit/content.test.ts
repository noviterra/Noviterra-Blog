import { describe, expect, it } from 'vitest'
import { renderContent } from '@/utils/content'

describe('article content display boundary', () => {
  it('escapes plain text and preserves line breaks', () => {
    const html = renderContent('<script>alert(1)</script>\n第二行', 'text')
    expect(html).toContain('&lt;script&gt;')
    expect(html).toContain('<br>')
    expect(html).not.toContain('<script>')
  })

  it('sanitizes supplied HTML and rejects unsafe links and event handlers', () => {
    const html = renderContent(
      '<img src="/cover.jpg" onerror="alert(1)"><a href="javascript:alert(1)">bad</a><script>alert(1)</script>',
      'html',
    )
    expect(html).not.toMatch(/onerror|javascript:|<script/i)
    expect(html).toContain('bad')
    expect(html).toContain('loading="lazy"')
  })

  it('renders Markdown as sanitized HTML', () => {
    const html = renderContent('# 一篇小记\n\n- 清风\n- 湖水')
    expect(html).toContain('<h1 id="article-heading-1">一篇小记</h1>')
    expect(html).toContain('<li>湖水</li>')
  })

  it('highlights code tokens with the documented semantic classes', () => {
    const html = renderContent(`"""go"""
// 注释
var count = 42
fmt.Println("hello")
"""`)

    expect(html).toContain('class="tok-comment"')
    expect(html).toContain('class="tok-keyword"')
    expect(html).toContain('class="tok-variable"')
    expect(html).toContain('class="tok-number"')
    expect(html).toContain('class="tok-string"')
    expect(html).toContain('data-language="go"')
  })
})
