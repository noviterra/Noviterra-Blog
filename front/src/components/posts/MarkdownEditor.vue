<script setup lang="ts">
import DOMPurify from 'dompurify'
import { marked } from 'marked'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  Bold,
  Italic,
  Strikethrough,
  Code,
  Baseline,
  Link2,
  Image as ImageIcon,
  Check,
  ChevronDown,
  List,
  ListOrdered,
  Quote,
  SquareCode,
  SquarePen,
  Minus,
  AlignLeft,
  TextAlignCenter,
  AlignRight,
  ListTree,
} from '@lucide/vue'
import { createCopyButton, copyBlock } from '@/utils/blockCopy'
import { highlightCode } from '@/utils/highlight'
import {
  CONTENT_IMAGE_MAX_BYTES,
  contentImageMarkdown,
  contentImagePreviewSources,
  isContentImageReference,
  nextContentImagePlaceholder,
  type ContentImagePaste,
} from '@/utils/contentImage'
import {
  alignMarkdown,
  headingSelector,
  serializeMarkdownBlocks,
  type HeadingLevel,
  type BlockAlignment,
  inlineTextColors,
  isInlineTextColor,
  isTextLanguage,
  normalizeCustomInlineSyntax,
  normalizeLanguage,
  parseMarkdownBlocks,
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
  /** 所有正文框共享 Markdown 能力；图片目前仅文章创作支持。 */
  variant?: 'article' | 'notice' | 'knowledge'
}>()
const emit = defineEmits<{
  'update:modelValue': [value: string]
  'content-image': [payload: ContentImagePaste]
  'remove-content-image': [filename: string]
  'content-image-error': [message: string]
}>()

type Command =
  | { kind: 'heading'; level: HeadingLevel | 0 }
  | { kind: 'list'; ordered?: boolean }
  | { kind: 'quote' }
  | { kind: 'code'; language: string }
  | { kind: 'text' }
  | { kind: 'rule' }

const headingLabels = ['正文', '一级标题', '二级标题', '三级标题', '四级标题', '五级标题', '六级标题']
const headingLevels = [0, 1, 2, 3, 4, 5, 6] as const
const commands = [
  { kind: 'list', label: '无序列表', icon: List },
  { kind: 'list', ordered: true, label: '有序列表', icon: ListOrdered },
  { kind: 'quote', label: '引用', icon: Quote },
  { kind: 'code', language: 'go', label: '代码块', icon: SquareCode },
  { kind: 'text', label: '文本框', icon: SquarePen },
  { kind: 'rule', label: '分隔线', icon: Minus },
] as const
const alignments = [
  { value: 'left', label: '左对齐', icon: AlignLeft },
  { value: 'center', label: '居中对齐', icon: TextAlignCenter },
  { value: 'right', label: '右对齐', icon: AlignRight },
] as const
const inlineCommands = [
  { label: '加粗', icon: Bold, action: toggleInlineBold, selector: 'strong,b' },
  { label: '斜体', icon: Italic, action: toggleInlineItalic, selector: 'em,i' },
  { label: '删除线', icon: Strikethrough, action: toggleInlineStrike, selector: 's,del' },
  { label: '行内代码', icon: Code, action: toggleInlineCode, selector: 'code.inline-code' },
]
const headingOpen = ref(false)
const headingLevel = ref(0)
const activeBlock = ref('')
const activeInline = ref<string[]>([])
const alignment = ref('left')
const outlineOpen = ref(false)
const outline = ref<{ element: HTMLElement; level: number; text: string }[]>([])
const activeHeading = ref<HTMLElement>()
const isNoticeEditor = computed(() => props.variant === 'notice')
const isArticleEditor = computed(() => (props.variant || 'article') === 'article')
const toolbarLabel = '正文 · 使用格式栏或直接输入 Markdown 语法'
const editorPlaceholder = computed(() =>
  isNoticeEditor.value
    ? '输入公告正文，或使用上方格式栏…'
    : props.variant === 'knowledge'
      ? '输入知识正文，或使用上方格式栏…'
      : '输入正文，或使用上方格式栏…',
)
const editorLabel = computed(() =>
  isNoticeEditor.value ? '公告正文' : props.variant === 'knowledge' ? '知识正文' : '文章正文',
)

const editor = ref<HTMLDivElement>()
const imageInput = ref<HTMLInputElement>()
const isEmpty = ref(true)
const colorMenuOpen = ref(false)
const linkDialogOpen = ref(false)
const linkText = ref('')
const linkUrl = ref('')
const linkUrlInput = ref<HTMLInputElement>()
const inlinePopoverStyle = ref<Record<string, string>>({})
let lastMarkdown = props.modelValue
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
    const element = createBlock(block)
    if (block.align) element.style.textAlign = block.align
    editor.value.append(element)
  }
  ensureTrailingParagraph()
  isEmpty.value = !value.trim()
  updateOutline()
  updateToolbar()
}

function normalizeInlineLinkUrl(value: string): string {
  const url = value.trim()
  if (!url) return ''
  if (/^(https?:\/\/|mailto:)/i.test(url)) return url
  if (/^[a-z][a-z0-9+.-]*:/i.test(url)) return ''
  if (/^\/(?!\/)/.test(url) || url.startsWith('#')) return url
  return `https://${url.replace(/^\/+/, '')}`
}

function createInlineLink(url: string, note: string): HTMLAnchorElement {
  const normalizedUrl = normalizeInlineLinkUrl(url)
  const link = document.createElement('a')
  link.className = 'inline-link'
  link.contentEditable = 'false'
  // 链接不参与 Tab 焦点链，避免 Tab 缩进时跳进链接格式。
  link.tabIndex = -1
  link.dataset.inlineLink = normalizedUrl || url
  link.textContent = note || normalizedUrl || url
  link.title = normalizedUrl || url
  return link
}

function appendInlineContent(parent: HTMLElement, source: string) {
  if (!source) return
  const normalized = normalizeCustomInlineSyntax(source)
  const rendered = marked.parseInline(normalized, { async: false, gfm: true, breaks: false })
  const template = document.createElement('template')
  template.innerHTML = DOMPurify.sanitize(String(rendered), {
    ALLOWED_TAGS: ['strong', 'b', 'em', 'i', 's', 'del', 'code', 'a', 'span', 'br'],
    ALLOWED_ATTR: ['class', 'data-inline-color', 'href'],
  })

  for (const link of [...template.content.querySelectorAll<HTMLAnchorElement>('a')]) {
    const href = normalizeInlineLinkUrl(link.getAttribute('href') || '')
    if (!href) {
      link.replaceWith(document.createTextNode(link.textContent || ''))
      continue
    }
    link.className = 'inline-link'
    link.contentEditable = 'false'
    link.tabIndex = -1
    link.dataset.inlineLink = href
    link.title = href
    link.removeAttribute('href')
    link.removeAttribute('target')
    link.removeAttribute('rel')
  }
  for (const span of [...template.content.querySelectorAll<HTMLSpanElement>('span')]) {
    const color = span.dataset.inlineColor
    if (!isInlineTextColor(color)) {
      unwrapElement(span)
      continue
    }
    span.className = 'inline-text-color'
  }
  for (const code of template.content.querySelectorAll('code')) {
    code.classList.add('inline-code')
  }
  parent.append(...template.content.childNodes)
}

function createBlock(block: MarkdownBlock): HTMLElement {
  if (block.type === 'heading') {
    const element = document.createElement(`h${block.level || 1}`)
    markBlock(element)
    appendInlineContent(element, block.content)
    return element
  }
  if (block.type === 'list') {
    return createList(block.content.split('\n'), false)
  }
  if (block.type === 'ordered-list') {
    return createList(block.content.split('\n'), true)
  }
  if (block.type === 'quote') {
    return createQuote(block.content)
  }
  if (block.type === 'rule') {
    return createRule()
  }
  if (block.type === 'image') {
    return isArticleEditor.value
      ? createContentImageBlock(block.content, props.previewImages?.[block.content] || '')
      : createParagraph(false, contentImageMarkdown(block.content))
  }
  if (block.type === 'code' || block.type === 'text') {
    return createFence(block.type, block.language || 'text', block.content, block.description)
  }
  const reference = block.content.trim()
  if (isArticleEditor.value && isContentImageReference(reference)) {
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
  if (content === '<br>') paragraph.dataset.keepEmpty = 'true'
  if (content) appendInlineContent(paragraph, content)
  else if (empty) paragraph.append(document.createElement('br'))
  return paragraph
}

function createList(items: string[], ordered = false): HTMLOListElement | HTMLUListElement {
  const list = markBlock(document.createElement(ordered ? 'ol' : 'ul'))
  for (const item of items.length ? items : ['']) {
    const li = document.createElement('li')
    if (item) appendInlineContent(li, item)
    else li.append(document.createElement('br'))
    list.append(li)
  }
  return list
}

function createQuote(content = ''): HTMLElement {
  const quote = markBlock(document.createElement('blockquote'))
  quote.dataset.blockType = 'quote'
  if (content) appendInlineContent(quote, content)
  else quote.append(document.createElement('br'))
  return quote
}

function createRule(): HTMLElement {
  const wrapper = markBlock(document.createElement('div'))
  wrapper.className = 'editor-rule-block'
  wrapper.dataset.blockType = 'rule'
  wrapper.contentEditable = 'false'
  const rule = document.createElement('hr')
  const remove = document.createElement('button')
  remove.type = 'button'
  remove.className = 'rule-remove'
  remove.textContent = '移除分隔线'
  remove.addEventListener('click', (event) => {
    event.preventDefault()
    const fallback = wrapper.nextElementSibling as HTMLElement | null
    wrapper.remove()
    const trailing = ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(fallback?.isConnected ? fallback : trailing))
  })
  wrapper.append(rule, remove)
  return wrapper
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
  if (!event.target.closest('.heading-picker')) headingOpen.value = false
  if (!event.target.closest('.editor-outline')) outlineOpen.value = false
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
  headingOpen.value = false
  outlineOpen.value = false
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

interface InlineSelectionSnapshot {
  start: number
  end: number
}

function inlineTextOffset(root: HTMLElement, node: Node, offset: number): number {
  const range = document.createRange()
  range.selectNodeContents(root)
  range.setEnd(node, offset)
  return range.toString().length
}

function captureInlineSelection(root: HTMLElement): InlineSelectionSnapshot | null {
  const range = currentEditorRange()
  if (!range || !root.contains(range.startContainer) || !root.contains(range.endContainer)) return null
  return {
    start: inlineTextOffset(root, range.startContainer, range.startOffset),
    end: inlineTextOffset(root, range.endContainer, range.endOffset),
  }
}

function inlineTextPoint(root: HTMLElement, targetOffset: number): { node: Node; offset: number } {
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
  let remaining = Math.max(0, targetOffset)
  let lastText: Text | null = null
  while (walker.nextNode()) {
    const node = walker.currentNode as Text
    lastText = node
    if (remaining <= node.data.length) return { node, offset: remaining }
    remaining -= node.data.length
  }
  if (lastText) return { node: lastText, offset: lastText.data.length }
  return { node: root, offset: 0 }
}

function restoreInlineSelection(root: HTMLElement, snapshot: InlineSelectionSnapshot) {
  editor.value?.focus()
  const selection = window.getSelection()
  if (!selection) return
  const start = inlineTextPoint(root, snapshot.start)
  const end = inlineTextPoint(root, snapshot.end)
  const range = document.createRange()
  range.setStart(start.node, start.offset)
  range.setEnd(end.node, end.offset)
  selection.removeAllRanges()
  selection.addRange(range)
}

function inlineRoot(node: Node | null): HTMLElement | null {
  const element = closestElement(node)
  return element?.closest<HTMLElement>('p, h1, h2, h3, h4, h5, h6, li, blockquote') || null
}

function rangeInSingleInlineRoot(range: Range): boolean {
  const start = inlineRoot(range.startContainer)
  const end = inlineRoot(range.endContainer)
  const block = start?.closest<HTMLElement>('[data-editor-block]')
  return Boolean(start && start === end && (!block?.dataset.blockType || block.dataset.blockType === 'quote'))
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

function placeCaretInside(element: Element) {
  const first = element.firstChild
  const range = document.createRange()
  if (first?.nodeType === Node.TEXT_NODE) range.setStart(first, Math.min(1, first.textContent?.length || 0))
  else {
    range.selectNodeContents(element)
    range.collapse(false)
  }
  range.collapse(true)
  const selection = window.getSelection()
  selection?.removeAllRanges()
  selection?.addRange(range)
}

function toggleInlineMarkup(tag: 'strong' | 'em' | 's' | 'code', selector: string) {
  const range = currentEditorRange() || restoreInlineRange()
  if (!range || !rangeInSingleInlineRoot(range)) return
  const root = inlineRoot(range.commonAncestorContainer)
  if (!root) return
  editor.value?.focus()
  const existing = closestElement(range.commonAncestorContainer)?.closest(selector)
  if (existing && root.contains(existing)) {
    unwrapElement(existing)
    emitMarkdown()
    return
  }
  if (range.collapsed) {
    const element = document.createElement(tag)
    if (tag === 'code') element.className = 'inline-code'
    element.append(document.createTextNode('\u200b'))
    range.insertNode(element)
    placeCaretInside(element)
    emitMarkdown()
    ensureTrailingParagraph()
    return
  }
  if (!range.toString().trim()) return
  const fragment = range.extractContents()
  for (const element of [...fragment.querySelectorAll(selector)]) unwrapElement(element)
  const wrapper = document.createElement(tag)
  if (tag === 'code') wrapper.className = 'inline-code'
  wrapper.append(fragment)
  range.insertNode(wrapper)
  selectRangeContents(wrapper)
  emitMarkdown()
  ensureTrailingParagraph()
}

function toggleInlineBold() {
  toggleInlineMarkup('strong', 'strong, b')
}

function toggleInlineItalic() {
  toggleInlineMarkup('em', 'em, i')
}

function toggleInlineStrike() {
  toggleInlineMarkup('s', 's, del, strike')
}

function toggleInlineCode() {
  toggleInlineMarkup('code', 'code.inline-code')
}

function openInlineColorMenu(event: MouseEvent) {
  const range = currentEditorRange() || restoreInlineRange()
  if (!range || rangeContainsInlineLink(range)) return
  if (!rangeInSingleInlineRoot(range)) return
  savedInlineRange = range.cloneRange()
  linkDialogOpen.value = false
  setInlinePopoverPosition(event.currentTarget as HTMLElement, 214)
  colorMenuOpen.value = true
}

function applyInlineColor(color: InlineTextColor) {
  colorMenuOpen.value = false
  const range = restoreInlineRange()
  if (!range || rangeContainsInlineLink(range) || !rangeInSingleInlineRoot(range)) return
  if (range.collapsed) {
    const existing = closestElement(range.startContainer)?.closest('.inline-text-color')
    if (existing) {
      unwrapElement(existing)
      emitMarkdown()
      return
    }
    const span = document.createElement('span')
    span.className = 'inline-text-color'
    span.dataset.inlineColor = color
    span.append(document.createTextNode('\u200b'))
    range.insertNode(span)
    placeCaretInside(span)
    emitMarkdown()
    ensureTrailingParagraph()
    return
  }
  if (!range.toString().trim()) return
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
  const url = normalizeInlineLinkUrl(linkUrl.value)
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
  return true
}

function updateOutline() {
  if (!editor.value) return
  outline.value = Array.from(editor.value.querySelectorAll<HTMLElement>(headingSelector), (element) => ({
    element,
    level: Number(element.tagName.slice(1)),
    text: (element.textContent || '').replace(/\u200b/g, '').trim(),
  })).filter((entry) => entry.text)
}

function jumpToHeading(element: HTMLElement) {
  outlineOpen.value = false
  focusElementAtStart(element)
  element.scrollIntoView({ block: 'start' })
}

function updateToolbar() {
  const range = currentEditorRange()
  const block = range && closestBlock(range.startContainer)
  const node = range && closestElement(range.startContainer)
  headingLevel.value = block?.matches(headingSelector) ? Number(block.tagName.slice(1)) : 0
  activeHeading.value = headingLevel.value && block ? block : undefined
  activeBlock.value = block?.dataset.blockType || block?.tagName || ''
  alignment.value = block?.style.textAlign || 'left'
  activeInline.value = inlineCommands
    .filter((command) => node?.closest(command.selector))
    .map((command) => command.label)
}

function isActive(command: Command) {
  if (command.kind === 'list') return activeBlock.value === (command.ordered ? 'OL' : 'UL')
  return command.kind === activeBlock.value
}

function alignBlocks(value: BlockAlignment) {
  const range = currentEditorRange()
  if (!editor.value) return
  const targets = range
    ? [...editor.value.children].filter((block) => range.intersectsNode(block))
    : [ensureTrailingParagraph()]
  for (const block of targets) {
    if (block instanceof HTMLElement && block.matches(`p, ${headingSelector}, ul, ol, blockquote`)) {
      block.style.textAlign = value === 'left' ? '' : value
    }
  }
  if (!range) focusElementAtStart(ensureTrailingParagraph())
  emitMarkdown()
}

function onInlineSelectionChange() {
  updateToolbar()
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

const codeLanguages = [
  ['go', 'Go'],
  ['python', 'Python'],
  ['c', 'C'],
  ['cpp', 'C++'],
  ['shell', 'Shell'],
  ['powershell', 'PowerShell'],
  ['cmd', 'CMD'],
  ['sql', 'SQL'],
  ['api', '.api'],
  ['proto', '.proto'],
  ['yaml', '.yaml'],
  ['env', '.env'],
  ['lua', '.lua'],
] as const

function fenceText(pre: HTMLElement) {
  const text = (pre.innerText ?? pre.textContent ?? '').replace(/\u00a0/g, ' ')
  // 清空或在末尾回车后，浏览器会用最后一个 br 占位，保留它之前的真实换行。
  return pre.lastChild instanceof HTMLBRElement ? text.replace(/\n$/, '') : text
}

// 高亮层不参与编辑，避免重建可编辑节点时丢失光标、选区或中文输入状态。
function refreshCodeHighlight(wrapper: HTMLElement) {
  const layer = wrapper.querySelector('.fence-highlight')
  const input = wrapper.querySelector<HTMLElement>('.fence-input')
  if (!layer || !input) return
  layer.replaceChildren(highlightCode(fenceText(input), wrapper.dataset.language || 'go'))
}

function createFence(
  type: 'code' | 'text',
  language: string,
  content: string,
  description = '',
): HTMLDivElement {
  const wrapper = document.createElement('div')
  wrapper.className = `editor-fence ${type === 'text' ? 'editor-text-fence' : 'editor-code-fence'}`
  wrapper.contentEditable = 'false'
  wrapper.dataset.editorBlock = 'true'
  wrapper.dataset.blockType = type
  wrapper.dataset.language = language

  const heading = document.createElement('div')
  heading.className = 'fence-heading'
  heading.contentEditable = 'false'
  const title = document.createElement('input')
  title.className = 'fence-description'
  title.placeholder = type === 'code' ? '输入代码块描述' : '输入文本框描述'
  title.setAttribute('aria-label', title.placeholder)
  title.value = description
  title.addEventListener('input', (event) => {
    event.stopPropagation()
    emitMarkdown()
  })
  title.addEventListener('keydown', (event) => {
    if (event.key === 'Enter' && !event.isComposing) {
      event.preventDefault()
      focusFence(wrapper)
    }
  })
  heading.append(title)

  const tools = document.createElement('div')
  tools.className = 'fence-tools'
  tools.contentEditable = 'false'
  if (type === 'code') {
    const select = document.createElement('select')
    select.setAttribute('aria-label', '代码语言')
    // 旧文章保留原始语言，避免编辑时误显示为 Go。
    if (!codeLanguages.some(([value]) => value === language)) {
      const original = new Option(language, language, true, true)
      original.disabled = original.hidden = true
      select.append(original)
    }
    for (const [value, text] of codeLanguages) {
      const option = document.createElement('option')
      option.value = value
      option.textContent = text
      option.selected = value === language
      select.append(option)
    }
    select.addEventListener('change', () => {
      wrapper.dataset.language = select.value
      refreshCodeHighlight(wrapper)
      emitMarkdown()
      focusFence(wrapper)
    })
    tools.append(select)
  }
  if (type === 'text') {
    wrapper.dataset.textColor = textBlockColor(language)
    tools.append(createTextColorPicker(wrapper, language))
  }
  const copy = createCopyButton(type === 'text')
  copy.addEventListener('mousedown', (event) => event.preventDefault())
  copy.addEventListener('click', () => void copyBlock(copy, fenceText(pre)))
  tools.append(copy)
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
  pre.contentEditable = type === 'code' ? 'plaintext-only' : 'true'
  pre.spellcheck = false
  pre.dataset.editorContent = 'true'
  pre.textContent = content
  if (type === 'code') {
    const body = document.createElement('div')
    body.className = 'fence-code-body'
    const layer = document.createElement('pre')
    layer.className = 'fence-highlight'
    layer.setAttribute('aria-hidden', 'true')
    body.append(layer, pre)
    wrapper.append(heading, body)
    refreshCodeHighlight(wrapper)
    pre.addEventListener('input', () => refreshCodeHighlight(wrapper))
  } else {
    wrapper.append(heading, pre)
  }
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
  if (!status) {
    return filename.startsWith('image') ? `${filename} · 等待发布时上传` : `${filename} · 已保存`
  }
  if (status === 'ready') return `${filename} · 已保存`
  if (status === 'pending') return `${filename} · 等待发布时上传`
  if (status === 'error') return `${filename} · 上传失败，提交时会重试`
  return `${filename} · 正在上传…`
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

function caretIsOnEmptyBlockLine(block: HTMLElement): boolean {
  const range = currentEditorRange()
  if (!range) return false
  const before = document.createRange()
  before.selectNodeContents(block)
  before.setEnd(range.startContainer, range.startOffset)
  const currentLine =
    before
      .toString()
      .replace(/\u200b/g, '')
      .split('\n')
      .pop() || ''
  return !currentLine.replace(/[\s\u00a0]/g, '')
}

function trimTrailingBlockNewlines(block: HTMLElement) {
  const walker = document.createTreeWalker(block, NodeFilter.SHOW_TEXT)
  const nodes: Text[] = []
  while (walker.nextNode()) nodes.push(walker.currentNode as Text)
  for (let index = nodes.length - 1; index >= 0; index -= 1) {
    const node = nodes[index]
    if (!node) continue
    const trimmed = node.data.replace(/\n+$/, '')
    if (trimmed !== node.data) node.data = trimmed
    if (node.data) break
  }
}

function serializeInlineNode(node: Node): string {
  if (node.nodeType === Node.TEXT_NODE) {
    return (node.textContent || '').replace(/\u200b/g, '')
  }
  if (!(node instanceof Element)) return ''
  const element = node as HTMLElement
  if (element.classList.contains('inline-link')) {
    const url = normalizeInlineLinkUrl(element.dataset.inlineLink || '')
    const note = (element.textContent || '').replace(/\u200b/g, '').trim()
    if (!url || !note) return note
    const label = note
      .replace(/[\\[\]]/g, '\\$&')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
    const destination = url.replace(/\s+/g, '%20').replace(/\)/g, '%29')
    return `[${label}](${destination})`
  }
  if (element.classList.contains('inline-text-color')) {
    const color = element.dataset.inlineColor || ''
    if (!isInlineTextColor(color)) return serializeInlineContent(element)
    const content = serializeInlineContent(element)
    if (!content.replace(/\u00a0/g, '').trim()) return ''
    return `<span class="inline-text-color" data-inline-color="${color}">${content}</span>`
  }
  const children = serializeInlineContent(element)
  if (element.tagName === 'STRONG' || element.tagName === 'B') {
    if (!children.replace(/\u00a0/g, '').trim() || element.parentElement?.closest('strong, b'))
      return children
    return `**${children}**`
  }
  if (element.tagName === 'EM' || element.tagName === 'I') {
    if (!children.replace(/\u00a0/g, '').trim()) return children
    return `*${children}*`
  }
  if (element.tagName === 'S' || element.tagName === 'DEL' || element.tagName === 'STRIKE') {
    if (!children.replace(/\u00a0/g, '').trim()) return children
    return `~~${children}~~`
  }
  if (element.tagName === 'CODE' && !element.closest('pre')) {
    if (!children) return ''
    const runs = children.match(/`+/g) || []
    const delimiter = '`'.repeat(Math.max(0, ...runs.map((run) => run.length)) + 1)
    const padding = children.startsWith('`') || children.endsWith('`') ? ' ' : ''
    return `${delimiter}${padding}${children}${padding}${delimiter}`
  }
  if (element.tagName === 'BR') return '\n'
  return children
}

function serializeInlineContent(element: Element): string {
  return [...element.childNodes].map(serializeInlineNode).join('')
}

function trimBlockMarkdown(value: string): string {
  return value.replace(/[ \t]+$/gm, '').replace(/\n+$/, '')
}

function hasMarkdownContent(value: string): boolean {
  return Boolean(value.replace(/[\u200b\u00a0\s]/g, ''))
}

function serializeEditor(): string {
  if (!editor.value) return ''
  const output: string[] = []
  let inlineNodes: Node[] = []
  const flushInlineNodes = () => {
    if (!inlineNodes.length) return
    const container = document.createElement('div')
    for (const node of inlineNodes) container.append(node.cloneNode(true))
    const text = trimBlockMarkdown(serializeInlineContent(container))
    if (hasMarkdownContent(text)) output.push(text)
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
      const content = pre ? fenceText(pre) : ''
      const description = block.querySelector<HTMLInputElement>('.fence-description')?.value
      output.push(serializeMarkdownBlocks([{ type, language, content, description }]))
      continue
    }
    const pushBlock = (value: string) => output.push(alignMarkdown(value, block.style.textAlign))
    if (block.matches(headingSelector)) {
      const level = Number(block.tagName.slice(1))
      const value = trimBlockMarkdown(serializeInlineContent(block))
      if (hasMarkdownContent(value)) pushBlock(`${'#'.repeat(level)} ${value}`)
      continue
    }
    if (block.matches('ul,ol')) {
      const items = [...block.querySelectorAll(':scope > li')].map((item) =>
        trimBlockMarkdown(serializeInlineContent(item)),
      )
      if (items.some(hasMarkdownContent))
        pushBlock(
          serializeMarkdownBlocks([
            { type: block.tagName === 'UL' ? 'list' : 'ordered-list', content: items.join('\n') },
          ]),
        )
      continue
    }
    if (block.tagName === 'BLOCKQUOTE') {
      const value = trimBlockMarkdown(serializeInlineContent(block))
      if (hasMarkdownContent(value)) pushBlock(serializeMarkdownBlocks([{ type: 'quote', content: value }]))
      continue
    }
    if (type === 'rule') {
      output.push('---')
      continue
    }
    const text = trimBlockMarkdown(serializeInlineContent(block))
    if (hasMarkdownContent(text)) pushBlock(text)
    else if (block.nextElementSibling && block.dataset.keepEmpty) output.push('<br>')
  }
  flushInlineNodes()
  return output.join('\n\n')
}

function emitMarkdown() {
  updateOutline()
  updateToolbar()
  const value = serializeEditor()
  const hasRichBlock = Boolean(
    editor.value?.querySelector(
      'h1, h2, h3, h4, h5, h6, ul, ol, blockquote, .editor-fence, .editor-rule-block, .editor-image-block',
    ),
  )
  isEmpty.value = !hasMarkdownContent(value) && !hasRichBlock
  if (value === lastMarkdown) return
  lastMarkdown = value
  emit('update:modelValue', value)
}

function currentBlock(): HTMLElement | null {
  return closestBlock(currentEditorRange()?.startContainer || null)
}

function focusElement(element: HTMLElement) {
  const target =
    element.dataset.blockType === 'code' || element.dataset.blockType === 'text'
      ? element.querySelector<HTMLElement>('.fence-input')
      : element.tagName === 'UL' || element.tagName === 'OL'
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

function focusElementAtStart(element: HTMLElement) {
  editor.value?.focus()
  const selection = window.getSelection()
  if (!selection) return
  const range = document.createRange()
  let current: Node | null = element.firstChild
  while (current) {
    if (current.nodeType === Node.TEXT_NODE) {
      range.setStart(current, 0)
      range.collapse(true)
      selection.removeAllRanges()
      selection.addRange(range)
      return
    }
    if (current instanceof HTMLAnchorElement && current.classList.contains('inline-link')) {
      range.setStartBefore(current)
      range.collapse(true)
      selection.removeAllRanges()
      selection.addRange(range)
      return
    }
    if (current instanceof Element && current.tagName !== 'BR') {
      const text = document.createTreeWalker(current, NodeFilter.SHOW_TEXT).nextNode()
      if (text) {
        range.setStart(text, 0)
        range.collapse(true)
        selection.removeAllRanges()
        selection.addRange(range)
        return
      }
    }
    if (current.nextSibling) {
      current = current.nextSibling
      continue
    }
    break
  }
  range.selectNodeContents(element)
  range.collapse(true)
  selection.removeAllRanges()
  selection.addRange(range)
}

function focusFence(wrapper: HTMLElement) {
  focusElement(wrapper)
}

function visibleBlockText(block: HTMLElement): string {
  return blockText(block)
    .replace(/\u00a0/g, ' ')
    .trim()
}

/** 空段落/空标题/空列表在插入整行格式时直接原位转换，不留下首行空白。 */
function isReplaceableEmptyBlock(block: HTMLElement): boolean {
  if (block.matches('p, h1, h2, h3, h4, h5, h6, blockquote')) return !visibleBlockText(block)
  if (block.matches('ul, ol')) {
    return [...block.querySelectorAll<HTMLElement>(':scope > li')].every((item) => !visibleBlockText(item))
  }
  if (block.dataset.blockType === 'code' || block.dataset.blockType === 'text') {
    return !(block.querySelector<HTMLElement>('.fence-input')?.innerText || '').trim()
  }
  return false
}

function onInput() {
  transformInlineMarkdownAtCaret()
  const block = currentBlock()
  if (block?.tagName === 'P' && !block.dataset.blockType) transformParagraph(block, false)
  emitMarkdown()
  ensureTrailingParagraph()
}

function transformInlineMarkdownAtCaret(): boolean {
  const block = currentBlock()
  if (!block || (block.dataset.blockType && block.dataset.blockType !== 'quote')) return false
  const selection = window.getSelection()
  if (!selection?.rangeCount) return false
  const range = selection.getRangeAt(0)
  if (!range.collapsed || range.startContainer.nodeType !== Node.TEXT_NODE) return false
  const textNode = range.startContainer as Text
  const offset = range.startOffset
  const before = textNode.data.slice(0, offset)

  type InlineShortcut = {
    matched: RegExpMatchArray | null
    create: (match: RegExpMatchArray) => HTMLElement
    extraGuard?: () => boolean
  }
  const shortcuts: InlineShortcut[] = [
    {
      matched: before.match(
        /<span\s+class=["']inline-text-color["']\s+data-inline-color=["'](red|orange|green|purple|gray|black)["']\s*>([^<\n]+)<\/span>$/i,
      ),
      create: (match) => {
        const span = document.createElement('span')
        span.className = 'inline-text-color'
        span.dataset.inlineColor = match[1]?.toLowerCase() || 'black'
        span.textContent = match[2] || ''
        return span
      },
    },
    {
      matched: before.match(/\[([^\]\n]+)\]\(([^)\n]+)\)$/),
      create: (match) => createInlineLink(match[2] || '', match[1] || ''),
    },
    {
      matched: before.match(/\*\*([^*\n]+)\*\*$/),
      create: (match) => {
        const strong = document.createElement('strong')
        strong.textContent = match[1] || ''
        return strong
      },
    },
    {
      matched: before.match(/~~([^~\n]+)~~$/),
      create: (match) => {
        const strike = document.createElement('s')
        strike.textContent = match[1] || ''
        return strike
      },
    },
    {
      matched: before.match(/`([^`\n]+)`$/),
      create: (match) => {
        const code = document.createElement('code')
        code.className = 'inline-code'
        code.textContent = match[1] || ''
        return code
      },
    },
    {
      matched: before.match(/\*([^*\n]+)\*$/),
      create: (match) => {
        const italic = document.createElement('em')
        italic.textContent = match[1] || ''
        return italic
      },
    },
    {
      matched: before.match(/_([^_\n]+)_$/),
      create: (match) => {
        const italic = document.createElement('em')
        italic.textContent = match[1] || ''
        return italic
      },
    },
  ]

  const shortcut = shortcuts.find((item) => {
    if (!item.matched) return false
    if (item.extraGuard && !item.extraGuard()) return false
    const start = offset - item.matched[0].length
    const marker = item.matched[0][0]
    return !(marker === '*' || marker === '_') || before[start - 1] !== marker
  })
  if (!shortcut?.matched) return false
  const matchedText = shortcut.matched[0]
  const startOffset = offset - matchedText.length
  const inlineNode = shortcut.create(shortcut.matched)
  const replacementRange = document.createRange()
  replacementRange.setStart(textNode, startOffset)
  replacementRange.setEnd(textNode, offset)
  replacementRange.deleteContents()
  replacementRange.insertNode(inlineNode)
  const spacer = document.createTextNode('\u200b')
  inlineNode.after(spacer)
  replacementRange.setStartAfter(spacer)
  replacementRange.collapse(true)
  selection.removeAllRanges()
  selection.addRange(replacementRange)
  return true
}

function createCommandBlock(command: Command): HTMLElement {
  if (command.kind === 'heading') {
    if (!command.level) return createParagraph(true)
    const heading = markBlock(document.createElement(`h${command.level}`))
    heading.append(document.createElement('br'))
    return heading
  }
  if (command.kind === 'list') return createList([''], command.ordered === true)
  if (command.kind === 'quote') return createQuote()
  if (command.kind === 'code') return createFence('code', command.language, '')
  if (command.kind === 'rule') return createRule()
  return createFence('text', 'text', '')
}

type ContentCommand = Extract<Command, { kind: 'heading' | 'list' | 'quote' }>

function ensureInlineBlockPlaceholder(element: HTMLElement) {
  if (hasMarkdownContent(blockText(element))) return
  if (!element.querySelector('br')) element.append(document.createElement('br'))
}

function moveInlineContent(source: HTMLElement, target: HTMLElement) {
  while (source.firstChild) target.append(source.firstChild)
  ensureInlineBlockPlaceholder(target)
}

function replaceListItemWithBlock(item: HTMLElement, next: HTMLElement) {
  const list = item.parentElement
  if (!list || (list.tagName !== 'UL' && list.tagName !== 'OL')) {
    item.replaceWith(next)
    return
  }
  const siblings = [...list.children] as HTMLElement[]
  const index = siblings.indexOf(item)
  const beforeItems = siblings.slice(0, Math.max(0, index))
  const afterItems = siblings.slice(index + 1)
  if (!beforeItems.length && !afterItems.length) {
    list.replaceWith(next)
    return
  }
  const parent = list.parentNode
  if (!parent) return
  if (beforeItems.length) {
    const beforeList = list.cloneNode(false) as HTMLElement
    beforeList.append(...beforeItems)
    parent.insertBefore(beforeList, list)
  }
  parent.insertBefore(next, list)
  if (afterItems.length) {
    const afterList = list.cloneNode(false) as HTMLElement
    afterList.append(...afterItems)
    parent.insertBefore(afterList, list)
  }
  list.remove()
}

function applyContentCommand(command: ContentCommand): boolean {
  const block = currentBlock()
  if (!block || !block.matches(`p, ${headingSelector}, ul, ol, blockquote`)) return false
  const item = currentListItem()
  const source = item || block
  const snapshot = captureInlineSelection(source)
  const listTag = command.kind === 'list' && (command.ordered ? 'ol' : 'ul')
  let next: HTMLElement
  let target: HTMLElement
  if (listTag && !block.matches(listTag)) {
    next = markBlock(document.createElement(listTag))
    if (item) {
      next.append(...block.childNodes)
      target = item
    } else {
      target = document.createElement('li')
      moveInlineContent(source, target)
      next.append(target)
    }
    next.style.textAlign = block.style.textAlign
    block.replaceWith(next)
  } else {
    // 再次点击当前格式，保留行内样式和选区，只还原当前行。
    const tag =
      command.kind === 'heading' && command.level
        ? 'h' + command.level
        : command.kind === 'quote'
          ? 'blockquote'
          : 'p'
    next = markBlock(document.createElement(block.matches(tag) ? 'p' : tag))
    if (next.tagName === 'BLOCKQUOTE') next.dataset.blockType = 'quote'
    next.style.textAlign = block.style.textAlign
    moveInlineContent(source, next)
    if (item) replaceListItemWithBlock(item, next)
    else block.replaceWith(next)
    target = next
  }
  ensureTrailingParagraph()
  if (snapshot) restoreInlineSelection(target, snapshot)
  else focusElement(target)
  emitMarkdown()
  return true
}

function insertCommandAfterCurrent(command: Command) {
  headingOpen.value = false
  if (
    (command.kind === 'heading' || command.kind === 'list' || command.kind === 'quote') &&
    applyContentCommand(command)
  )
    return
  const selected = currentBlock()
  if (
    selected &&
    (command.kind === 'text' || command.kind === 'code') &&
    selected.dataset.blockType === command.kind
  ) {
    const paragraph = createParagraph()
    const pre = selected.querySelector<HTMLElement>('.fence-input')
    paragraph.textContent = pre ? fenceText(pre) : ''
    ensureInlineBlockPlaceholder(paragraph)
    selected.replaceWith(paragraph)
    ensureTrailingParagraph()
    focusElement(paragraph)
    emitMarkdown()
    return
  }
  const current =
    currentBlock() ||
    (editor.value?.lastElementChild instanceof HTMLElement
      ? (editor.value.lastElementChild as HTMLElement)
      : null)
  const next = createCommandBlock(command)
  if (current && isReplaceableEmptyBlock(current)) current.replaceWith(next)
  else if (current) current.after(next)
  else editor.value?.append(next)
  ensureTrailingParagraph()
  emitMarkdown()
  void nextTick(() => {
    if (command.kind === 'rule') focusElement(next.nextElementSibling as HTMLElement)
    else focusElement(next)
    updateToolbar()
  })
}

function inlineFragmentHasContent(fragment: DocumentFragment): boolean {
  const container = document.createElement('div')
  container.append(fragment.cloneNode(true))
  return hasMarkdownContent(blockText(container))
}

/** 从光标处拆出当前块后半段；没有实际正文时返回 null，交给“新增下一行”逻辑。 */
function extractInlineTailAtCaret(root: HTMLElement): DocumentFragment | null {
  const range = currentEditorRange()
  if (!range || !range.collapsed || !root.contains(range.startContainer)) return null
  const tail = document.createRange()
  tail.setStart(range.startContainer, range.startOffset)
  tail.setEnd(root, root.childNodes.length)
  if (!inlineFragmentHasContent(tail.cloneContents())) return null
  return tail.extractContents()
}

function appendSplitTail(source: HTMLElement, target: HTMLElement): boolean {
  const tail = extractInlineTailAtCaret(source)
  if (tail) target.append(tail)
  ensureInlineBlockPlaceholder(source)
  ensureInlineBlockPlaceholder(target)
  return Boolean(tail)
}

function splitParagraphAtCaret(block: HTMLElement) {
  const range = currentEditorRange()
  if (range && !range.collapsed && block.contains(range.endContainer)) range.deleteContents()
  const tail = extractInlineTailAtCaret(block)
  const heading = block.matches(headingSelector)
  const next = tail && heading ? (block.cloneNode(false) as HTMLElement) : createParagraph()
  if (tail) next.append(tail)
  if (!heading) next.style.textAlign = block.style.textAlign
  ensureInlineBlockPlaceholder(next)
  block.after(next)
  if (heading && !visibleBlockText(block)) {
    const empty = createParagraph(true)
    empty.dataset.keepEmpty = 'true'
    block.replaceWith(empty)
  } else ensureInlineBlockPlaceholder(block)
  ensureTrailingParagraph()
  focusElementAtStart(next)
  emitMarkdown()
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
  const fence = node.parentElement?.closest<HTMLElement>('.editor-code-fence')
  if (fence) refreshCodeHighlight(fence)
}

function transformParagraph(block: HTMLElement, finalize = false): boolean {
  const value = blockText(block)
  const heading = value.match(/^(#{1,6})[ \t]+(.*)$/)
  if (heading) {
    const element = markBlock(document.createElement(`h${heading[1]?.length || 1}`))
    element.style.textAlign = block.style.textAlign
    appendInlineContent(element, heading[2] || '')
    block.replaceWith(element)
    if (finalize) element.after(createParagraph(true))
    ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(finalize ? (element.nextElementSibling as HTMLElement) : element))
    return true
  }
  const unordered = value.match(/^[-+*][ \t]+(.*)$/)
  if (unordered) {
    const list = createList([unordered[1] || ''], false)
    block.replaceWith(list)
    ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(list))
    return true
  }
  const ordered = value.match(/^\d+[.)][ \t]+(.*)$/)
  if (ordered) {
    const list = createList([ordered[1] || ''], true)
    block.replaceWith(list)
    ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(list))
    return true
  }
  const quoted = value.match(/^>[ \t](.*)$/)
  if (quoted) {
    const quote = createQuote(quoted[1] || '')
    block.replaceWith(quote)
    ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(quote))
    return true
  }
  if (!finalize) return false

  const rule = value.match(/^([-*_])(?:[ \t]*\1){2,}$/)
  if (rule) {
    const wrapper = createRule()
    block.replaceWith(wrapper)
    const paragraph = createParagraph(true)
    wrapper.after(paragraph)
    emitMarkdown()
    void nextTick(() => focusElement(paragraph))
    return true
  }
  const fence = value.match(/^(`{3,}|~{3,})[ \t]*([^\s`~]*)?$/)
  const legacyFence = fence ? null : value.match(/^"""([A-Za-z0-9_+#.-]*)(?:""")?$/)
  if (fence || legacyFence) {
    const language = normalizeLanguage(fence?.[2] || legacyFence?.[1] || 'text')
    const wrapper = createFence(isTextLanguage(language) ? 'text' : 'code', language, '')
    block.replaceWith(wrapper)
    const paragraph = createParagraph(true)
    wrapper.after(paragraph)
    emitMarkdown()
    void nextTick(() => focusFence(wrapper))
    return true
  }
  return false
}

/** 当前选区所在的列表项 仅当它直接属于编辑器的 ul/ol 块时返回 */
function currentListItem(): HTMLElement | null {
  const selection = window.getSelection()
  const start = selection?.rangeCount ? selection.getRangeAt(0).startContainer : null
  const element = start?.nodeType === Node.TEXT_NODE ? start.parentElement : (start as HTMLElement | null)
  const item = element?.closest('li') ?? null
  return item &&
    (item.parentElement?.tagName === 'UL' || item.parentElement?.tagName === 'OL') &&
    item.closest('[data-editor-block="true"]') === item.parentElement
    ? item
    : null
}

/** 空标题退格退回普通段落 空列表项退格退出列表 */
function collapseEmptyBlock(block: HTMLElement, event: KeyboardEvent): boolean {
  if (block.matches(headingSelector) && !blockText(block).trim()) {
    event.preventDefault()
    const next = block.nextElementSibling as HTMLElement | null
    block.remove()
    const target = next?.tagName === 'P' ? next : ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(target))
    return true
  }
  if (block.tagName === 'P' && !blockText(block).trim()) {
    const previous = block.previousElementSibling as HTMLElement | null
    if (previous?.dataset.blockType === 'rule') {
      event.preventDefault()
      previous.remove()
      emitMarkdown()
      return true
    }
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
    if (item.nextElementSibling) paragraph.dataset.keepEmpty = 'true'
    replaceListItemWithBlock(item, paragraph)
    ensureTrailingParagraph()
    focusElementAtStart(paragraph)
    emitMarkdown()
    return
  }
  const next = document.createElement('li')
  const moved = appendSplitTail(item, next)
  item.after(next)
  emitMarkdown()
  void nextTick(() => {
    if (moved) focusElementAtStart(next)
    else focusElement(next)
  })
}
function onKeydown(event: KeyboardEvent) {
  const controlTarget =
    event.target instanceof HTMLButtonElement ||
    event.target instanceof HTMLSelectElement ||
    event.target instanceof HTMLInputElement
  if (controlTarget || event.isComposing) return
  if (event.key === 'Tab') {
    event.preventDefault()
    if (selectedInlineLink?.isConnected) {
      const selection = window.getSelection()
      const range = document.createRange()
      range.setStartAfter(selectedInlineLink)
      range.collapse(true)
      selection?.removeAllRanges()
      selection?.addRange(range)
      clearSelectedInlineLink()
    }
    // 使用可视的固定空格，避免浏览器把 Tab 当成焦点切换并把空格吞掉。
    insertTextAtCaret('\u00a0\u00a0')
    emitMarkdown()
    ensureTrailingParagraph()
    return
  }

  if (handleInlineLinkDeletion(event)) return

  const block = currentBlock()
  if (!block) return
  if (event.key === 'Backspace' && collapseEmptyBlock(block, event)) return
  if (event.key !== 'Enter' || event.shiftKey) return
  if (block.dataset.blockType === 'quote') {
    event.preventDefault()
    if (caretIsOnEmptyBlockLine(block)) {
      const paragraph = createParagraph(true)
      if (!visibleBlockText(block)) {
        block.replaceWith(paragraph)
      } else {
        trimTrailingBlockNewlines(block)
        block.after(paragraph)
      }
      ensureTrailingParagraph()
      emitMarkdown()
      void nextTick(() => focusElement(paragraph))
      return
    }
    insertTextAtCaret('\n')
    emitMarkdown()
    ensureTrailingParagraph()
    return
  }
  if (block.dataset.blockType) return
  const item = currentListItem()
  if (item) {
    event.preventDefault()
    splitListItem(item)
    return
  }
  if (block.matches(headingSelector) && !blockText(block).trim()) {
    event.preventDefault()
    const paragraph = createParagraph(true)
    block.replaceWith(paragraph)
    ensureTrailingParagraph()
    emitMarkdown()
    void nextTick(() => focusElement(paragraph))
    return
  }
  if (block.tagName === 'P' && transformParagraph(block, true)) {
    event.preventDefault()
    return
  }
  if (block.tagName !== 'P' && !block.matches(headingSelector)) return
  event.preventDefault()
  splitParagraphAtCaret(block)
}

function onPaste(event: ClipboardEvent) {
  if (event.target instanceof HTMLInputElement) return
  const imageFiles = [...(event.clipboardData?.files || [])].filter((file) => file.type.startsWith('image/'))
  if (imageFiles.length) {
    event.preventDefault()
    if (isArticleEditor.value) insertImages(imageFiles)
    else emit('content-image-error', '该输入框不支持图片输入。')
    return
  }

  event.preventDefault()
  const text = event.clipboardData?.getData('text/plain') || ''
  insertTextAtCaret(text)
  emitMarkdown()
  ensureTrailingParagraph()
}

function droppedImageFiles(dataTransfer: DataTransfer | null): File[] {
  if (!dataTransfer) return []
  const files = [...dataTransfer.files].filter((file) => file.type.startsWith('image/'))
  if (files.length) return files
  return [...dataTransfer.items]
    .filter((item) => item.kind === 'file' && item.type.startsWith('image/'))
    .map((item) => item.getAsFile())
    .filter((file): file is File => Boolean(file))
}

function onDragOver(event: DragEvent) {
  if (!droppedImageFiles(event.dataTransfer).length) return
  event.preventDefault()
  if (event.dataTransfer) event.dataTransfer.dropEffect = isArticleEditor.value ? 'copy' : 'none'
}

function onDrop(event: DragEvent) {
  const images = droppedImageFiles(event.dataTransfer)
  if (!images.length) return
  event.preventDefault()
  if (!isArticleEditor.value) {
    emit('content-image-error', '该输入框不支持图片输入。')
    return
  }
  const target = document.elementFromPoint(event.clientX, event.clientY)
  const preferred =
    target instanceof Element && editor.value?.contains(target)
      ? closestBlock(target)
      : currentBlock() || ensureTrailingParagraph()
  insertImages(images, preferred)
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
  const usedPlaceholders = new Set(
    [...Object.keys(props.previewImages || {}), ...Object.keys(props.imageStatuses || {})].filter((name) =>
      /^image[1-9]\d*$/i.test(name),
    ),
  )
  for (const block of editor.value?.querySelectorAll<HTMLElement>('.editor-image-block') || []) {
    const reference = block.dataset.reference || ''
    if (/^image[1-9]\d*$/i.test(reference)) usedPlaceholders.add(reference)
  }
  for (const file of accepted) {
    const filename = nextContentImagePlaceholder(usedPlaceholders)
    usedPlaceholders.add(filename)
    const previewUrl = URL.createObjectURL(file)
    const figure = createContentImageBlock(filename, previewUrl)
    if (isReplaceableEmptyBlock(anchor)) anchor.replaceWith(figure)
    else anchor.after(figure)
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
        <div class="toolbar-actions" role="group" aria-label="正文格式" @mousedown.prevent>
          <div class="heading-picker">
            <button
              type="button"
              class="heading-trigger"
              :aria-expanded="headingOpen"
              aria-label="选择标题级别"
              title="标题级别"
              @click="headingOpen = !headingOpen"
            >
              {{ headingLevel ? '标题' + headingLevel : '正文' }}<ChevronDown :size="14" />
            </button>
            <div v-show="headingOpen" class="heading-menu">
              <button
                v-for="level in headingLevels"
                :key="level"
                type="button"
                :aria-pressed="headingLevel === level"
                @click="insertCommandAfterCurrent({ kind: 'heading', level })"
              >
                <Check :size="16" :style="{ visibility: headingLevel === level ? 'visible' : 'hidden' }" />
                <span
                  :style="{ fontSize: level ? 26 - level * 2 + 'px' : '14px', fontWeight: level ? 700 : 400 }"
                  >{{ headingLabels[level] }}</span
                >
              </button>
            </div>
          </div>
          <div class="toolbar-icons">
            <button
              v-for="item in inlineCommands"
              :key="item.label"
              type="button"
              :aria-label="item.label"
              :title="item.label"
              :aria-pressed="activeInline.includes(item.label)"
              @click="item.action"
            >
              <component :is="item.icon" />
            </button>
            <button
              type="button"
              data-inline-toolbar="color"
              title="字体颜色"
              aria-label="字体颜色"
              @click="openInlineColorMenu"
            >
              <Baseline />
            </button>
            <span class="separator"></span>
            <button
              v-for="item in alignments"
              :key="item.value"
              type="button"
              :title="item.label"
              :aria-label="item.label"
              :aria-pressed="alignment === item.value"
              @click="alignBlocks(item.value)"
            >
              <component :is="item.icon" />
            </button>
            <span class="separator"></span>
            <button
              v-for="command in commands"
              :key="command.label"
              type="button"
              :aria-label="command.label"
              :title="command.label"
              :aria-pressed="isActive(command)"
              @click="insertCommandAfterCurrent(command)"
            >
              <component :is="command.icon" />
            </button>
            <span class="separator"></span>
            <button
              type="button"
              data-inline-toolbar="link"
              title="插入链接"
              aria-label="链接"
              @click="openLinkDialog"
            >
              <Link2 />
            </button>
            <button
              v-if="isArticleEditor"
              type="button"
              title="上传图片"
              aria-label="图片"
              @click="openImagePicker"
            >
              <ImageIcon />
            </button>
          </div>
        </div>
      </div>
    </Teleport>
    <input
      v-if="isArticleEditor"
      ref="imageInput"
      type="file"
      accept="image/jpeg,image/png"
      multiple
      hidden
      @change="onImageInput"
    />

    <div class="writing-layout">
      <nav
        class="editor-outline"
        :aria-label="isNoticeEditor ? '公告大纲' : isArticleEditor ? '文章大纲' : '知识大纲'"
        :class="{ expanded: outlineOpen }"
      >
        <strong><ListTree :size="17" />大纲</strong>
        <button
          type="button"
          class="outline-toggle"
          :aria-expanded="outlineOpen"
          @click="outlineOpen = !outlineOpen"
        >
          <ListTree :size="16" />大纲<ChevronDown :size="14" />
        </button>
        <div class="outline-list">
          <span v-if="!outline.length">暂无标题</span>
          <button
            v-for="(entry, index) in outline"
            :key="index"
            type="button"
            :class="{ active: activeHeading === entry.element }"
            :style="{ paddingLeft: (entry.level - 1) * 12 + 10 + 'px' }"
            :title="entry.text"
            @click="jumpToHeading(entry.element)"
          >
            {{ entry.text }}
          </button>
        </div>
      </nav>
      <div class="editor-canvas">
        <div
          ref="editor"
          class="editor-surface"
          contenteditable="true"
          spellcheck="false"
          role="textbox"
          aria-multiline="true"
          :aria-label="editorLabel"
          @input="onInput"
          @keydown="onKeydown"
          @paste="onPaste"
          @dragover="onDragOver"
          @drop="onDrop"
        />
        <span v-if="isEmpty" class="editor-placeholder">{{ editorPlaceholder }}</span>
      </div>
    </div>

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
  --editor-padding-x: 20px;
  --editor-padding-y: 18px;
  --editor-block-gap: 16px;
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
  padding-bottom: 24px;
}
.markdown-editor.external-toolbar {
  --editor-padding-x: 4px;
  --editor-padding-y: 14px;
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
.markdown-editor:not(.external-toolbar) .editor-toolbar {
  position: sticky;
  top: 0;
  z-index: 15;
  backdrop-filter: blur(14px);
}
.editor-toolbar.external-toolbar {
  justify-content: flex-start;
  border: 0;
  background: transparent;
  padding: 7px 0;
}
.toolbar-label {
  color: var(--muted);
  font-size: 12px;
  letter-spacing: 0.08em;
  white-space: nowrap;
}
.toolbar-actions,
.toolbar-icons {
  display: flex;
  align-items: center;
  gap: 2px;
  min-width: 0;
}
.toolbar-icons {
  overflow-x: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--field-border) transparent;
}
.toolbar-actions button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  gap: 6px;
  height: 32px;
  min-width: 32px;
  padding: 0 6px;
  color: var(--subtle);
  background: transparent;
  border: 0;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 500;
}
.toolbar-icons svg {
  width: 17px;
  height: 17px;
  stroke-width: 1.8;
}
.toolbar-actions button:hover,
.toolbar-actions button[aria-pressed='true'],
.heading-trigger[aria-expanded='true'] {
  color: var(--accent);
  background: var(--accent-soft);
}
.separator {
  flex: none;
  width: 1px;
  height: 16px;
  margin: 0 5px;
  background: var(--border);
}
.heading-picker {
  position: relative;
  flex: none;
  margin-right: 4px;
}
.heading-trigger {
  width: 78px;
}
.heading-menu {
  position: absolute;
  top: calc(100% + 7px);
  left: 0;
  z-index: 5;
  width: 188px;
  max-height: 60vh;
  overflow: auto;
  padding: 6px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-solid);
  box-shadow: 0 12px 32px rgb(28 43 68 / 14%);
}
.heading-menu button {
  width: 100%;
  justify-content: flex-start;
  height: auto;
  padding: 8px 10px;
}
.writing-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) clamp(170px, 16vw, 260px);
  align-items: start;
  gap: clamp(18px, 3vw, 44px);
}
.editor-outline {
  position: sticky;
  top: 72px;
  grid-area: 1 / 2;
  padding: 6px 0 6px 16px;
  border-left: 1px solid var(--border);
  color: var(--subtle);
  font-size: 14px;
}
.editor-outline strong,
.outline-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--ink);
  font-weight: 650;
}
.outline-toggle {
  display: none;
}
.outline-list {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 2px;
  margin-top: 12px;
  max-height: calc(100dvh - var(--site-header-height) - 155px);
  overflow-y: auto;
  font-size: 13px;
  font-weight: 400;
}
.outline-list span {
  color: var(--muted);
  padding: 5px 0;
}
.outline-list button {
  overflow: hidden;
  text-overflow: ellipsis;
  text-align: left;
  white-space: nowrap;
  padding: 6px 8px;
  border-radius: 6px;
}
.outline-list button:hover,
.outline-list button.active {
  color: var(--accent);
  background: var(--accent-soft);
}
.editor-canvas {
  position: relative;
  min-width: 0;
}
@media (max-width: 1000px) {
  .writing-layout {
    grid-template-columns: minmax(0, 1fr);
    gap: 6px;
  }
  .editor-outline {
    grid-area: auto;
    z-index: 9;
    top: 52px;
    padding: 4px 0;
    border: 0;
    background: var(--surface-solid);
  }
  .outline-toggle {
    display: flex;
    font-size: 13px;
    padding: 4px 8px;
  }
  .editor-outline strong,
  .editor-outline:not(.expanded) .outline-list {
    display: none;
  }
  .outline-list {
    max-height: 35vh;
  }
  .editor-surface :deep(:is(h1, h2, h3, h4, h5, h6)) {
    scroll-margin-top: 42px;
  }
}
@media (max-width: 680px) {
  .editor-outline {
    top: calc(var(--site-header-height) + 52px);
  }
  .editor-surface :deep(:is(h1, h2, h3, h4, h5, h6)) {
    scroll-margin-top: calc(var(--site-header-height) + 104px);
  }
}
.editor-surface {
  min-height: 330px;
  padding: var(--editor-padding-y) var(--editor-padding-x);
  outline: 0;
  color: var(--subtle);
  font-weight: 400;
  font-size: 14px;
  line-height: 1.85;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}
.editor-surface:focus {
  box-shadow: inset 0 0 0 2px color-mix(in srgb, var(--accent) 16%, transparent);
}
.editor-placeholder {
  position: absolute;
  top: var(--editor-padding-y);
  left: var(--editor-padding-x);
  color: var(--muted);
  pointer-events: none;
  font-size: 14px;
  line-height: 1.85;
}
.editor-surface :deep(> :first-child) {
  margin-top: 0;
}
.editor-surface :deep(:is(h1, h2, h3, h4, h5, h6)) {
  font-weight: 700;
  margin: var(--editor-block-gap) 0;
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
.editor-surface :deep(h4) {
  font-size: 17px;
}
.editor-surface :deep(h5) {
  font-size: 16px;
}
.editor-surface :deep(h6) {
  font-size: 15px;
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
.editor-surface :deep(.inline-code) {
  padding: 1px 5px;
  border-radius: 5px;
}
.editor-surface :deep(em) {
  font-style: italic;
}
.editor-surface :deep(s),
.editor-surface :deep(del) {
  text-decoration: line-through;
  text-decoration-thickness: 1.5px;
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
  margin: var(--editor-block-gap) 0;
  list-style: none;
}
.editor-surface :deep(ol) {
  padding-left: 1.7em;
  margin: var(--editor-block-gap) 0;
  list-style: decimal;
}
.editor-surface :deep(li) {
  position: relative;
  margin: 0.35em 0;
}
.editor-surface :deep(ul > li::before) {
  content: '·';
  position: absolute;
  left: -1.05em;
  color: var(--subtle);
  font-weight: 700;
}
.editor-surface :deep(blockquote) {
  margin: var(--editor-block-gap) 0;
  padding: 9px 16px;
  border-left: 3px solid color-mix(in srgb, var(--accent) 55%, transparent);
  border-radius: 0 10px 10px 0;
  background: var(--accent-soft);
  font-size: calc(1em - 1px);
}
.editor-surface :deep(.editor-rule-block) {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: var(--editor-block-gap) 0;
}
.editor-surface :deep(.editor-rule-block hr) {
  flex: 1;
  height: 1px;
  margin: 0;
  border: 0;
  background: var(--border);
}
.editor-surface :deep(.rule-remove) {
  padding: 3px 7px;
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--muted);
  background: var(--surface-solid);
  font-size: 11px;
}
.editor-surface :deep(.editor-fence) {
  margin: var(--editor-block-gap) 0;
  overflow: hidden;
  border-radius: 11px;
}
.editor-surface :deep(.editor-code-fence) {
  background: var(--code-background);
  border: 1px solid #393b40;
}
.editor-surface :deep(.fence-code-body) {
  position: relative;
  max-height: calc(12lh + 15px);
  overflow: auto;
  overscroll-behavior: contain;
  font: var(--code-block-size)/1.75 var(--code-block-font);
  letter-spacing: normal;
  tab-size: 4;
}
.editor-surface :deep(.fence-heading) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 11px;
  gap: 6px;
  margin-bottom: 8px;
  background: rgb(127 145 176 / 10%);
  border-bottom: 1px solid rgb(127 145 176 / 18%);
  color: #b9c7db;
  font-size: 12px;
  letter-spacing: 0.08em;
}
.editor-surface :deep(input.fence-description) {
  flex: 1;
  min-width: 0;
  padding: 4px 0;
  border: 0;
  border-radius: 0;
  outline: none;
  background: transparent;
  font: 400 var(--code-block-size)/1.6 var(--font-sans);
  color: inherit;
}
.editor-surface :deep(.editor-text-fence input.fence-description) {
  font-size: 14px;
}
.editor-surface :deep(.fence-description::placeholder) {
  color: currentColor;
  opacity: 0.65;
}
.editor-surface :deep(.editor-fence:focus-within) {
  border-color: var(--accent);
}
.editor-surface :deep(.copy-trigger) {
  padding: 3px 7px;
  border: 1px solid rgb(127 145 176 / 30%);
  border-radius: 5px;
  font-size: 12px;
  color: inherit;
  white-space: nowrap;
}
.editor-surface :deep(.copy-trigger:hover) {
  background: rgb(127 145 176 / 20%);
}
.editor-surface :deep(.copy-trigger.copied) {
  color: var(--secondary);
}
.editor-surface :deep(.editor-text-fence .fence-remove) {
  color: inherit;
}
.editor-surface :deep(.color-palette[hidden]) {
  display: none;
}
.editor-surface :deep(.fence-tools) {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.editor-surface :deep(.fence-heading select) {
  max-width: min(145px, 24vw);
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
.editor-surface :deep(.fence-input),
.editor-surface :deep(.fence-highlight) {
  display: block;
  box-sizing: border-box;
  width: 100%;
  height: auto;
  min-height: calc(1lh + 15px);
  margin: 0;
  padding: 2px 11px 13px;
  outline: 0;
  font: inherit;
  color: var(--code-foreground);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.editor-surface :deep(.fence-highlight) {
  position: absolute;
  inset: 0 0 auto;
  pointer-events: none;
  user-select: none;
}
.editor-surface :deep(.editor-code-fence .fence-input) {
  position: relative;
  color: transparent;
  caret-color: var(--code-foreground);
}
.editor-surface :deep(.editor-code-fence .fence-input::selection) {
  background: rgb(69 122 208 / 45%);
  color: transparent;
}
/* 文本框在编辑器里就呈现最终的高亮块配色 */
.editor-surface :deep(.editor-text-fence) {
  overflow: visible;
  border: 1px solid color-mix(in srgb, var(--hl-a) 24%, transparent);
  border-left: 3px solid var(--hl-a);
  background: color-mix(in srgb, var(--hl-a) 10%, var(--surface-solid));
}
.editor-surface :deep(.editor-text-fence .fence-heading) {
  color: color-mix(in srgb, var(--hl-a) 62%, var(--ink));
}
.editor-surface :deep(.editor-text-fence .fence-input) {
  font: 14px/1.7 var(--text-box-font);
  max-height: calc(12lh + 15px);
  overflow-y: auto;
  overscroll-behavior: contain;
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
  margin: var(--editor-block-gap) 0;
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
    width: 100%;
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
}
</style>
