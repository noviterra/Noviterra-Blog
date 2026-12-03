<script setup lang="ts">
import { computed } from 'vue'
import { Tags } from '@lucide/vue'
import { useRoute } from 'vue-router'
import { categoryLink, findCategory } from '@/config/articles'
import { usePostsStore } from '@/stores/posts'
const posts = usePostsStore()
const route = useRoute()
const category = computed(() => findCategory(route.params.category))
const tags = computed(() => (category.value ? posts.tags : []))
function tagLink(tag: string) {
  return categoryLink(category.value, {
    q: typeof route.query.q === 'string' ? route.query.q : undefined,
    tag,
  })
}
</script>
<template>
  <section class="tag-cloud glass-card">
    <h2 class="widget-title"><Tags /> 灵感标签<span v-if="category">当前已载</span></h2>
    <div v-if="tags.length" class="cloud-links">
      <RouterLink
        v-for="(tag, index) in tags"
        :key="tag.name"
        :to="tagLink(tag.name)"
        :class="{ active: posts.activeTag === tag.name, alternate: index % 3 === 1 }"
        >{{ tag.name }}<span>{{ tag.count }}</span></RouterLink
      >
    </div>
    <p v-else-if="category" class="tag-empty">文章加载后，标签会在这里出现。</p>
    <RouterLink v-else class="soft-button" :to="categoryLink()">到学习札记找标签</RouterLink>
    <p class="cloud-caption">点击一个标签，遇见相近的灵感。</p>
  </section>
</template>
<style scoped>
.tag-cloud {
  padding: 20px;
}
.widget-title > span {
  margin-left: auto;
  font-size: 12px;
  color: var(--muted);
  font-weight: 400;
}
.cloud-links {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.cloud-links a {
  padding: 6px 9px;
  display: inline-flex;
  align-items: center;
  gap: 9px;
  border-radius: 6px;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 13px;
}
.cloud-links a.alternate {
  background: color-mix(in srgb, #c6bca0 18%, var(--surface-solid));
  color: var(--subtle);
}
.cloud-links a.active {
  outline: 1px solid var(--accent);
}
.cloud-links a span {
  opacity: 0.6;
  font-size: 12px;
}
.cloud-caption {
  font-size: 12px;
  color: var(--muted);
  border-top: 1px dashed var(--border);
  padding-top: 15px;
  margin: 18px 0 0;
}
.tag-empty {
  font-size: 13px;
  color: var(--muted);
  line-height: 1.8;
}
</style>
