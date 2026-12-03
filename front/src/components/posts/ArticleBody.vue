<script setup lang="ts">
import { computed } from 'vue'
import { renderContent } from '@/utils/content'
const props = defineProps<{ content: string; demo?: boolean }>()
const html = computed(() => renderContent(props.content, props.demo ? 'markdown' : undefined))
</script>
<template>
  <!-- renderContent sanitizes all HTML before it reaches this single rendering boundary. -->
  <!-- eslint-disable-next-line vue/no-v-html -->
  <div class="article-prose" v-html="html" />
</template>
<style scoped>
.article-prose {
  color: var(--subtle);
  font-size: 14px;
  line-height: 2.1;
  overflow-wrap: anywhere;
}
.article-prose :deep(h1) {
  font-size: 25px;
  color: var(--ink);
  margin: 1.5em 0 0.8em;
  line-height: 1.6;
  font-weight: 600;
}
.article-prose :deep(h2) {
  font-size: 21px;
  color: var(--ink);
  margin: 1.8em 0 0.8em;
  line-height: 1.6;
  font-weight: 600;
}
.article-prose :deep(h3) {
  font-size: 17px;
  margin: 1.5em 0 0.7em;
  font-weight: 600;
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
  border-left: 3px solid var(--accent);
  background: var(--accent-soft);
  border-radius: 0 9px 9px 0;
  font-size: 15px;
}
.article-prose :deep(pre) {
  padding: 20px;
  background: var(--accent-soft);
  overflow: auto;
  border-radius: 12px;
  line-height: 1.8;
  font-size: 14px;
}
.article-prose :deep(code) {
  font-family: 'Cascadia Code', Consolas, monospace;
  font-size: 0.9em;
  background: var(--accent-soft);
  border-radius: 4px;
  padding: 2px 4px;
}
.article-prose :deep(pre code) {
  background: none;
  padding: 0;
}
.article-prose :deep(ul) {
  padding-left: 1.5em;
  list-style: disc;
}
.article-prose :deep(ol) {
  padding-left: 1.5em;
  list-style: decimal;
}
.article-prose :deep(li) {
  margin-block: 0.5em;
}
.article-prose :deep(img) {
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
