<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import ArticleBody from '@/components/posts/ArticleBody.vue'
import {
  CONTENT_IMAGE_MAX_BYTES,
  contentImageMarkdown,
  contentImagePreviewSources,
  isContentImageFilename,
  newContentImageFilename,
  type ContentImagePaste,
} from '@/utils/contentImage'
import {
  inlineTextColors,
  isInlineTextColor,
  parseMarkdownBlocks,
  parseInlineLinkPayload,
  textBlockColor,
  textBlockColors,
  type InlineTextColor,
  type MarkdownBlock,
  type TextBlockColor,
} from '@/utils/markdown'

const props = defineProps<{
  modelValue: string
  previewImages?: Record<string, string>
  imageStatuses?: Record<string, 'pending' | 'uploading' | 'ready' | 'error'>
  imageStatusText?: string
  toolbarTarget?: string
  /** 公告正文复用文章编辑器的换行与列表能力 不开放代码块、标题和图片 */
  variant?: 'article' | 'notice'
}>()
const emit = defineEmits<{
  'update:modelValue': [value: string]
  'content-image': [payload: ContentImagePaste]
  'remove-content-image': [filename: string]
  'content-image-error': [message: string]
}>()

type Command =
  | { kind: 'heading'; level: 1 | 2 | 3; label: string; hint: string }
  | { kind: 'list'; label: string; hint: string }
  | { kind: 'code'; language: string; label: string; hint: string }
  | { kind: 'text'; label: string; hint: string }

const articleCommands: Command[] = [
  { kind: 'heading', level: 1, label: '一级标题', hint: '# 标题' },
  { kind: 'heading', level: 2, label: '二级标题', hint: '## 标题' },
  { kind: 'heading', level: 3, label: '三级标题', hint: '### 标题' },
  { kind: 'list', label: '无序列表', hint: '- 列表项' },
  { kind: 'code', language: 'go', label: '代码块', hint: '"""go"""' },
  { kind: 'text', label: '文本框', hint: '"""text"""' },
]
const isNoticeEditor = computed(() => props.variant === 'notice')
const commands = computed(() =>
  isNoticeEditor.value ? articleCommands.filter((command) => command.kind === 'list') : articleCommands,
)
const toolbarLabel = computed(() =>
  isNoticeEditor.value ? '公告正文 · 回车换行 · - 加空格创建列表' : '正文 · 输入 / 选择格式',
)
const editorPlaceholder = computed(() =>
  isNoticeEditor.value
    ? '输入公告正文；回车分段，输入 - 加空格创建列表…'
    : '输入正文，或输入 / 选择标题、列表、代码块、文本框…',
)
const editorLabel = computed(() => (isNoticeEditor.value ? '公告正文' : '文章正文'))

const editor = ref<HTMLDivElement>()
const imageInput = ref<HTMLInputElement>()
const menuOpen = ref(false)
const menuIndex = ref(0)
const menuStyle = ref<Record<string, string>>({})
const isEmpty = ref(true)
const colorMenuOpen = ref(false)
const linkDialogOpen = ref(false)
const linkText = ref('')
const linkUrl = ref('')
const linkUrlInput = ref<HTMLInputElement>()
const inlinePopoverStyle = ref<Record<string, string>>({})
const hasInlineSelection = ref(false)
let lastMarkdown = props.modelValue
let slashBlock: HTMLElement | null = null
let savedInlineRange: Range | null = null
let selectedInlineLink: HTMLAnchorElement | null = null
let pendingImageAnchor: HTMLElement | null = null

const inlineColorLabels: Record<InlineTextColor, string> = {
  red: '红色',
  orange: '橙色',
  green: '绿色',
  purple: '紫色',
  gray: '灰色',
  black: '黑色',
}

watch(
  () => props.modelValue,
  (value) => {
    if (!editor.value || value === lastMarkdown) return
    lastMarkdown = value
    renderMarkdown(value)
  },
)

onMounted(() => renderMarkdown(props.modelValue))

function renderMarkdown(value: string) {
  if (!editor.value) return
  clearSelectedInlineLink()
  colorMenuOpen.value = false
  linkDialogOpen.value = false
  savedInlineRange = null
  editor.value.replaceChildren()
  for (const block of parseMarkdownBlocks(value)) {
    editor.value.append(createBlock(block))
  }
  ensureTrailingParagraph()
  isEmpty.value = !value.trim()
}

function createInlineLink(url: string, note: string): HTMLAnchorElement {
  const link = document.createElement('a')
  link.className = 'inline-link'
  link.contentEditable = 'false'
  link.tabIndex = 0
  link.dataset.inlineLink = url
  link.textContent = note || url
  link.title = url
  return link
}

function appendInlineContent(parent: HTMLElement, source: string) {
  if (!source) return
  const pattern = /"""link\{([\s\S]*?)\}"""|"""([a-z]+)([\s\S]*?)"""|\*\*([\s\S]+?)\*\*/g
  let lastIndex = 0
  for (const match of source.matchAll(pattern)) {
    const index = match.index ?? 0
    if (index > lastIndex) parent.append(document.createTextNode(source.slice(lastIndex, index)))

    const linkPayload = match[1]
    const color = match[2]?.toLowerCase()
    const coloredText = match[3] || ''
    const boldText = match[4]
    if (linkPayload !== undefined) {
      const payload = parseInlineLinkPayload(linkPayload)
      const display = payload.text || payload.url
      if (display) {
        parent.append(createInlineLink(payload.url, display))
        parent.append(document.createTextNode('\u200b'))
      } else parent.append(document.createTextNode(match[0]))
    } else if (isInlineTextColor(color)) {
      const span = document.createElement('span')
      span.className = 'inline-text-color'
      span.dataset.inlineColor = color
      appendInlineContent(span, coloredText)
      parent.append(span)
    } else if (boldText !== undefined) {
      const strong = document.createElement('strong')
      appendInlineContent(strong, boldText)
      parent.append(strong)
    } else {
      parent.append(document.createTextNode(match[0]))
    }
    lastIndex = index + match[0].length
  }
  if (lastIndex < source.length) parent.append(document.createTextNode(source.slice(lastIndex)))
}

function createBlock(block: MarkdownBlock): HTMLElement {
  if (block.type === 'heading') {
    const element = document.createElement(`h${block.level || 1}`)
    markBlock(element)
    appendInlineContent(element, block.content)
    return element
  }
  if (block.type === 'list') {
    return createList(block.content.split('\n'))
  }
  if (block.type === 'image') {
    return createContentImageBlock(block.content, props.previewImages?.[block.content] || '')
  }
  if (block.type === 'code' || block.type === 'text') {
    return createFence(block.type, block.language || 'text', block.content)
  }
  const reference = block.content.trim()
  if (!isNoticeEditor.value && isContentImageFilename(reference)) {
    return createContentImageBlock(reference, props.previewImages?.[reference] || '')
  }
  return createParagraph(false, block.content)
}

function markBlock<T extends HTMLElement>(element: T): T {
  element.dataset.editorBlock = 'true'
  return element
}

function createParagraph(empty = false, content = ''): HTMLParagraphElement {
  const paragraph = markBlock(document.createElement('p'))
  if (content) appendInlineContent(paragraph, content)
  else if (empty) paragraph.append(document.createElement('br'))
  return paragraph
}

function createList(items: string[]): HTMLUListElement {
  const list = markBlock(document.createElement('ul'))
  for (const item of items.length ? items : ['']) {
    const li = document.createElement('li')
    if (item) appendInlineContent(li, item)
    else li.append(document.createElement('br'))
    list.append(li)
  }
  return list
}

/** 文本框配色 与全局 .highlight-block 的 data-text-color 一一对应 */
const textColorLabels: Record<TextBlockColor, string> = {
  blue: '淡蓝',
  green: '青绿',
  amber: '暖橙',
  red: '浅红',
  purple: '雾紫',
  gray: '素灰',
}
let openPalette: { wrapper: HTMLElement; palette: HTMLElement } | null = null
function closeColorPalette() {
  if (!openPalette) return
  openPalette.palette.hidden = true
  const trigger = openPalette.wrapper.querySelector<HTMLElement>('.fence-color')
  trigger?.setAttribute('aria-expanded', 'false')
  openPalette = null
}
function onPalettePointerDown(event: PointerEvent) {
  if (openPalette && event.target instanceof Node && !openPalette.wrapper.contains(event.target))
    closeColorPalette()
  if (!(event.target instanceof Element)) return
  if (
    colorMenuOpen.value &&
    !event.target.closest('.inline-color-menu') &&
    !event.target.closest('[data-inline-toolbar="color"]')
  ) {
    colorMenuOpen.value = false
  }
  if (
    linkDialogOpen.value &&
    !event.target.closest('.inline-link-dialog') &&
    !event.target.closest('[data-inline-toolbar="link"]')
  ) {
    closeLinkDialog()
  }
}
function onPaletteKeyDown(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  if (openPalette) {
    const wrapper = openPalette.wrapper
    closeColorPalette()
    focusElement(wrapper)
    return
  }
  if (colorMenuOpen.value) {
    colorMenuOpen.value = false
    return
  }
  if (linkDialogOpen.value) {
    closeLinkDialog()
  }
}
onMounted(() => {
  document.addEventListener('pointerdown', onPalettePointerDown)
  document.addEventListener('keydown', onPaletteKeyDown)
  document.addEventListener('selectionchange', onInlineSelectionChange)
})
onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onPalettePointerDown)
  document.removeEventListener('keydown', onPaletteKeyDown)
  document.removeEventListener('selectionchange', onInlineSelectionChange)
})

function closestElement(node: Node | null): Element | null {
  if (!node) return null
  return node.nodeType === Node.TEXT_NODE ? node.parentElement : (node as Element)
}

function currentEditorRange(): Range | null {
  const selection = window.getSelection()
  if (!selection?.rangeCount || !editor.value) return null
  const range = selection.getRangeAt(0)
  if (!editor.value.contains(range.commonAncestorContainer)) return null
  return range
}

function inlineRoot(node: Node | null): HTMLElement | null {
  const element = closestElement(node)
  return element?.closest<HTMLElement>('p, h1, h2, h3, li') || null
}

function rangeInSingleInlineRoot(range: Range): boolean {
  const start = inlineRoot(range.startContainer)
  const end = inlineRoot(range.endContainer)
  const block = start?.closest<HTMLElement>('[data-editor-block]')
  return Boolean(start && start === end && !block?.dataset.blockType)
}

function rangeContainsInlineLink(range: Range): boolean {
  const ancestor = closestElement(range.commonAncestorContainer)?.closest('.inline-link')
  if (ancestor) return true
  return Boolean(range.cloneContents().querySelector('.inline-link'))
}

function selectRangeContents(element: Element) {
  const selection = window.getSelection()
  if (!selection) return
  const range = document.createRange()
  range.selectNodeContents(element)
  selection.removeAllRanges()
  selection.addRange(range)
}

function restoreInlineRange(): Range | null {
  editor.value?.focus()
  const selection = window.getSelection()
  if (!selection) return null
  if (savedInlineRange && editor.value?.contains(savedInlineRange.commonAncestorContainer)) {
    const range = savedInlineRange.cloneRange()
    selection.removeAllRanges()
    selection.addRange(range)
    return range
  }
  const paragraph = ensureTrailingParagraph()
  const range = document.createRange()
  range.selectNodeContents(paragraph)
  range.collapse(false)
  selection.removeAllRanges()
  selection.addRange(range)
  return range
}

function unwrapElement(element: Element) {
  const parent = element.parentNode
  if (!parent) return
  while (element.firstChild) parent.insertBefore(element.firstChild, element)
  parent.removeChild(element)
}

function setInlinePopoverPosition(anchor: HTMLElement, width: number) {
  const rect = anchor.getBoundingClientRect()
  const left = Math.max(8, Math.min(rect.left, window.innerWidth - width - 8))
  const top = Math.min(rect.bottom + 8, window.innerHeight - 260)
  inlinePopoverStyle.value = {
    left: `${left}px`,
    top: `${Math.max(8, top)}px`,
    width: `${width}px`,
  }
}

function toggleInlineBold() {
  const range = currentEditorRange()
  if (!range || range.collapsed || !range.toString().trim() || !rangeInSingleInlineRoot(range)) return
  const root = inlineRoot(range.commonAncestorContainer)
  if (!root) return
  editor.value?.focus()
  const existing = closestElement(range.commonAncestorContainer)?.closest('strong, b')
  if (existing && root.contains(existing)) {
    unwrapElement(existing)
    emitMarkdown()
    return
  }
  const fragment = range.extractContents()
  for (const element of [...fragment.querySelectorAll('strong, b')]) unwrapElement(element)
  const strong = document.createElement('strong')
  strong.append(fragment)
  range.insertNode(strong)
  selectRangeContents(strong)
  emitMarkdown()
  ensureTrailingParagraph()
}

function openInlineColorMenu(event: MouseEvent) {
  const range = currentEditorRange()
  if (!range || range.collapsed || !range.toString().trim() || rangeContainsInlineLink(range)) return
  if (!rangeInSingleInlineRoot(range)) return
  savedInlineRange = range.cloneRange()
  linkDialogOpen.value = false
  setInlinePopoverPosition(event.currentTarget as HTMLElement, 214)
  colorMenuOpen.value = true
}

function applyInlineColor(color: InlineTextColor) {
  colorMenuOpen.value = false
  const range = restoreInlineRange()
  if (!range || range.collapsed || !range.toString().trim() || rangeContainsInlineLink(range)) return
  const fragment = range.extractContents()
  for (const element of [...fragment.querySelectorAll('.inline-text-color')]) unwrapElement(element)
  const span = document.createElement('span')
  span.className = 'inline-text-color'
  span.dataset.inlineColor = color
  span.append(fragment)
  range.insertNode(span)
  selectRangeContents(span)
  emitMarkdown()
  ensureTrailingParagraph()
}

function openLinkDialog(event: MouseEvent) {
  const range = currentEditorRange()
  savedInlineRange = range?.cloneRange() || null
  linkText.value = range && !range.collapsed ? range.toString().trim() : ''
  linkUrl.value = ''
  colorMenuOpen.value = false
  closeColorPalette()
  setInlinePopoverPosition(event.currentTarget as HTMLElement, 340)
  linkDialogOpen.value = true
  void nextTick(() => linkUrlInput.value?.focus())
}

function closeLinkDialog() {
  linkDialogOpen.value = false
  savedInlineRange = null
}

function confirmInlineLink() {
  const url = linkUrl.value.trim()
  if (!url) return
  const note = linkText.value.trim()
  const range = restoreInlineRange()
  closeLinkDialog()
  if (!range) return
  const existingLink = closestElement(range.commonAncestorContainer)?.closest('.inline-link')
  if (existingLink) {
    range.setStartAfter(existingLink)
    range.collapse(true)
  } else if (!range.collapsed) {
    range.deleteContents()
  }
  const link = createInlineLink(url, note)
  range.insertNode(link)
  const spacer = document.createTextNode('\u200b')
  range.setStartAfter(link)
  range.insertNode(spacer)
  range.setStartAfter(spacer)
  range.collapse(true)
  const selection = window.getSelection()
  selection?.removeAllRanges()
  selection?.addRange(range)
  emitMarkdown()
  ensureTrailingParagraph()
}

function edgeInlineLink(node: Node | null, edge: 'start' | 'end'): HTMLAnchorElement | null {
  let current = node
  while (current) {
    if (current instanceof HTMLAnchorElement && current.classList.contains('inline-link')) return current
    if (current.nodeType === Node.TEXT_NODE) return null
    if (!(current instanceof Element)) return null
    current = edge === 'start' ? current.firstChild : current.lastChild
  }
  return null
}

function adjacentInlineLink(range: Range, direction: 'back' | 'forward'): HTMLAnchorElement | null {
  const container = range.startContainer
  const offset = range.startOffset
  if (container.nodeType === Node.TEXT_NODE) {
    const text = container as Text
    if (direction === 'back' && offset === 0) {
      let previous = text.previousSibling
      while (previous?.nodeType === Node.TEXT_NODE && !previous.textContent)
        previous = previous.previousSibling
      return edgeInlineLink(previous, 'end')
    }
    if (direction === 'forward' && offset === text.length) {
      let next = text.nextSibling
      while (next?.nodeType === Node.TEXT_NODE && !next.textContent) next = next.nextSibling
      return edgeInlineLink(next, 'start')
    }
    return null
  }
  if (!(container instanceof Element)) return null
  if (direction === 'back') {
    let previous = container.childNodes[offset - 1] || null
    while (previous?.nodeType === Node.TEXT_NODE && !previous.textContent) previous = previous.previousSibling
    return edgeInlineLink(previous, 'end')
  }
  let next = container.childNodes[offset] || null
  while (next?.nodeType === Node.TEXT_NODE && !next.textContent) next = next.nextSibling
  return edgeInlineLink(next, 'start')
}

function selectedInlineLinkFromRange(range: Range): HTMLAnchorElement | null {
  const direct = closestElement(range.commonAncestorContainer)?.closest<HTMLAnchorElement>('.inline-link')
  if (direct && range.toString().trim() === (direct.textContent || '').trim()) return direct
  const links = [...(editor.value?.querySelectorAll<HTMLAnchorElement>('.inline-link') || [])].filter(
    (link) => range.intersectsNode(link),
  )
  return links.length === 1 && range.toString().trim() === (links[0]?.textContent || '').trim()
    ? links[0] || null
    : null
}

function clearSelectedInlineLink() {
  selectedInlineLink?.classList.remove('is-link-selected')
  selectedInlineLink = null
}

function removeInlineLink(link: HTMLAnchorElement) {
  const parent = link.parentNode
  if (!parent) return
  const next = link.nextSibling
  clearSelectedInlineLink()
  link.remove()
  if (parent instanceof HTMLElement && !parent.textContent?.trim() && !parent.querySelector('br, img'))
    parent.append(document.createElement('br'))
  editor.value?.focus()
  const selection = window.getSelection()
  if (selection) {
    const range = document.createRange()
    if (next?.parentNode === parent) range.setStartBefore(next)
    else {
      range.selectNodeContents(parent)
      range.collapse(false)
    }
    range.collapse(true)
    selection.removeAllRanges()
    selection.addRange(range)
  }
  emitMarkdown()
  ensureTrailingParagraph()
}

function handleInlineLinkDeletion(event: KeyboardEvent): boolean {
  if (event.key !== 'Backspace' && event.key !== 'Delete') return false
  const selection = window.getSelection()
  if (!selection?.rangeCount) return false
  const range = selection.getRangeAt(0)
  if (!selection.isCollapsed) {
    const selected = selectedInlineLinkFromRange(range)
    if (!selected) return false
    event.preventDefault()
    removeInlineLink(selected)
    return true
  }
  const linkAtCaret = closestElement(range.startContainer)?.closest<HTMLAnchorElement>('.inline-link')
  if (linkAtCaret) {
    event.preventDefault()
    clearSelectedInlineLink()
    selectedInlineLink = linkAtCaret
    linkAtCaret.classList.add('is-link-selected')
    const linkRange = document.createRange()
    linkRange.selectNode(linkAtCaret)
    selection.removeAllRanges()
    selection.addRange(linkRange)
    hasInlineSelection.value = true
    return true
  }
  const adjacent = adjacentInlineLink(range, event.key === 'Backspace' ? 'back' : 'forward')
  if (!adjacent) return false
  event.preventDefault()
  clearSelectedInlineLink()
  selectedInlineLink = adjacent
  adjacent.classList.add('is-link-selected')
  const linkRange = document.createRange()
  linkRange.selectNode(adjacent)
  selection.removeAllRanges()
  selection.addRange(linkRange)
  hasInlineSelection.value = true
  return true
}

function onInlineSelectionChange() {
  const range = currentEditorRange()
  hasInlineSelection.value = Boolean(range && !range.collapsed && range.toString().trim())
  if (!selectedInlineLink) return
  if (!selectedInlineLink.isConnected) {
    clearSelectedInlineLink()
    return
  }
  const selection = window.getSelection()
  let intersects = false
  if (selection) {
    for (let index = 0; index < selection.rangeCount; index += 1) {
      intersects ||= selection.getRangeAt(index).intersectsNode(selectedInlineLink)
    }
  }
  if (!intersects) clearSelectedInlineLink()
}

/** 改配色即改语言位 序列化后就是一行的 """text_<color>""" */
function applyTextColor(wrapper: HTMLElement, color: TextBlockColor) {
  wrapper.dataset.language = 'text_' + color
  wrapper.dataset.textColor = color
  for (const option of wrapper.querySelectorAll<HTMLElement>('.color-option')) {
    option.setAttribute('aria-selected', option.dataset.textColor === color ? 'true' : 'false')
  }
  const chip = wrapper.querySelector<HTMLElement>('.fence-color')
  const label = wrapper.querySelector<HTMLElement>('.fence-color em')
  if (chip) chip.dataset.textColor = color
  if (label) label.textContent = textColorLabels[color]
  emitMarkdown()
}

function createTextColorPicker(wrapper: HTMLElement, language: string): HTMLElement {
  const current = textBlockColor(language)
  const holder = document.createElement('div')
  holder.className = 'fence-color-tools'

  const trigger = document.createElement('button')
  trigger.type = 'button'
  trigger.className = 'fence-color'
  trigger.dataset.textColor = current
  trigger.setAttribute('aria-haspopup', 'listbox')
  trigger.setAttribute('aria-expanded', 'false')
  trigger.title = '选择文本框颜色'
  const dot = document.createElement('i')
  const name = document.createElement('em')
  name.textContent = textColorLabels[current]
  trigger.append(dot, name)

  const palette = document.createElement('div')
  palette.className = 'color-palette'
  palette.contentEditable = 'false'
  palette.hidden = true
  palette.setAttribute('role', 'listbox')
  palette.setAttribute('aria-label', '文本框颜色')
  for (const color of textBlockColors) {
    const option = document.createElement('button')
    option.type = 'button'
    option.className = 'color-option'
    option.dataset.textColor = color
    option.setAttribute('role', 'option')
    option.setAttribute('aria-selected', String(color === current))
    const swatch = document.createElement('i')
    option.append(swatch, document.createTextNode(textColorLabels[color]))
    option.addEventListener('click', (event) => {
      event.preventDefault()
      event.stopPropagation()
      applyTextColor(wrapper, color)
      closeColorPalette()
    })
    palette.append(option)
  }

  trigger.addEventListener('click', (event) => {
    event.preventDefault()
    event.stopPropagation()
    if (openPalette?.palette === palette) {
      closeColorPalette()
      return
    }
    closeColorPalette()
    openPalette = { wrapper, palette }
    palette.hidden = false
    trigger.setAttribute('aria-expanded', 'true')
  })

  holder.append(trigger, palette)
  return holder
}

function createFence(type: 'code' | 'text', language: string, content: string): HTMLDivElement {
  const wrapper = document.createElement('div')
  wrapper.className = `editor-fence ${type === 'text' ? 'editor-text-fence' : 'editor-code-fence'}`
  wrapper.contentEditable = 'false'
  wrapper.dataset.editorBlock = 'true'
  wrapper.dataset.blockType = type
  wrapper.dataset.language = language

  const heading = document.createElement('div')
  heading.className = 'fence-heading'
  heading.contentEditable = 'false'
  const label = document.createElement('span')
  label.textContent = type === 'text' ? '文本框' : '代码块'
  heading.append(label)

  const tools = document.createElement('div')
  tools.className = 'fence-tools'
  tools.contentEditable = 'false'
  if (type === 'code') {
    const select = document.createElement('select')
    select.setAttribute('aria-label', '代码语言')
    const languages: Array<[string, string]> = [
      ['go', 'Go'],
      ['python', 'Python'],
      ['c', 'C'],
      ['cpp', 'C++'],
      ['js', 'JavaScript'],
      ['ts', 'TypeScript'],
      ['java', 'Java'],
      ['rust', 'Rust'],
      ['bash', 'Bash'],
      ['sql', 'SQL'],
      ['text', '纯文本'],
    ]
    for (const [value, text] of languages) {
      const option = document.createElement('option')
      option.value = value
      option.textContent = text
      option.selected = value === language
      select.append(option)
    }
    select.addEventListener('change', () => {
      wrapper.dataset.language = select.value
      emitMarkdown()
      focusFence(wrapper)
    })
    tools.append(select)
  }
  if (type === 'text') {
    wrapper.dataset.textColor = textBlockColor(language)
    tools.append(createTextColorPicker(wrapper, language))
    heading.addEventListener('click', (event) => {
      if ((event.target as HTMLElement).closest('.fence-remove')) return
      if ((event.target as HTMLElement).closest('.color-palette')) return
      wrapper.querySelector<HTMLButtonElement>('.fence-color')?.click()
    })
  }
  const remove = document.createElement('button')
  remove.type = 'button'
  remove.className = 'fence-remove'
  remove.title = type === 'text' ? '删除文本框' : '删除代码块'
  remove.setAttribute('aria-label', remove.title)
  remove.textContent = '×'
  remove.addEventListener('click', (event) => {
    event.preventDefault()
    const fallback = wrapper.nextElementSibling as HTMLElement | null
    wrapper.remove()
    const trailing = ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(fallback?.isConnected ? fallback : trailing))
  })
  tools.append(remove)
  heading.append(tools)

  const pre = document.createElement('pre')
  pre.className = 'fence-input'
  pre.contentEditable = 'true'
  pre.spellcheck = false
  pre.dataset.editorContent = 'true'
  pre.textContent = content
  wrapper.append(heading, pre)
  return wrapper
}

function createContentImageBlock(reference: string, temporaryPreviewUrl = ''): HTMLElement {
  const figure = document.createElement('figure')
  figure.className = 'editor-image-block'
  figure.contentEditable = 'false'
  figure.dataset.editorBlock = 'true'
  figure.dataset.blockType = 'image'
  figure.dataset.reference = reference

  const preview = document.createElement('div')
  preview.className = 'editor-image-preview'
  const image = document.createElement('img')
  image.alt = '正文图片预览'
  image.loading = 'lazy'
  image.decoding = 'async'
  const previewSources = contentImagePreviewSources(reference, temporaryPreviewUrl)
  if (previewSources.primary) image.src = previewSources.primary
  else preview.classList.add('preview-failed')
  let usingFallback = false
  image.addEventListener('error', () => {
    if (!usingFallback && previewSources.fallback) {
      usingFallback = true
      preview.classList.remove('preview-failed')
      image.src = previewSources.fallback
      return
    }
    preview.classList.add('preview-failed')
  })
  preview.append(image)

  const caption = document.createElement('figcaption')
  const label = document.createElement('span')
  label.dataset.imageStatus = 'true'
  label.textContent = imageStatusLabel(reference)
  const remove = document.createElement('button')
  remove.type = 'button'
  remove.className = 'image-remove'
  remove.textContent = '移除图片'
  remove.addEventListener('click', (event) => {
    event.preventDefault()
    emit('remove-content-image', reference)
    const fallback = figure.nextElementSibling as HTMLElement | null
    figure.remove()
    const trailing = ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(fallback?.isConnected ? fallback : trailing))
  })
  caption.append(label, remove)
  figure.append(preview, caption)
  return figure
}

function imageStatusLabel(filename: string): string {
  if (props.imageStatusText) return props.imageStatusText
  const status = props.imageStatuses?.[filename]
  if (!status) return `${filename} · 已保存`
  if (status === 'ready') return `${filename} · 已保存`
  if (status === 'pending') return `${filename} · 等待上传`
  if (status === 'error') return `${filename} · 上传失败，保存时会重试`
  return `${filename} · 正在保存…`
}

watch(
  () => props.imageStatuses,
  () => {
    if (!editor.value) return
    for (const block of editor.value.querySelectorAll<HTMLElement>('.editor-image-block')) {
      const filename = block.dataset.reference || ''
      const label = block.querySelector<HTMLElement>('[data-image-status="true"]')
      if (filename && label) label.textContent = imageStatusLabel(filename)
    }
  },
  { deep: true },
)

function ensureTrailingParagraph(): HTMLParagraphElement {
  if (!editor.value) return createParagraph(true)
  const last = editor.value.lastElementChild as HTMLElement | null
  if (last?.tagName === 'P' && !last.dataset.blockType && !blockText(last).trim()) {
    return last as HTMLParagraphElement
  }
  const paragraph = createParagraph(true)
  editor.value.append(paragraph)
  return paragraph
}

function closestBlock(node: Node | null): HTMLElement | null {
  if (!node) return null
  const element = node.nodeType === Node.TEXT_NODE ? node.parentElement : (node as Element)
  return element?.closest<HTMLElement>('[data-editor-block="true"]') || null
}

function blockText(element: Element): string {
  const clone = element.cloneNode(true) as HTMLElement
  for (const br of clone.querySelectorAll('br')) br.replaceWith('\n')
  return (clone.textContent || '')
    .replace(/\u200b/g, '')
    .replace(/\u00a0/g, ' ')
    .replace(/\n+$/, '')
}

function serializeInlineNode(node: Node): string {
  if (node.nodeType === Node.TEXT_NODE) {
    return (node.textContent || '').replace(/\u200b/g, '').replace(/\u00a0/g, ' ')
  }
  if (!(node instanceof Element)) return ''
  const element = node as HTMLElement
  if (element.classList.contains('inline-link')) {
    const url = element.dataset.inlineLink?.trim() || ''
    const note = (element.textContent || '').trim()
    if (!url && !note) return ''
    return note && note !== url ? `"""link{${note}：${url}}"""` : `"""link{${url || note}}"""`
  }
  if (element.classList.contains('inline-text-color')) {
    const color = element.dataset.inlineColor || ''
    if (!isInlineTextColor(color)) return serializeInlineContent(element)
    let output = ''
    let buffer = ''
    const flush = () => {
      if (buffer) output += `"""${color}${buffer}"""`
      buffer = ''
    }
    for (const child of [...element.childNodes]) {
      const childElement = child instanceof Element ? child : null
      if (
        childElement?.classList.contains('inline-text-color') ||
        childElement?.classList.contains('inline-link')
      ) {
        flush()
        output += serializeInlineNode(child)
      } else {
        buffer += serializeInlineNode(child)
      }
    }
    flush()
    return output
  }
  const children = serializeInlineContent(element)
  if (element.tagName === 'STRONG' || element.tagName === 'B') {
    if (!children || element.parentElement?.closest('strong, b')) return children
    return `**${children}**`
  }
  if (element.tagName === 'BR') return '\n'
  return children
}

function serializeInlineContent(element: Element): string {
  return [...element.childNodes].map(serializeInlineNode).join('')
}

function serializeEditor(): string {
  if (!editor.value) return ''
  const output: string[] = []
  let inlineNodes: Node[] = []
  const flushInlineNodes = () => {
    if (!inlineNodes.length) return
    const container = document.createElement('div')
    for (const node of inlineNodes) container.append(node.cloneNode(true))
    const text = serializeInlineContent(container).trim()
    if (text) output.push(text)
    inlineNodes = []
  }

  for (const child of [...editor.value.childNodes]) {
    if (!(child instanceof HTMLElement) || child.dataset.editorBlock !== 'true') {
      inlineNodes.push(child)
      continue
    }

    flushInlineNodes()
    const block = child
    const type = block.dataset.blockType
    if (type === 'image') {
      const reference = block.dataset.reference?.trim() || ''
      if (reference) output.push(contentImageMarkdown(reference))
      continue
    }
    if (type === 'code' || type === 'text') {
      const pre = block.querySelector<HTMLElement>('.fence-input')
      const language = block.dataset.language || (type === 'text' ? 'text' : 'go')
      const quote = '"'.repeat(3)
      const content = (pre?.innerText ?? pre?.textContent ?? '').replace(/\u00a0/g, ' ')
      output.push(`${quote}${language}${quote}\n${content}\n${quote}`)
      continue
    }
    if (/^H[1-3]$/.test(block.tagName)) {
      const level = Number(block.tagName.slice(1))
      const value = serializeInlineContent(block).trim()
      if (value) output.push(`${'#'.repeat(level)} ${value}`)
      continue
    }
    if (block.tagName === 'UL') {
      const items = [...block.querySelectorAll(':scope > li')]
        .map((item) => serializeInlineContent(item).trim())
        .filter(Boolean)
      if (items.length) output.push(items.map((item) => `- ${item}`).join('\n'))
      continue
    }
    const text = serializeInlineContent(block).trim()
    if (text) output.push(text)
  }
  flushInlineNodes()
  return output.join('\n\n')
}

function emitMarkdown() {
  const value = serializeEditor()
  isEmpty.value = !value.trim()
  if (value === lastMarkdown) return
  lastMarkdown = value
  emit('update:modelValue', value)
}

function currentBlock(): HTMLElement | null {
  const selection = window.getSelection()
  return selection?.rangeCount ? closestBlock(selection.getRangeAt(0).startContainer) : null
}

function focusElement(element: HTMLElement) {
  const target =
    element.dataset.blockType === 'code' || element.dataset.blockType === 'text'
      ? element.querySelector<HTMLElement>('.fence-input')
      : element.tagName === 'UL'
        ? element.querySelector<HTMLElement>('li')
        : element
  if (!target) return
  target.focus()
  const range = document.createRange()
  range.selectNodeContents(target)
  range.collapse(false)
  const selection = window.getSelection()
  selection?.removeAllRanges()
  selection?.addRange(range)
}

function focusFence(wrapper: HTMLElement) {
  focusElement(wrapper)
}

function openMenuAtCaret() {
  const selection = window.getSelection()
  if (!selection?.rangeCount || !editor.value) return
  const range = selection.getRangeAt(0).cloneRange()
  const rect = range.getBoundingClientRect()
  const editorRect = editor.value.getBoundingClientRect()
  menuStyle.value = {
    left: `${Math.max(8, rect.left - editorRect.left)}px`,
    top: `${Math.max(8, rect.bottom - editorRect.top + 8)}px`,
  }
  slashBlock = currentBlock()
  menuIndex.value = 0
  menuOpen.value = true
}

function closeMenu() {
  menuOpen.value = false
  slashBlock = null
}

function onInput() {
  emitMarkdown()
  ensureTrailingParagraph()
  const block = currentBlock()
  if (!block || block.dataset.blockType) return
  if (menuOpen.value) {
    if (blockText(block).trim() !== '/') closeMenu()
    return
  }
  if (blockText(block).trim() === '/') {
    openMenuAtCaret()
    return
  }
  // 输入 - 加空格即刻变成无序列表 不必等回车
  if (block.tagName === 'P' && /^-\s/.test(blockText(block))) transformParagraph(block)
}

function createCommandBlock(command: Command): HTMLElement {
  if (command.kind === 'heading') {
    const heading = markBlock(document.createElement(`h${command.level}`))
    heading.append(document.createElement('br'))
    return heading
  }
  if (command.kind === 'list') return createList([''])
  if (command.kind === 'code') return createFence('code', command.language, '')
  return createFence('text', 'text', '')
}

function selectCommand(command: Command) {
  const current = slashBlock || currentBlock()
  const next = createCommandBlock(command)
  if (current) {
    const currentText = blockText(current).trim()
    if (!currentText || currentText === '/') current.replaceWith(next)
    else current.after(next)
  } else {
    editor.value?.append(next)
  }
  const needsParagraph = command.kind === 'heading'
  if (needsParagraph) next.after(createParagraph(true))
  ensureTrailingParagraph()
  closeMenu()
  emitMarkdown()
  void nextTick(() => focusElement(next))
}

function insertCommandAfterCurrent(command: Command) {
  const current = currentBlock()
  const next = createCommandBlock(command)
  if (current) current.after(next)
  else editor.value?.append(next)
  if (command.kind === 'heading') next.after(createParagraph(true))
  ensureTrailingParagraph()
  emitMarkdown()
  void nextTick(() => focusElement(next))
}

function insertParagraphAfter(block: HTMLElement) {
  const paragraph = createParagraph(true)
  block.after(paragraph)
  emitMarkdown()
  void nextTick(() => focusElement(paragraph))
}

function insertTextAtCaret(text: string) {
  const selection = window.getSelection()
  if (!selection?.rangeCount) return
  const range = selection.getRangeAt(0)
  range.deleteContents()
  const node = document.createTextNode(text)
  range.insertNode(node)
  range.setStartAfter(node)
  range.collapse(true)
  selection.removeAllRanges()
  selection.addRange(range)
}

function transformParagraph(block: HTMLElement) {
  const value = blockText(block).trim()
  const heading = value.match(/^(#{1,3})\s*(.+)$/)
  if (heading) {
    const element = markBlock(document.createElement(`h${heading[1]?.length || 1}`))
    appendInlineContent(element, heading[2] || '')
    block.replaceWith(element)
    element.after(createParagraph(true))
    emitMarkdown()
    void nextTick(() => focusElement(element.nextElementSibling as HTMLElement))
    return true
  }
  const triple = value.match(/^"""([A-Za-z0-9_+#.-]*)(?:""")?$/)
  if (triple) {
    const language = (triple[1] || 'text').toLowerCase()
    const fence = createFence(language === 'text' ? 'text' : 'code', language, '')
    block.replaceWith(fence)
    ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusFence(fence))
    return true
  }
  if (/^-\s+/.test(value)) {
    const list = createList([value.replace(/^-\s+/, '')])
    block.replaceWith(list)
    ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(list))
    return true
  }
  return false
}

/** 当前选区所在的列表项 仅当它直接属于编辑器的 ul 块时返回 */
function currentListItem(): HTMLElement | null {
  const selection = window.getSelection()
  const start = selection?.rangeCount ? selection.getRangeAt(0).startContainer : null
  const element = start?.nodeType === Node.TEXT_NODE ? start.parentElement : (start as HTMLElement | null)
  const item = element?.closest('li') ?? null
  return item?.parentElement?.tagName === 'UL' &&
    item.closest('[data-editor-block="true"]') === item.parentElement
    ? item
    : null
}

/** 空标题退格退回普通段落 空列表项退格退出列表 */
function collapseEmptyBlock(block: HTMLElement, event: KeyboardEvent): boolean {
  if (/^H[1-3]$/.test(block.tagName) && !blockText(block).trim()) {
    event.preventDefault()
    const next = block.nextElementSibling as HTMLElement | null
    block.remove()
    const target = next?.tagName === 'P' ? next : ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(target))
    return true
  }
  const item = currentListItem()
  const list = item?.parentElement
  if (item && list && !blockText(item).trim()) {
    event.preventDefault()
    if (list.children.length <= 1) {
      const paragraph = createParagraph(true)
      list.replaceWith(paragraph)
      ensureTrailingParagraph()
      emitMarkdown()
      void nextTick(() => focusElement(paragraph))
      return true
    }
    const previous = item.previousElementSibling as HTMLElement | null
    item.remove()
    emitMarkdown()
    if (previous) void nextTick(() => focusElement(previous))
    return true
  }
  return false
}

/** 列表项回车新增一项 空项回车退出列表回到普通段落 */
function splitListItem(item: HTMLElement) {
  const list = item.parentElement
  if (!list) return
  if (!blockText(item).trim()) {
    const paragraph = createParagraph(true)
    list.after(paragraph)
    item.remove()
    if (!list.querySelector('li')) list.remove()
    ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(paragraph))
    return
  }
  const next = document.createElement('li')
  next.append(document.createElement('br'))
  item.after(next)
  emitMarkdown()
  void nextTick(() => focusElement(next))
}
function onKeydown(event: KeyboardEvent) {
  if (menuOpen.value) {
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      menuIndex.value = (menuIndex.value + 1) % commands.value.length
      return
    }
    if (event.key === 'ArrowUp') {
      event.preventDefault()
      menuIndex.value = (menuIndex.value - 1 + commands.value.length) % commands.value.length
      return
    }
    if (event.key === 'Enter') {
      event.preventDefault()
      const command = commands.value[menuIndex.value]
      if (command) selectCommand(command)
      return
    }
    if (event.key === 'Escape') {
      event.preventDefault()
      closeMenu()
      return
    }
  }

  if (handleInlineLinkDeletion(event)) return

  const block = currentBlock()
  if (!block) return
  if (event.key === 'Tab') {
    event.preventDefault()
    insertTextAtCaret('\t')
    emitMarkdown()
    ensureTrailingParagraph()
    return
  }
  if (event.key === 'Backspace' && collapseEmptyBlock(block, event)) return
  if (event.key !== 'Enter' || event.shiftKey) return
  if (block.dataset.blockType) return
  const item = currentListItem()
  if (item) {
    event.preventDefault()
    splitListItem(item)
    return
  }
  if (/^H[1-3]$/.test(block.tagName) && !blockText(block).trim()) {
    event.preventDefault()
    const paragraph = createParagraph(true)
    block.replaceWith(paragraph)
    ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(paragraph))
    return
  }
  if (block.tagName === 'P' && transformParagraph(block)) {
    event.preventDefault()
    return
  }
  if (block.tagName !== 'P' && !/^H[1-3]$/.test(block.tagName)) return
  event.preventDefault()
  insertParagraphAfter(block)
}

function onPaste(event: ClipboardEvent) {
  const imageFiles = [...(event.clipboardData?.files || [])].filter((file) => file.type.startsWith('image/'))
  if (imageFiles.length && !isNoticeEditor.value) {
    event.preventDefault()
    insertImages(imageFiles)
    return
  }

  event.preventDefault()
  const text = event.clipboardData?.getData('text/plain') || ''
  insertTextAtCaret(text)
  emitMarkdown()
  ensureTrailingParagraph()
}

function openImagePicker() {
  pendingImageAnchor = currentBlock() || ensureTrailingParagraph()
  if (!imageInput.value) return
  imageInput.value.value = ''
  imageInput.value.click()
}

function onImageInput(event: Event) {
  const input = event.target as HTMLInputElement
  const files = [...(input.files || [])]
  input.value = ''
  const anchor = pendingImageAnchor
  pendingImageAnchor = null
  if (files.length) insertImages(files, anchor)
}

function insertImages(files: File[], preferredAnchor?: HTMLElement | null) {
  const accepted = files.filter(
    (file) =>
      (file.type === 'image/jpeg' || file.type === 'image/png') &&
      file.size > 0 &&
      file.size <= CONTENT_IMAGE_MAX_BYTES,
  )
  if (!accepted.length) {
    emit('content-image-error', '正文图片仅支持不超过 5 MB 的 JPG 或 PNG 文件。')
    return
  }
  if (accepted.length !== files.length) {
    emit('content-image-error', '部分图片格式不支持或超过 5 MB，已跳过这些文件。')
  }

  let anchor =
    preferredAnchor?.isConnected && editor.value?.contains(preferredAnchor)
      ? preferredAnchor
      : currentBlock() || ensureTrailingParagraph()
  for (const file of accepted) {
    const filename = newContentImageFilename()
    const previewUrl = URL.createObjectURL(file)
    const figure = createContentImageBlock(filename, previewUrl)
    anchor.after(figure)
    const paragraph = createParagraph(true)
    figure.after(paragraph)
    anchor = paragraph
    emit('content-image', { file, filename, previewUrl })
  }
  ensureTrailingParagraph()
  emitMarkdown()
  void nextTick(() => focusElement(anchor))
}
</script>

<template>
  <div class="markdown-editor" :class="{ 'external-toolbar': Boolean(toolbarTarget) }">
    <Teleport :to="toolbarTarget || 'body'" :disabled="!toolbarTarget" :defer="Boolean(toolbarTarget)">
      <div class="editor-toolbar" :class="{ 'external-toolbar': Boolean(toolbarTarget) }">
        <span v-if="!toolbarTarget" class="toolbar-label">{{ toolbarLabel }}</span>
        <div class="toolbar-actions">
          <button
            v-for="command in commands"
            :key="command.label"
            type="button"
            :title="command.hint"
            @mousedown.prevent
            @click="insertCommandAfterCurrent(command)"
          >
            {{ command.label }}
          </button>
          <template v-if="!isNoticeEditor">
            <button
              type="button"
              :disabled="!hasInlineSelection"
              title="加粗选中文字"
              @mousedown.prevent
              @click="toggleInlineBold"
            >
              加粗
            </button>
            <button
              type="button"
              data-inline-toolbar="color"
              :disabled="!hasInlineSelection"
              title="修改选中文字颜色"
              @mousedown.prevent
              @click="openInlineColorMenu"
            >
              字体颜色
            </button>
            <button
              type="button"
              data-inline-toolbar="link"
              title="插入链接"
              @mousedown.prevent
              @click="openLinkDialog"
            >
              链接
            </button>
            <button type="button" title="上传图片" @mousedown.prevent @click="openImagePicker">图片</button>
          </template>
        </div>
      </div>
    </Teleport>
    <input
      ref="imageInput"
      type="file"
      accept="image/jpeg,image/png"
      multiple
      hidden
      @change="onImageInput"
    />

    <div class="editor-canvas">
      <div
        ref="editor"
        class="editor-surface"
        contenteditable="true"
        role="textbox"
        aria-multiline="true"
        :aria-label="editorLabel"
        @input="onInput"
        @keydown="onKeydown"
        @paste="onPaste"
      />
      <span v-if="isEmpty" class="editor-placeholder">{{ editorPlaceholder }}</span>
      <div v-if="menuOpen" class="command-menu" :style="menuStyle">
        <button
          v-for="(command, index) in commands"
          :key="command.label"
          type="button"
          :class="{ active: index === menuIndex }"
          @mousedown.prevent
          @click="selectCommand(command)"
          @mouseenter="menuIndex = index"
        >
          <strong>{{ command.label }}</strong><small>{{ command.hint }}</small>
        </button>
      </div>
    </div>

    <details class="preview-panel">
      <summary>实时 Markdown 预览</summary>
      <ArticleBody :content="modelValue" :breaks="isNoticeEditor" />
    </details>

    <Teleport to="body">
      <div
        v-if="colorMenuOpen"
        class="inline-popover inline-color-menu"
        :style="inlinePopoverStyle"
        role="listbox"
        aria-label="字体颜色"
      >
        <button
          v-for="color in inlineTextColors"
          :key="color"
          type="button"
          :data-color="color"
          role="option"
          @mousedown.prevent
          @click="applyInlineColor(color)"
        >
          <i /><span>{{ inlineColorLabels[color] }}</span>
        </button>
      </div>
      <div
        v-if="linkDialogOpen"
        class="inline-popover inline-link-dialog"
        :style="inlinePopoverStyle"
        role="dialog"
        aria-label="插入链接"
      >
        <label>
          文本
          <input
            v-model="linkText"
            :placeholder="linkUrl.trim() || '添加描述（可选）'"
            @keydown.enter.prevent="confirmInlineLink"
          />
        </label>
        <label>
          链接
          <input
            ref="linkUrlInput"
            v-model="linkUrl"
            placeholder="链接地址"
            @keydown.enter.prevent="confirmInlineLink"
          />
        </label>
        <button type="button" :disabled="!linkUrl.trim()" @click="confirmInlineLink">确定</button>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.markdown-editor {
  min-width: 0;
  border: 1px solid var(--field-border);
  border-radius: 15px;
  background: color-mix(in srgb, var(--surface-solid) 78%, transparent);
  overflow: visible;
}
.markdown-editor.external-toolbar {
  border: 0;
  border-radius: 0;
  background: transparent;
}
.markdown-editor.external-toolbar .editor-surface {
  min-height: 500px;
  padding: 14px 4px 24px;
}
.editor-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 13px;
  border-bottom: 1px solid var(--border);
  border-radius: 15px 15px 0 0;
  background: color-mix(in srgb, var(--accent-soft) 48%, transparent);
}
.editor-toolbar.external-toolbar {
  justify-content: flex-start;
  border: 0;
  border-radius: 14px;
  background: transparent;
  padding: 8px 10px;
}
.toolbar-label {
  color: var(--muted);
  font-size: 12px;
  letter-spacing: 0.08em;
  white-space: nowrap;
}
.toolbar-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 4px;
}
.toolbar-actions button {
  min-height: 26px;
  padding: 4px 7px;
  border: 1px solid var(--border);
  border-radius: 7px;
  color: var(--subtle);
  background: var(--surface-solid);
  font-size: 12px;
}
.toolbar-actions button:hover {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 38%, var(--border));
}
.toolbar-actions button:disabled {
  cursor: not-allowed;
  opacity: 0.45;
}
.editor-canvas {
  position: relative;
}
.editor-surface {
  min-height: 330px;
  padding: 18px 20px;
  outline: 0;
  color: var(--subtle);
  line-height: 1.85;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}
.editor-surface:focus {
  box-shadow: inset 0 0 0 2px color-mix(in srgb, var(--accent) 16%, transparent);
}
.editor-placeholder {
  position: absolute;
  top: 18px;
  left: 20px;
  color: var(--muted);
  pointer-events: none;
  font-size: 14px;
}
.editor-surface :deep(h1),
.editor-surface :deep(h2),
.editor-surface :deep(h3) {
  margin: 1.4em 0 0.65em;
  color: var(--ink);
  font-family: var(--font-display);
  line-height: 1.35;
}
.editor-surface :deep(h1) {
  font-size: 29px;
}
.editor-surface :deep(h2) {
  font-size: 23px;
}
.editor-surface :deep(h3) {
  font-size: 18px;
}
.editor-surface :deep(p) {
  margin: 0.75em 0;
}
.editor-surface :deep(.inline-link) {
  color: var(--accent);
  text-decoration: underline;
  text-underline-offset: 3px;
  cursor: text;
}
.editor-surface :deep(.inline-link.is-link-selected) {
  border-radius: 4px;
  background: var(--accent-soft);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 32%, transparent);
}
.editor-surface :deep(.inline-text-color[data-inline-color='red']) {
  color: #d9485f;
}
.editor-surface :deep(.inline-text-color[data-inline-color='orange']) {
  color: #d97706;
}
.editor-surface :deep(.inline-text-color[data-inline-color='green']) {
  color: #2f8f6b;
}
.editor-surface :deep(.inline-text-color[data-inline-color='purple']) {
  color: #7558d6;
}
.editor-surface :deep(.inline-text-color[data-inline-color='gray']) {
  color: #778196;
}
.editor-surface :deep(.inline-text-color[data-inline-color='black']) {
  color: #20283a;
}
.editor-surface :deep(ul) {
  padding-left: 1.4em;
  margin: 0.75em 0;
  list-style: none;
}
.editor-surface :deep(li) {
  position: relative;
  margin: 0.35em 0;
}
.editor-surface :deep(li::before) {
  content: '·';
  position: absolute;
  left: -1.05em;
  color: var(--subtle);
  font-weight: 700;
}
.editor-surface :deep(.editor-fence) {
  margin: 12px 0;
  overflow: hidden;
  border-radius: 11px;
}
.editor-surface :deep(.editor-code-fence) {
  background: #111722;
}
.editor-surface :deep(.editor-text-fence) {
  border: 1px dashed color-mix(in srgb, var(--accent) 36%, var(--field-border));
  background: color-mix(in srgb, var(--accent-soft) 36%, transparent);
}
.editor-surface :deep(.fence-heading) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 11px;
  color: #b9c7db;
  font-size: 12px;
  letter-spacing: 0.08em;
}
.editor-surface :deep(.editor-text-fence .fence-heading) {
  color: var(--accent);
}
.editor-surface :deep(.fence-tools) {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.editor-surface :deep(.fence-heading select) {
  max-width: 145px;
  padding: 3px 5px;
  border: 1px solid rgb(185 199 219 / 24%);
  border-radius: 5px;
  color: inherit;
  background: transparent;
  font-size: 12px;
}
.editor-surface :deep(.fence-heading select option) {
  color: #1f3045;
  background: #fff;
}
.editor-surface :deep(.fence-remove) {
  display: grid;
  place-items: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border: 1px solid rgb(185 199 219 / 24%);
  border-radius: 5px;
  color: #b9c7db;
  background: transparent;
  font-size: 15px;
  line-height: 1;
}
.editor-surface :deep(.fence-remove:hover) {
  color: #fff;
  border-color: rgb(255 255 255 / 42%);
  background: rgb(255 255 255 / 9%);
}
.editor-surface :deep(.fence-input) {
  display: block;
  box-sizing: border-box;
  width: 100%;
  height: auto;
  /* 最多展示 12 行；未超限时随内容增高，超限后固定高度并内部滚动 */
  min-height: calc(1.7em + 15px);
  max-height: calc(20.4em + 15px);
  margin: 0;
  padding: 2px 11px 13px;
  outline: 0;
  color: #dbe7f7;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  overflow-y: auto;
  overscroll-behavior: contain;
  font: 13px/1.7 var(--font-code);
}
.editor-surface :deep(.editor-text-fence .fence-input) {
  color: var(--subtle);
  font-family: var(--font-sans);
}
/* 文本框在编辑器里就呈现最终的高亮块配色 */
.editor-surface :deep(.editor-text-fence) {
  overflow: visible;
  border: 1px solid color-mix(in srgb, var(--hl-a) 24%, transparent);
  border-left: 3px solid var(--hl-a);
  background: linear-gradient(
    120deg,
    color-mix(in srgb, var(--hl-a) 13%, transparent),
    color-mix(in srgb, var(--hl-b) 10%, transparent)
  );
}
.editor-surface :deep(.editor-text-fence .fence-heading) {
  color: color-mix(in srgb, var(--hl-a) 62%, var(--ink));
}
.editor-surface :deep(.editor-text-fence .fence-input) {
  color: color-mix(in srgb, var(--hl-a) 52%, var(--ink));
}
.editor-surface :deep(.fence-color-tools) {
  position: relative;
  display: inline-flex;
}
.editor-surface :deep(.fence-color) {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  border: 1px solid color-mix(in srgb, var(--hl-a) 32%, transparent);
  border-radius: 7px;
  color: inherit;
  background: color-mix(in srgb, var(--surface-solid) 72%, transparent);
  font-size: 12px;
  letter-spacing: 0;
}
.editor-surface :deep(.fence-color i) {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--hl-a);
  box-shadow: inset 0 0 0 1px rgb(255 255 255 / 45%);
}
.editor-surface :deep(.fence-color em) {
  font-style: normal;
}
.editor-surface :deep(.color-palette) {
  position: absolute;
  top: calc(100% + 7px);
  right: 0;
  z-index: 8;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
  width: 196px;
  padding: 10px;
  border: 1px solid var(--field-border);
  border-radius: 12px;
  background: var(--surface-solid);
  box-shadow: 0 18px 36px rgb(15 25 40 / 20%);
}
.editor-surface :deep(.color-option) {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  border: 1px solid transparent;
  border-radius: 9px;
  color: var(--subtle);
  background: color-mix(in srgb, var(--hl-a) 12%, transparent);
  font-size: 12px;
  letter-spacing: 0;
}
.editor-surface :deep(.color-option i) {
  width: 13px;
  height: 13px;
  border-radius: 50%;
  background: var(--hl-a);
  box-shadow: inset 0 0 0 1px rgb(255 255 255 / 55%);
}
.editor-surface :deep(.color-option:hover) {
  border-color: color-mix(in srgb, var(--hl-a) 45%, transparent);
}
.editor-surface :deep(.color-option[aria-selected='true']) {
  border-color: var(--hl-a);
  color: color-mix(in srgb, var(--hl-a) 65%, var(--ink));
  font-weight: 700;
}
.editor-surface :deep(.editor-image-block) {
  display: grid;
  gap: 0;
  margin: 16px 0;
  overflow: hidden;
  border: 1px solid color-mix(in srgb, var(--accent) 18%, var(--field-border));
  border-radius: 13px;
  background: color-mix(in srgb, var(--surface-solid) 86%, var(--accent-soft));
}
.editor-surface :deep(.editor-image-preview) {
  display: grid;
  place-items: center;
  min-height: 110px;
  background:
    linear-gradient(45deg, rgb(127 145 176 / 8%) 25%, transparent 25%),
    linear-gradient(-45deg, rgb(127 145 176 / 8%) 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, rgb(127 145 176 / 8%) 75%),
    linear-gradient(-45deg, transparent 75%, rgb(127 145 176 / 8%) 75%);
  background-position:
    0 0,
    0 8px,
    8px -8px,
    -8px 0;
  background-size: 16px 16px;
}
.editor-surface :deep(.editor-image-preview img) {
  display: block;
  width: 100%;
  max-height: 560px;
  object-fit: contain;
}
.editor-surface :deep(.editor-image-preview.preview-failed) {
  min-height: 80px;
}
.editor-surface :deep(.editor-image-preview.preview-failed::after) {
  content: '图片预览加载失败';
  color: var(--muted);
  font-size: 12px;
}
.editor-surface :deep(.editor-image-block figcaption) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 12px;
  color: var(--muted);
  font-size: 12px;
}
.editor-surface :deep(.image-remove) {
  padding: 5px 8px;
  border: 1px solid color-mix(in srgb, var(--danger) 24%, var(--field-border));
  border-radius: 7px;
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 5%, transparent);
  font-size: 12px;
}
.editor-surface :deep(.image-remove:hover) {
  background: color-mix(in srgb, var(--danger) 10%, transparent);
}
.command-menu {
  position: absolute;
  z-index: 20;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  width: 280px;
  padding: 7px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: var(--surface-solid);
  box-shadow: var(--shadow);
}
.command-menu button {
  display: grid;
  gap: 2px;
  padding: 8px;
  border-radius: 7px;
  color: var(--subtle);
  text-align: left;
}
.command-menu button:hover,
.command-menu button.active {
  color: var(--accent);
  background: var(--accent-soft);
}
.command-menu strong {
  font-size: 12px;
}
.command-menu small {
  color: var(--muted);
  font: 10px var(--font-code);
}
.preview-panel {
  border-top: 1px solid var(--border);
}
.preview-panel summary {
  padding: 10px 13px;
  color: var(--accent);
  cursor: pointer;
  font-size: 12px;
}
.preview-panel :deep(.article-prose) {
  padding: 0 18px 18px;
}
.inline-popover {
  position: fixed;
  z-index: 120;
  padding: 12px;
  border: 1px solid var(--field-border);
  border-radius: 14px;
  background: var(--surface-solid);
  box-shadow: 0 18px 42px rgb(15 25 40 / 22%);
}
.inline-color-menu {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
}
.inline-color-menu button {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 7px 9px;
  border: 1px solid transparent;
  border-radius: 8px;
  color: var(--subtle);
  background: color-mix(in srgb, var(--surface-solid) 76%, var(--accent-soft));
  font-size: 12px;
}
.inline-color-menu button:hover {
  border-color: var(--field-border);
  background: var(--accent-soft);
}
.inline-color-menu button i {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  box-shadow: inset 0 0 0 1px rgb(255 255 255 / 55%);
}
.inline-color-menu button[data-color='red'] i {
  background: #d9485f;
}
.inline-color-menu button[data-color='orange'] i {
  background: #d97706;
}
.inline-color-menu button[data-color='green'] i {
  background: #2f8f6b;
}
.inline-color-menu button[data-color='purple'] i {
  background: #7558d6;
}
.inline-color-menu button[data-color='gray'] i {
  background: #778196;
}
.inline-color-menu button[data-color='black'] i {
  background: #20283a;
}
.inline-link-dialog {
  display: grid;
  gap: 10px;
}
.inline-link-dialog label {
  display: grid;
  gap: 6px;
  color: var(--subtle);
  font-size: 13px;
  font-weight: 650;
}
.inline-link-dialog input {
  width: 100%;
  padding: 10px 11px;
  border: 1px solid var(--field-border);
  border-radius: 10px;
  outline: 0;
  background: var(--surface-solid);
  color: var(--ink);
  font-weight: 400;
}
.inline-link-dialog input:focus {
  border-color: var(--accent);
}
.inline-link-dialog > button {
  justify-self: start;
  padding: 8px 18px;
  border: 0;
  border-radius: 9px;
  color: #fff;
  background: var(--accent);
  font-size: 13px;
  font-weight: 650;
}
.inline-link-dialog > button:disabled {
  cursor: not-allowed;
  opacity: 0.45;
}
@media (max-width: 650px) {
  .editor-toolbar {
    align-items: flex-start;
    flex-direction: column;
  }
  .toolbar-actions {
    justify-content: flex-start;
  }
  .editor-surface {
    min-height: 280px;
    padding: 15px;
  }
  .editor-placeholder {
    top: 15px;
    left: 15px;
  }
  .command-menu {
    width: min(280px, calc(100vw - 64px));
  }
}
</style>
