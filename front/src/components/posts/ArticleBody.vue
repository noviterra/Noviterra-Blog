<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { renderContent } from '@/utils/content'

const props = defineProps<{
  content: string
  demo?: boolean
  format?: 'markdown' | 'html' | 'text'
  breaks?: boolean
  previewImages?: Record<string, string>
}>()
const html = computed(() =>
  renderContent(props.content, props.format ?? (props.demo ? 'markdown' : undefined), {
    breaks: props.breaks,
    previewImages: props.previewImages,
  }),
)
const prose = ref<HTMLElement>()
const previewSrc = ref('')
const failedNotes = new WeakMap<Element, () => void>()

/** 正文插图加载失败时替换为提示文案 不保留破图与空白 */
function markBroken(image: Element) {
  const note = document.createElement('span')
  note.className = 'image-broken-note'
  note.textContent = '图片加载失败'
  image.replaceWith(note)
}
function bindContentImages() {
  const root = prose.value
  if (!root) return
  for (const image of root.querySelectorAll('img.article-content-image')) {
    const target = image as HTMLImageElement
    const onError = () => markBroken(target)
    failedNotes.set(target, onError)
    target.addEventListener('error', onError)
    // 首次绑定时可能已经加载失败 error不会重放 用complete兜底
    if (target.complete && target.naturalWidth === 0) markBroken(target)
  }
}
watch(html, () => nextTick(bindContentImages))

/** 单击正文插图 当前标签页内全屏预览 */
function onProseImageClick(event: MouseEvent) {
  if (!(event.target instanceof HTMLElement)) return
  const image = event.target.closest<HTMLImageElement>('img.article-content-image')
  if (!image) return
  previewSrc.value = image.currentSrc || image.src
}
function closePreview() {
  previewSrc.value = ''
}
function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && previewSrc.value) closePreview()
}
onMounted(() => {
  bindContentImages()
  window.addEventListener('keydown', onKeydown)
})
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))

/** 取块内纯文本 优先 code 节点 避免把复制按钮的文字一起复制 */
function blockText(block: HTMLElement): string {
  const code = block.querySelector('code')
  if (code) return code.textContent ?? ''
  const clone = block.cloneNode(true) as HTMLElement
  clone.querySelector('button.copy-trigger')?.remove()
  return clone.textContent ?? ''
}
async function copyText(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // 剪贴板 API 不可用时退回 execCommand
  }
  const area = document.createElement('textarea')
  area.value = text
  area.setAttribute('readonly', '')
  area.style.position = 'fixed'
  area.style.opacity = '0'
  document.body.appendChild(area)
  area.select()
  const ok = document.execCommand('copy')
  area.remove()
  return ok
}
async function onProseClick(event: MouseEvent) {
  if (!(event.target instanceof HTMLElement)) return
  onProseImageClick(event)
  const button = event.target.closest<HTMLButtonElement>('button.copy-trigger')
  const block = button?.closest('pre')
  if (!button || !block) return
  const ok = await copyText(blockText(block))
  button.textContent = ok ? '已复制' : '复制失败'
  button.classList.toggle('copied', ok)
  window.setTimeout(() => {
    button.textContent = '复制'
    button.classList.remove('copied')
  }, 1600)
}
</script>
<template>
  <!-- renderContent sanitizes all HTML before it reaches this single rendering boundary. -->
  <!-- eslint-disable-next-line vue/no-v-html -->
  <div ref="prose" class="article-prose" @click="onProseClick" v-html="html" />
  <!-- 正文插图预览 仅支持当前标签页内打开 -->
  <div v-if="previewSrc" class="image-preview" role="dialog" aria-label="插图预览" @click="closePreview">
    <button type="button" class="preview-close" aria-label="关闭预览" @click.stop="closePreview">✕</button>
    <img :src="previewSrc" alt="正文插图预览" @click.stop />
  </div>
</template>
<style scoped>
.image-preview {
  position: fixed;
  inset: 0;
  z-index: 90;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
  background: rgb(5 12 24 / 82%);
}
.image-preview img {
  max-width: 100%;
  max-height: 100%;
  border-radius: 12px;
  box-shadow: 0 24px 64px rgb(0 0 0 / 45%);
}
.preview-close {
  position: absolute;
  top: 18px;
  left: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border: 1px solid rgb(255 255 255 / 24%);
  border-radius: 50%;
  background: rgb(255 255 255 / 10%);
  color: #f4f8ff;
  font-size: 18px;
  line-height: 1;
  cursor: pointer;
  transition:
    background 0.18s,
    color 0.18s;
}
.preview-close:hover {
  background: rgb(255 255 255 / 22%);
  color: #fff;
}
.article-prose :deep(.image-broken-note) {
  display: block;
  margin: 1.5em auto;
  padding: 26px 14px;
  border: 1px dashed var(--border);
  border-radius: 11px;
  background: var(--accent-soft);
  color: var(--subtle);
  font-size: 14px;
  text-align: center;
}
.article-prose :deep(img.article-content-image) {
  cursor: zoom-in;
}
.article-prose {
  --article-block-gap: 24px;
  font-family: var(--font-sans);
  color: var(--subtle);
  font-size: 16px;
  line-height: 1.95;
  letter-spacing: 0.01em;
  overflow-wrap: anywhere;
}
.article-prose :deep(h1) {
  font-size: 25px;
  color: var(--ink);
  margin: var(--article-block-gap) 0;
  line-height: 1.6;
  font-family: var(--font-display);
  font-weight: 700;
  scroll-margin-top: calc(var(--site-header-height) + 26px);
}
.article-prose :deep(h2) {
  font-size: 21px;
  color: var(--ink);
  margin: var(--article-block-gap) 0;
  line-height: 1.6;
  font-family: var(--font-display);
  font-weight: 700;
  scroll-margin-top: calc(var(--site-header-height) + 26px);
}
.article-prose :deep(h3) {
  font-size: 17px;
  margin: var(--article-block-gap) 0;
  font-family: var(--font-display);
  font-weight: 700;
  scroll-margin-top: calc(var(--site-header-height) + 26px);
}
.article-prose :deep(p) {
  margin: 1.1em 0;
}
.article-prose :deep(a) {
  color: var(--accent);
  text-decoration: underline;
  text-underline-offset: 4px;
}
.article-prose :deep(.inline-link) {
  color: var(--accent);
  text-decoration: underline;
  text-underline-offset: 4px;
}
.article-prose :deep(.inline-text-color[data-inline-color='red']) {
  color: #d9485f;
}
.article-prose :deep(.inline-text-color[data-inline-color='orange']) {
  color: #d97706;
}
.article-prose :deep(.inline-text-color[data-inline-color='green']) {
  color: #2f8f6b;
}
.article-prose :deep(.inline-text-color[data-inline-color='purple']) {
  color: #7558d6;
}
.article-prose :deep(.inline-text-color[data-inline-color='gray']) {
  color: #778196;
}
.article-prose :deep(.inline-text-color[data-inline-color='black']) {
  color: #20283a;
}
.article-prose :deep(blockquote) {
  margin: var(--article-block-gap) 0;
  padding: 1px 20px;
  border-left: 3px solid color-mix(in srgb, var(--accent) 55%, transparent);
  background: var(--accent-soft);
  border-radius: 0 9px 9px 0;
  font-size: 16px;
}
.article-prose :deep(pre) {
  position: relative;
  margin: var(--article-block-gap) 0;
  padding: 34px 20px 20px;
  color: #dbe7f7;
  border: 1px solid #273244;
  background: #12161d;
  box-shadow: 0 10px 28px rgb(5 12 24 / 14%);
  overflow: auto;
  /* 最多展示 12 行；未超限时随内容增高，超限后固定高度并内部滚动 */
  max-height: calc(21em + 54px);
  overscroll-behavior: contain;
  border-radius: 10px;
  font-family: var(--font-code);
  line-height: 1.75;
  font-size: 14px;
  tab-size: 4;
}
.article-prose :deep(.copy-trigger) {
  position: absolute;
  top: 9px;
  right: 10px;
  display: inline-flex;
  align-items: center;
  padding: 4px 10px;
  border: 1px solid rgb(255 255 255 / 16%);
  border-radius: 8px;
  background: rgb(255 255 255 / 9%);
  color: #b9cbe4;
  font-family: var(--font-sans);
  font-size: 13px;
  line-height: 1.6;
  cursor: pointer;
  transition:
    background 0.18s,
    color 0.18s;
}
.article-prose :deep(.copy-trigger:hover) {
  background: rgb(255 255 255 / 18%);
  color: #eaf2ff;
}
.article-prose :deep(.copy-trigger.copied) {
  color: #7ee0c0;
  border-color: rgb(126 224 192 / 40%);
}
.article-prose :deep(pre[data-language='text'] .copy-trigger) {
  border-color: var(--field-border);
  background: var(--surface-solid);
  color: var(--accent);
}
.article-prose :deep(pre[data-language='text'] .copy-trigger:hover) {
  background: var(--accent-soft);
}
.article-prose :deep(pre[data-language='text'] .copy-trigger.copied) {
  color: var(--secondary);
  border-color: color-mix(in srgb, var(--secondary) 45%, transparent);
}
.article-prose :deep(pre::before) {
  content: attr(data-language);
  position: absolute;
  top: 10px;
  left: 16px;
  color: #8fa6c4;
  font: 600 10px/1 var(--font-code);
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
.article-prose :deep(pre[data-language='text']) {
  /* 文本框与文章简介同款高亮块 具体色相由 data-text-color 决定 */
  background: linear-gradient(
    120deg,
    color-mix(in srgb, var(--hl-a) 15%, transparent),
    color-mix(in srgb, var(--hl-b) 12%, transparent)
  );
  border: 1px solid color-mix(in srgb, var(--hl-a) 22%, transparent);
  border-left: 3px solid var(--hl-a);
  box-shadow: none;
  padding-top: 44px;
  max-height: calc(12lh + 66px);
}
.article-prose :deep(code) {
  font-family: var(--font-code);
  font-size: 0.9em;
  background: var(--accent-soft);
  border-radius: 4px;
  padding: 2px 4px;
}
.article-prose :deep(pre code) {
  background: none;
  padding: 0;
  color: inherit;
  white-space: pre;
}
.article-prose :deep(pre[data-language='text']),
.article-prose :deep(pre[data-language='text'] > code) {
  font: inherit;
  font-size: 14px;
  color: inherit;
  letter-spacing: inherit;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.article-prose :deep(.tok-comment) {
  color: var(--code-comment);
}
.article-prose :deep(.tok-variable) {
  color: var(--code-variable);
}
.article-prose :deep(.tok-number) {
  color: var(--code-number);
}
.article-prose :deep(.tok-string) {
  color: var(--code-string);
}
.article-prose :deep(.tok-keyword) {
  color: var(--code-keyword);
}
.article-prose :deep(ul) {
  margin: var(--article-block-gap) 0;
  padding-left: 1.4em;
  list-style: none;
}
.article-prose :deep(ol) {
  margin: var(--article-block-gap) 0;
  padding-left: 1.5em;
  list-style: decimal;
}
.article-prose :deep(li) {
  position: relative;
  margin-block: 0.5em;
}
.article-prose :deep(ul > li::before) {
  content: '·';
  position: absolute;
  left: -1.05em;
  color: var(--subtle);
  font-weight: 700;
}
.article-prose :deep(img) {
  display: block;
  max-width: 100%;
  max-height: 700px;
  height: auto;
  margin: var(--article-block-gap) auto;
  border-radius: 11px;
}
.article-prose :deep(table) {
  display: block;
  width: 100%;
  overflow: auto;
  border-collapse: collapse;
  margin-block: var(--article-block-gap);
}
.article-prose :deep(td),
.article-prose :deep(th) {
  border: 1px solid var(--border);
  padding: 8px 14px;
}
.article-prose :deep(th) {
  background: var(--accent-soft);
}
.article-prose :deep(hr) {
  margin-block: var(--article-block-gap);
  border: 0;
  border-top: 1px solid var(--border);
}
</style>
