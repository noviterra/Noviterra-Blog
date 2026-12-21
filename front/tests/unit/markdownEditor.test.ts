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
    (item) => item.textContent?.trim() === label,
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

afterEach(() => {
  for (const app of mountedApps.splice(0)) app.unmount()
  document.body.replaceChildren()
  vi.restoreAllMocks()
})

describe('unified Markdown editor', () => {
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
    expect(article.host.querySelector('.toolbar-actions')?.textContent).toContain('图片')

    const notice = mountEditor({ modelValue: '', variant: 'notice' })
    expect(notice.host.querySelector('.toolbar-actions')?.textContent).not.toContain('图片')
    const event = pasteFiles(notice.editor(), [first])
    await nextTick()

    expect(event.defaultPrevented).toBe(true)
    expect(notice.state.images).toHaveLength(0)
    expect(notice.state.imageErrors).toEqual(['该输入框不支持图片输入。'])
  })
})
