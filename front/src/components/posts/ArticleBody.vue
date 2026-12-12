<script setup lang="ts">
import { computed } from 'vue'
import { renderContent } from '@/utils/content'

const props = defineProps<{ content: string; demo?: boolean; format?: 'markdown' | 'html' | 'text' }>()
const html = computed(() =>
  renderContent(props.content, props.format ?? (props.demo ? 'markdown' : undefined)),
)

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
  <div class="article-prose" @click="onProseClick" v-html="html" />
</template>
<style scoped>
.article-prose {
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
  margin: 1.5em 0 0.8em;
  line-height: 1.6;
  font-family: var(--font-display);
  font-weight: 700;
  scroll-margin-top: calc(var(--site-header-height) + 26px);
}
.article-prose :deep(h2) {
  font-size: 21px;
  color: var(--ink);
  margin: 1.8em 0 0.8em;
  line-height: 1.6;
  font-family: var(--font-display);
  font-weight: 700;
  scroll-margin-top: calc(var(--site-header-height) + 26px);
}
.article-prose :deep(h3) {
  font-size: 17px;
  margin: 1.5em 0 0.7em;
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
.article-prose :deep(blockquote) {
  margin: 1.5em 0;
  padding: 1px 20px;
  border-left: 3px solid color-mix(in srgb, var(--accent) 55%, transparent);
  background: var(--accent-soft);
  border-radius: 0 9px 9px 0;
  font-size: 16px;
}
.article-prose :deep(pre) {
  position: relative;
  padding: 34px 20px 20px;
  color: #dbe7f7;
  border: 1px solid #273244;
  background: #12161d;
  box-shadow: 0 10px 28px rgb(5 12 24 / 14%);
  overflow: auto;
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
  color: var(--subtle);
  background: color-mix(in srgb, var(--accent-soft) 45%, var(--surface-solid));
  box-shadow: none;
  font-family: var(--font-sans);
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
  padding-left: 1.4em;
  list-style: none;
}
.article-prose :deep(ol) {
  padding-left: 1.5em;
  list-style: decimal;
}
.article-prose :deep(li) {
  position: relative;
  margin-block: 0.5em;
}
.article-prose :deep(li::before) {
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
  margin: 1.5em auto;
  border-radius: 11px;
}
.article-prose :deep(table) {
  display: block;
  width: 100%;
  overflow: auto;
  border-collapse: collapse;
  margin-block: 1.5em;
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
  margin-block: 2em;
  border: 0;
  border-top: 1px solid var(--border);
}
</style>
