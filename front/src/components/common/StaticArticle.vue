<script setup lang="ts">
import ArticleBody from '@/components/posts/ArticleBody.vue'

/** 用文章版式承载站点自身的长文本 关于页与未来的说明页共用 */
defineProps<{ title: string; intro: string; content: string }>()
</script>

<template>
  <article class="static-article glass-card">
    <h1 class="page-heading">{{ title }}</h1>
    <p class="static-intro">{{ intro }}</p>
    <ArticleBody :content="content" />
  </article>
</template>

<style scoped>
.static-article {
  padding: clamp(24px, 3vw, 34px) clamp(20px, 3.4vw, 38px) 30px;
}
.static-article h1 {
  margin: 0 0 18px;
  overflow-wrap: anywhere;
}
.static-intro {
  margin: 0 0 6px;
  padding: 18px 20px;
  border-radius: 11px;
  background: var(--accent-soft);
  color: var(--subtle);
  font-size: 15px;
  line-height: 1.9;
}
.static-article :deep(.article-prose img) {
  display: block;
  width: 100%;
  margin: 24px 0;
  border: 1px solid var(--border);
  border-radius: 15px;
  background: var(--surface-solid);
}
</style>
