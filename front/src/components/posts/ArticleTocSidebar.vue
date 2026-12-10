<script setup lang="ts">
import ArticleToc from '@/components/posts/ArticleToc.vue'
</script>

<template>
  <aside class="left-rail toc-rail" aria-label="文章目录">
    <ArticleToc />
  </aside>
</template>

<style scoped>
.left-rail {
  position: sticky;
  top: calc(var(--site-header-height) + 22px);
  align-self: start;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.left-rail :deep(.article-toc) {
  position: relative;
  top: auto;
  max-height: calc(100svh - var(--site-header-height) - 44px);
}
@media (max-width: 899px) {
  .left-rail {
    position: static;
    top: auto;
    display: block;
  }
  .left-rail :deep(.article-toc) {
    max-height: none;
  }
}
</style>
