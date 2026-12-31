import { createApp, nextTick, type App } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import MarkdownEditor from '@/components/posts/MarkdownEditor.vue'

interface EditorEventState {
  value: string
  images: Array<{ filename: string }>
  imageErrors: string[]
}

const mountedApps: App[] = []

function mountEditor(props: Record<string, unknown> = {}) {
  const host = document.createElement('div')
  document.body.append(host)
  const state: EditorEventState = { value: String(props.modelValue || ''), images: [], imageErrors: [] }
  const app = createApp(MarkdownEditor, {
    ...props,
    modelValue: state.value,
    'onUpdate:modelValue': (value: string) => {
      state.value = value
    },
    onContentImage: (image: { filename: string }) => {
      state.images.push(image)
    },
    onContentImageError: (message: string) => {
      state.imageErrors.push(message)
    },
  })
  app.mount(host)
  mountedApps.push(app)
  return {
    app,
    host,
    state,
    editor: () => host.querySelector<HTMLElement>('.editor-surface')!,
  }
}

function toolbarButton(host: HTMLElement, label: string): HTMLButtonElement {
  const button = [...host.querySelectorAll<HTMLButtonElement>('.toolbar-actions button')].find(
    (item) => (item.getAttribute('aria-label') || item.textContent?.trim()) === label,
  )
  if (!button) throw new Error(`missing toolbar button: ${label}`)
  return button
}

function pasteFiles(editor: HTMLElement, files: File[]) {
  const event = new Event('paste', { bubbles: true, cancelable: true }) as ClipboardEvent
  Object.defineProperty(event, 'clipboardData', {
    value: {
      files,
      getData: () => '',
    },
  })
  editor.dispatchEvent(event)
  return event
}

function firstTextNode(element: Node): Text | null {
  const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT)
  return walker.nextNode() as Text | null
}

function setCaret(text: Text, offset: number) {
  const range = document.createRange()
  range.setStart(text, offset)
  range.collapse(true)
  const selection = window.getSelection()
  selection?.removeAllRanges()
  selection?.addRange(range)
}

function pressEnter(editor: HTMLElement) {
  const event = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
  editor.dispatchEvent(event)
  return event
}

afterEach(() => {
  for (const app of mountedApps.splice(0)) app.unmount()
  document.body.replaceChildren()
  vi.restoreAllMocks()
})

describe('unified Markdown editor', () => {
  it.each(['notice', 'knowledge'])(
    'shares formatting and the outline without image import in %s',
    async (variant) => {
      const { host, editor, state } = mountEditor({ variant, modelValue: '内容123' })
      setCaret(firstTextNode(editor().querySelector('p')!)!, 2)
      toolbarButton(host, '六级标题').click()
      toolbarButton(host, '右对齐').click()
      pressEnter(editor())
      await nextTick()
      expect([...host.querySelectorAll('.outline-list button')].map((item) => item.textContent)).toEqual([
        '内容',
        '123',
      ])
      expect(state.value).toContain('###### 123')
      expect(editor().querySelectorAll('h6')[1]?.style.textAlign).toBe('right')
      expect(host.querySelector('.preview-panel, [aria-label="图片"], input[type="file"]')).toBeNull()
    },
  )

  it('jumps to the selected heading even when its text is repeated', async () => {
    const { host, editor } = mountEditor({ modelValue: '# 同名\n\n##### 同名' })
    const target = editor().querySelector('h5')!
    target.scrollIntoView = vi.fn()
    await nextTick()
    host.querySelectorAll<HTMLButtonElement>('.outline-list button')[1]!.click()
    expect(target.scrollIntoView).toHaveBeenCalledWith({ block: 'start' })
    expect(target.contains(window.getSelection()!.anchorNode)).toBe(true)
  })

  it.each(['无序列表', '有序列表', '引用', '五级标题'])('toggles %s off without losing text', (label) => {
    const { host, editor, state } = mountEditor({ modelValue: '**格式**' })
    setCaret(firstTextNode(editor().querySelector('p')!)!, 1)
    toolbarButton(host, label).click()
    expect(editor().firstElementChild?.tagName).not.toBe('P')
    toolbarButton(host, label).click()
    expect(editor().firstElementChild?.tagName).toBe('P')
    expect(state.value).toBe('**格式**')
  })

  it('keeps a normal, editable line between two list items on the second Enter', async () => {
    const { editor, state } = mountEditor({ modelValue: '- 1\n- 2' })
    setCaret(firstTextNode(editor().querySelector('li')!)!, 1)
    pressEnter(editor())
    await nextTick()
    expect(editor().querySelectorAll('li')).toHaveLength(3)
    pressEnter(editor())
    await nextTick()
    expect([...editor().children].map((el) => el.tagName)).toEqual(['UL', 'P', 'UL', 'P'])
    const gap = editor().children[1]!
    expect(gap.contains(window.getSelection()!.anchorNode)).toBe(true)
    expect([...editor().querySelectorAll('li')].map((item) => item.textContent)).toEqual(['1', '2'])
    const reopened = mountEditor({ modelValue: state.value })
    expect(reopened.editor().children[1]?.tagName).toBe('P')
    gap.textContent = '中间段落'
    editor().dispatchEvent(new Event('input'))
    expect(state.value).toBe('- 1\n\n中间段落\n\n- 2')
  })

  it('moves the entire heading, keeps inline formatting, and toggles the same level off', async () => {
    const { editor, host, state } = mountEditor({ modelValue: '###### **内容123**' })
    setCaret(firstTextNode(editor().querySelector('h6')!)!, 0)
    pressEnter(editor())
    await nextTick()
    expect(editor().firstElementChild?.tagName).toBe('P')
    expect(editor().children[1]?.querySelector('strong')?.textContent).toBe('内容123')
    expect(editor().children[1]?.contains(window.getSelection()!.anchorNode)).toBe(true)
    expect(host.querySelector('.outline-list button')?.textContent).toBe('内容123')
    expect(host.querySelector('.preview-panel')).toBeNull()
    toolbarButton(host, '选择标题级别').click()
    toolbarButton(host, '六级标题').click()
    await nextTick()
    expect(editor().querySelector('h6')).toBeNull()
    expect(state.value).toContain('**内容123**')
    expect(host.querySelector('.outline-list button')).toBeNull()
  })

  it('keeps heading alignment on split and round trip, then returns to normal text at the end', async () => {
    const { editor, host, state } = mountEditor({ modelValue: '#### 内容123' })
    setCaret(firstTextNode(editor().querySelector('h4')!)!, 2)
    toolbarButton(host, '居中对齐').click()
    pressEnter(editor())
    await nextTick()
    const reopened = mountEditor({ modelValue: state.value })
    expect([...reopened.editor().querySelectorAll('h4')].map((el) => el.style.textAlign)).toEqual([
      'center',
      'center',
    ])
    const tail = editor().querySelectorAll('h4')[1]!
    setCaret(firstTextNode(tail)!, 3)
    pressEnter(editor())
    await nextTick()
    expect(tail.nextElementSibling?.tagName).toBe('P')
    expect(tail.nextElementSibling?.contains(window.getSelection()!.anchorNode)).toBe(true)
  })

  it.each(['go', 'text_green'])('saves a %s description separately from the block body', (language) => {
    const { editor, state } = mountEditor({ modelValue: '```' + language + '\nhello\n```' })
    const title = editor().querySelector<HTMLInputElement>('.fence-description')!
    title.value = '示例 `A` & <img src=x>'
    title.dispatchEvent(new Event('input', { bubbles: true }))
    const reopened = mountEditor({ modelValue: state.value }).editor()
    expect(reopened.querySelector<HTMLInputElement>('.fence-description')?.value).toBe(title.value)
    expect(reopened.querySelector('.fence-input')?.textContent).toBe('hello')
    expect(reopened.querySelector('.copy-trigger')).toBeTruthy()
  })

  it('offers only supported code languages and keeps text blocks separate', () => {
    const { editor } = mountEditor({ modelValue: '```go\nfunc main() {}\n```\n\n```text\nhello\n```' })
    expect([...editor().querySelectorAll('option')].map((item) => item.value)).toEqual([
      'go',
      'python',
      'c',
      'cpp',
      'shell',
      'powershell',
      'cmd',
      'sql',
      'api',
      'proto',
      'yaml',
      'env',
      'lua',
    ])
    expect(editor().querySelector('.editor-text-fence .fence-input')?.textContent).toBe('hello')
    expect(editor().querySelector('.editor-text-fence .fence-highlight')).toBeNull()
  })

  it('refreshes the editor highlight on input and language change without serializing the overlay', () => {
    const { editor, state } = mountEditor({ modelValue: '```.proto\nservice Demo {}\n```' })
    const select = editor().querySelector('select')!
    const input = editor().querySelector<HTMLElement>('.fence-input')!
    const layer = editor().querySelector('.fence-highlight')!
    expect(select.value).toBe('proto')
    expect(layer.querySelector('.tok-keyword')?.textContent).toBe('service')
    input.textContent = 'rpc Register() // 注册'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    expect(layer.querySelector('.tok-keyword')?.textContent).toBe('rpc')
    expect(layer.querySelector('.tok-comment')?.textContent).toBe('// 注册')
    select.value = 'lua'
    select.dispatchEvent(new Event('change', { bubbles: true }))
    expect(layer.querySelector('.tok-keyword')).toBeNull()
    expect(layer.querySelector('.tok-comment')).toBeNull()
    expect(state.value).toBe('```lua\nrpc Register() // 注册\n```')
  })

  it('excludes the trailing browser placeholder from highlighted and saved code', () => {
    const { editor, state } = mountEditor({ modelValue: '```lua\n\n```' })
    const input = editor().querySelector<HTMLElement>('.fence-input')!
    input.innerHTML = 'local x = 1<br><br>'
    // jsdom 不计算 innerText，模拟浏览器为最后一个空行加上占位 br。
    Object.defineProperty(input, 'innerText', { value: 'local x = 1\n\n' })
    input.dispatchEvent(new Event('input', { bubbles: true }))
    expect(editor().querySelector('.fence-highlight')?.textContent).toBe('local x = 1\n')
    expect(state.value).toBe('```lua\nlocal x = 1\n\n```')
  })

  it.each(['shell', 'powershell', 'cmd', 'api', 'proto', 'yaml', 'env', 'lua'])(
    'keeps %s selected after saving and reopening',
    (language) => {
      const { editor, state } = mountEditor({ modelValue: '```bash\necho hello\n```' })
      const select = editor().querySelector('select')!
      select.value = language
      select.dispatchEvent(new Event('change', { bubbles: true }))
      expect(state.value).toBe('```' + language + '\necho hello\n```')
      const reopened = mountEditor({ modelValue: state.value })
      expect(reopened.editor().querySelector('select')?.value).toBe(language)
    },
  )

  it('disables browser spell checking on the content editable surface', () => {
    const { editor } = mountEditor({ modelValue: 'coa' })
    expect(editor().getAttribute('spellcheck')).toBe('false')
  })

  it('replaces the first empty line when a block format is inserted', async () => {
    const { host, editor } = mountEditor({ modelValue: '' })

    toolbarButton(host, '一级标题').click()
    await nextTick()

    expect(editor().firstElementChild?.tagName).toBe('H1')
    expect(editor().children).toHaveLength(2)
    expect(editor().children[1]?.tagName).toBe('P')
    expect(editor().querySelector('p')?.textContent).toBe('')
  })

  it('inserts a full-line format below a non-empty current line', async () => {
    const { host, editor } = mountEditor({ modelValue: '当前内容' })

    toolbarButton(host, '代码块').click()
    await nextTick()

    expect(editor().children[0]?.tagName).toBe('P')
    expect(editor().children[0]?.textContent).toBe('当前内容')
    expect(editor().children[1]?.classList.contains('editor-code-fence')).toBe(true)
  })

  it('applies headings and lists to the non-empty current line without adding a line', async () => {
    const { host, editor, state } = mountEditor({ modelValue: '当前行内容' })
    setCaret(firstTextNode(editor().querySelector('p')!)!, 2)

    toolbarButton(host, '二级标题').click()
    await nextTick()

    expect(editor().children[0]?.tagName).toBe('H2')
    expect(editor().children[0]?.textContent).toBe('当前行内容')
    expect(state.value).toBe('## 当前行内容')
    expect(window.getSelection()?.anchorOffset).toBe(2)

    toolbarButton(host, '无序列表').click()
    await nextTick()

    expect(editor().children[0]?.tagName).toBe('UL')
    expect(editor().querySelector('ul > li')?.textContent).toBe('当前行内容')
    expect(state.value).toBe('- 当前行内容')
    expect(window.getSelection()?.anchorOffset).toBe(2)

    toolbarButton(host, '三级标题').click()
    await nextTick()

    expect(editor().children[0]?.tagName).toBe('H3')
    expect(editor().children[0]?.textContent).toBe('当前行内容')
    expect(state.value).toBe('### 当前行内容')
  })

  it('converts only the current list item when applying a heading', async () => {
    const { host, editor, state } = mountEditor({
      modelValue: ['- 第一项', '- 第二项', '- 第三项'].join('\n'),
    })
    const items = [...editor().querySelectorAll('ul > li')]
    setCaret(firstTextNode(items[1]!)!, 2)

    toolbarButton(host, '二级标题').click()
    await nextTick()

    expect([...editor().children].slice(0, 3).map((element) => element.tagName)).toEqual(['UL', 'H2', 'UL'])
    expect(editor().children[1]?.textContent).toBe('第二项')
    expect(state.value).toBe('- 第一项\n\n## 第二项\n\n- 第三项')
  })

  it('splits the current line at the caret when Enter is pressed in formatted text', async () => {
    const { editor, state } = mountEditor({
      modelValue: '**后端采用 Go 1.25 + go-zero 1.10（REST + gRPC 微服务架构）**',
    })
    const text = firstTextNode(editor().querySelector('strong')!)!
    setCaret(text, text.data.indexOf('go-zero'))

    const event = pressEnter(editor())
    await nextTick()

    const paragraphs = [...editor().querySelectorAll(':scope > p')]
    expect(event.defaultPrevented).toBe(true)
    expect(paragraphs[0]?.textContent).toBe('后端采用 Go 1.25 + ')
    expect(paragraphs[1]?.textContent).toBe('go-zero 1.10（REST + gRPC 微服务架构）')
    expect(paragraphs[0]?.querySelector('strong')).not.toBeNull()
    expect(paragraphs[1]?.querySelector('strong')).not.toBeNull()
    expect(paragraphs[1]?.contains(window.getSelection()?.anchorNode || null)).toBe(true)
    expect(window.getSelection()?.anchorOffset).toBe(0)
    expect(state.value).toBe('**后端采用 Go 1.25 + **\n\n**go-zero 1.10（REST + gRPC 微服务架构）**')
  })

  it('splits a list item and heading at the caret when Enter is pressed mid-line', async () => {
    const listEditor = mountEditor({ modelValue: '- 前半段后半段' })
    const item = listEditor.editor().querySelector('li')!
    setCaret(firstTextNode(item)!, 3)
    pressEnter(listEditor.editor())
    await nextTick()

    const items = [...listEditor.editor().querySelectorAll('li')]
    expect(items.map((element) => element.textContent)).toEqual(['前半段', '后半段'])
    expect(listEditor.state.value).toBe('- 前半段\n- 后半段')

    const headingEditor = mountEditor({ modelValue: '## 标题内容' })
    setCaret(firstTextNode(headingEditor.editor().querySelector('h2')!)!, 2)
    pressEnter(headingEditor.editor())
    await nextTick()

    expect(headingEditor.editor().children[0]?.tagName).toBe('H2')
    expect(headingEditor.editor().children[0]?.textContent).toBe('标题')
    expect(headingEditor.editor().children[1]?.tagName).toBe('H2')
    expect(headingEditor.editor().children[1]?.textContent).toBe('内容')
    expect(headingEditor.state.value).toBe('## 标题\n\n## 内容')
  })

  it('renders common Markdown formats as editable visual blocks', () => {
    const { editor } = mountEditor({
      modelValue: [
        '# 标题',
        '',
        '**粗体**、*斜体*、~~删除线~~、`代码`、[链接](https://example.com)',
        '',
        '1. 第一项',
        '',
        '> 引用内容',
        '',
        '---',
      ].join('\n'),
    })

    expect(editor().querySelector('h1')?.textContent).toBe('标题')
    expect(editor().querySelector('strong')?.textContent).toBe('粗体')
    expect(editor().querySelector('em')?.textContent).toBe('斜体')
    expect(editor().querySelector('s, del')?.textContent).toBe('删除线')
    expect(editor().querySelector('code.inline-code')?.textContent).toBe('代码')
    expect(editor().querySelector('ol > li')?.textContent).toBe('第一项')
    expect(editor().querySelector('blockquote')?.textContent).toContain('引用内容')
    expect(editor().querySelector('.editor-rule-block')).not.toBeNull()
  })

  it('keeps paragraphs after a standard backtick text block outside the editor fence', () => {
    const { editor } = mountEditor({
      modelValue: [
        '```text_blue',
        'Noviterra/',
        '├── front/',
        '└── static/',
        '```',
        '',
        '文档位于 doc/project/。',
        '',
        '仓库当前尚未添加 LICENSE 文件。',
      ].join('\n'),
    })

    const children = [...editor().children]
    expect(children[0]?.classList.contains('editor-text-fence')).toBe(true)
    expect(children[0]?.querySelector('.fence-input')?.textContent).toBe(
      'Noviterra/\n├── front/\n└── static/',
    )
    expect(children[0]?.textContent).not.toContain('文档位于')
    expect(children[1]?.tagName).toBe('P')
    expect(children[1]?.textContent).toBe('文档位于 doc/project/。')
    expect(children[2]?.tagName).toBe('P')
    expect(children[2]?.textContent).toBe('仓库当前尚未添加 LICENSE 文件。')
  })

  it('keeps links out of the Tab order and inserts visible indent spaces', async () => {
    const { editor, state } = mountEditor({
      modelValue: ['[示例](https://example.com)', '', '后文'].join('\n\n'),
    })
    const link = editor().querySelector<HTMLAnchorElement>('.inline-link')!
    const paragraph = editor().querySelectorAll('p')[1]!
    const text = firstTextNode(paragraph)!
    const range = document.createRange()
    range.setStart(text, 0)
    range.collapse(true)
    const selection = window.getSelection()!
    selection.removeAllRanges()
    selection.addRange(range)

    const event = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })
    editor().dispatchEvent(event)
    await nextTick()

    expect(link.tabIndex).toBe(-1)
    expect(event.defaultPrevented).toBe(true)
    expect(document.activeElement).not.toBe(link)
    expect(state.value.endsWith('\u00a0\u00a0后文')).toBe(true)
  })

  it('renders raw Markdown shortcuts and legacy colors without showing source markers', async () => {
    const { editor, state } = mountEditor({
      modelValue: '"""red旧版红色文字"""',
    })
    const color = editor().querySelector<HTMLElement>('.inline-text-color')!
    expect(color.textContent).toBe('旧版红色文字')
    expect(color.dataset.inlineColor).toBe('red')

    const paragraph = editor().querySelector('p')!
    paragraph.replaceChildren(document.createTextNode('**粗体**'))
    const text = firstTextNode(paragraph)!
    const range = document.createRange()
    range.setStart(text, text.length)
    range.collapse(true)
    const selection = window.getSelection()!
    selection.removeAllRanges()
    selection.addRange(range)
    editor().dispatchEvent(new InputEvent('input', { bubbles: true, inputType: 'insertText' }))
    await nextTick()

    expect(editor().querySelector('strong')?.textContent).toBe('粗体')
    const strong = editor().querySelector('strong')!
    strong.after(document.createTextNode(' /'))
    const slashText = strong.nextSibling as Text
    range.setStart(slashText, slashText.length)
    range.collapse(true)
    selection.removeAllRanges()
    selection.addRange(range)
    editor().dispatchEvent(new InputEvent('input', { bubbles: true, inputType: 'insertText' }))
    await nextTick()

    expect(editor().querySelector('.command-menu')).toBeNull()
    expect(state.value).toBe('**粗体** /')
  })

  it('uses image1/image2 placeholders and blocks images outside article editors', async () => {
    const createObjectURL = vi.fn(() => 'blob:local-preview')
    vi.stubGlobal('URL', { ...URL, createObjectURL, revokeObjectURL: vi.fn() })
    const article = mountEditor({ modelValue: '', variant: 'article' })
    const first = new File(['first'], 'first.png', { type: 'image/png' })
    const second = new File(['second'], 'second.png', { type: 'image/png' })

    pasteFiles(article.editor(), [first])
    pasteFiles(article.editor(), [second])
    await nextTick()

    expect(article.state.images.map((image) => image.filename)).toEqual(['image1', 'image2'])
    expect(article.state.value).toContain('"""image_image1"""')
    expect(article.state.value).toContain('"""image_image2"""')
    expect(article.host.querySelector('.toolbar-actions [aria-label="图片"]')).not.toBeNull()

    const notice = mountEditor({ modelValue: '', variant: 'notice' })
    expect(notice.host.querySelector('.toolbar-actions [aria-label="图片"]')).toBeNull()
    const event = pasteFiles(notice.editor(), [first])
    await nextTick()

    expect(event.defaultPrevented).toBe(true)
    expect(notice.state.images).toHaveLength(0)
    expect(notice.state.imageErrors).toEqual(['该输入框不支持图片输入。'])
  })
})
