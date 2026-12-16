<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import ArticleToc from '@/components/posts/ArticleToc.vue'
import ArticleActions from '@/components/posts/ArticleActions.vue'
import { site } from '@/config/site'

/** 详情页右栏：文章目录在上 互动图标紧随其下 整栏吸顶不随正文滚动 */
const route = useRoute()
const articleId = computed(() => String(route.params.id || ''))
</script>

<template>
  <aside class="side-rail" aria-label="文章目录与互动">
    <ArticleToc />
    <ArticleActions v-if="site.dataSource !== 'demo' && articleId" :article-id="articleId" />
  </aside>
</template>

<style scoped>
.side-rail {
  position: sticky;
  top: calc(var(--site-header-height) + 22px);
  align-self: start;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.side-rail :deep(.article-toc) {
  position: relative;
  top: auto;
  max-height: calc(100svh - var(--site-header-height) - 150px);
}
@media (max-width: 899px) {
  /* 单列布局时仍排在正文之前 */
  .side-rail {
    order: -1;
    position: static;
    top: auto;
    display: block;
  }
  .side-rail :deep(.article-toc) {
    max-height: none;
  }
}
</style>
