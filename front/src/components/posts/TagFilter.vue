<script setup lang="ts">
import { Hash } from '@lucide/vue'
import { useRoute, useRouter } from 'vue-router'
import { usePostsStore } from '@/stores/posts'
const route = useRoute()
const router = useRouter()
const posts = usePostsStore()
function select(tag: string) {
  void router.replace({
    name: 'article-category',
    params: route.params,
    query: { ...route.query, tag: tag || undefined },
  })
}
</script>
<template>
  <div id="topics" class="tag-filter" role="group" aria-label="按标签筛选文章">
    <button
      type="button"
      :class="{ active: !posts.activeTag }"
      :aria-pressed="!posts.activeTag"
      @click="select('')"
    >
      全部标签</button
    ><button
      v-for="tag in posts.tags"
      :key="tag.name"
      type="button"
      :class="{ active: posts.activeTag === tag.name }"
      :aria-pressed="posts.activeTag === tag.name"
      @click="select(tag.name)"
    >
      <Hash :size="11" />{{ tag.name }}</button
    ><button
      v-if="posts.activeTag && !posts.tags.some((t) => t.name === posts.activeTag)"
      class="active"
      type="button"
      aria-pressed="true"
      @click="select('')"
    >
      {{ posts.activeTag }} ×
    </button>
    <button v-if="posts.tagLoadFailed" type="button" @click="posts.loadTags()">重新加载标签</button>
  </div>
</template>
<style scoped>
.tag-filter {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  padding: 0;
  scroll-margin-top: 110px;
}
.tag-filter button {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--subtle);
  font-size: 14px;
  padding: 6px 11px;
  border-radius: 7px;
}
.tag-filter button.active {
  background: var(--accent);
  color: var(--surface-solid);
}
.tag-filter button:not(.active):hover {
  background: var(--accent-soft);
}
@media (max-width: 639px) {
  .tag-filter {
    gap: 4px;
  }
  .tag-filter button {
    font-size: 14px;
    padding: 7px 10px;
  }
}
</style>
