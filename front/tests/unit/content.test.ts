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

  it('opens absolute local article links in place and keeps external links separate', () => {
    const root = document.createElement('div')
    root.innerHTML = renderContent(
      `[本站](${window.location.origin}/posts/123?from=home) [外站](https://example.org/posts/123)`,
    )
    expect([...root.querySelectorAll('a')].map((link) => link.target)).toEqual(['', '_blank'])
  })

  it('renders Markdown as sanitized HTML', () => {
    const html = renderContent('# 一篇小记\n\n- 清风\n- 湖水')
    expect(html).toContain('<h1 id="article-heading-1">一篇小记</h1>')
    expect(html).toContain('<li>湖水</li>')
  })

  it('can preserve single line breaks for notice content while still rendering lists', () => {
    const html = renderContent('第一行\n第二行\n\n- 第一项\n- 第二项', 'markdown', { breaks: true })
    expect(html).toContain('第一行<br>第二行')
    expect(html).toContain('<li>第一项</li>')
    expect(html).toContain('<li>第二项</li>')
  })

  it('renders standalone and Markdown article-content images through the static path', () => {
    const html = renderContent(`content_image1795265818000.jpg

![第二张](content_image1795265818001.jpg)`)

    expect(html).toContain('src="/static/articlecontent/content_image1795265818000.jpg"')
    expect(html).toContain('src="/static/articlecontent/content_image1795265818001.jpg"')
    expect(html).toContain('loading="lazy"')
  })

  it('renders operator-owned content names and keeps .jpg suffix mandatory', () => {
    const html = renderContent('article_content_noviterra_time_1797320446263.jpg')
    expect(html).toContain('src="/static/articlecontent/article_content_noviterra_time_1797320446263.jpg"')
    expect(html).toContain('article-content-image')
    const png = renderContent('article_content_noviterra_time_1797320446263.png')
    expect(png).not.toContain('src="/static/articlecontent/')
    expect(png).toContain('article_content_noviterra_time_1797320446263.png')
  })
  it('shows raw text for content images with unmatched names', () => {
    const html = renderContent('![坏掉的](random-name.jpg)')
    expect(html).not.toContain('<img')
    expect(html).toContain('random-name.jpg')
  })
  it('rejects content images that try to escape the static directory', () => {
    const html = renderContent('![bad](../content_image1795265818000.jpg)')

    expect(html).not.toContain('<img')
  })

  it('keeps local image placeholders visible in the editor preview', () => {
    const html = renderContent('"""image_image1"""', 'markdown', {
      previewImages: { image1: 'blob:local-preview' },
    })

    expect(html).toContain('src="blob:local-preview"')
    expect(html).toContain('article-content-image')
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

describe('code block languages', () => {
  it.each([
    ['go', 'func main() {}', 'func', '// 注释'],
    ['python', 'def main():', 'def', '# 注释'],
    ['c', 'int main(void)', 'int', '/* 注释 */'],
    ['cpp', 'constexpr int size = 2;', 'constexpr', '// 注释'],
    ['sql', 'SELECT id FROM users', 'SELECT', '-- 注释'],
    ['.api', '@handler Login', '@handler', '// 登录'],
    ['.proto', 'rpc Register(RegisterRequest) returns(Response);', 'rpc', '// 注册账号'],
    ['.yaml', 'service-name: "web #1"', 'service-name', '# 名称'],
    ['.env', 'SITE_NAME="Noviterra"', 'SITE_NAME', '# 名称'],
    ['.lua', 'local s = [[--string]]', 'local', '--[[ 注释 ]]'],
  ])('highlights %s code without changing the source', (language, line, keyword, comment) => {
    const root = document.createElement('div')
    const source = [line, comment].join('\n')
    root.innerHTML = renderContent(['```' + language, source, '```'].join('\n'))
    expect(root.querySelector('pre')?.dataset.language).toBe(language.replace(/^\./, ''))
    expect(root.querySelector('code')?.textContent?.trimEnd()).toBe(source)
    expect(root.querySelector('.tok-keyword')?.textContent).toBe(keyword)
    expect(root.querySelector('.tok-comment')?.textContent).toBe(comment)
  })

  it.each([
    ['shell', '# example', 'echo', '${name}'],
    ['powershell', '<# example #>', 'Write-Output', '$env:Path'],
    ['cmd', 'REM example', 'ECHO', '%name%'],
  ])('highlights %s while preserving the original command text', (language, comment, command, variable) => {
    const code = [comment, command + ' ' + variable].join('\n')
    const root = document.createElement('div')
    root.innerHTML = renderContent(['"""' + language + '"""', code, '"""'].join('\n'))
    const block = root.querySelector(`pre[data-language="${language}"]`)!
    expect(block.querySelector('code')?.textContent?.trimEnd()).toBe(code)
    expect(block.querySelector('.tok-comment')?.textContent).toBe(comment)
    expect(block.querySelector('.tok-keyword')?.textContent).toBe(command)
    expect(block.querySelector('.tok-variable')?.textContent).toBe(variable)
  })
})

describe('fenced block copy affordance', () => {
  it('adds a copy button to rendered code blocks', () => {
    const html = renderContent('```go\nfmt.Println("hello")\n```', 'markdown')
    expect(html).toContain('data-language="go"')
    expect(html).toContain('copy-trigger')
    expect(html).toContain('复制这段代码')
  })
})
