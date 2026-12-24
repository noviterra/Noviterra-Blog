<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { ArrowUpRight } from '@lucide/vue'
import { repository } from '@/services/repository'
import { errorMessage } from '@/services/http'
import { categoryLink } from '@/config/articles'
import type { Post } from '@/types/blog'
import PostCard from '@/components/posts/PostCard.vue'
import PostSkeleton from '@/components/posts/PostSkeleton.vue'
import ContentState from '@/components/common/ContentState.vue'

const emit = defineEmits<{ settled: [] }>()
const latest = ref<Post[]>([])
const loading = ref(true)
const error = ref('')
let controller: AbortController | undefined
async function load() {
  controller?.abort()
  const request = new AbortController()
  controller = request
  loading.value = true
  error.value = ''
  try {
    // 后端列表已按创建时间倒序；满足最小页长后只取前三篇，不与分类页共用搜索或分页状态。
    const result = await repository.listPosts({ page: 1, pageSize: 5, keyword: '' }, request.signal)
    if (!request.signal.aborted) latest.value = result.items.slice(0, 3)
  } catch (cause) {
    if (!request.signal.aborted) error.value = errorMessage(cause)
  } finally {
    if (!request.signal.aborted) {
      loading.value = false
      emit('settled')
    }
  }
}
onMounted(load)
onUnmounted(() => controller?.abort())
</script>

<template>
  <section aria-labelledby="latest-title" :aria-busy="loading">
    <header class="latest-heading glass-card">
      <div>
        <h2 id="latest-title">最新手记</h2>
      </div>
      <RouterLink class="soft-button" :to="categoryLink()">按分类浏览 <ArrowUpRight /></RouterLink>
    </header>
    <PostSkeleton v-if="loading" />
    <ContentState v-else-if="error" title="暂时无法加载最新文章" :description="error" retry @retry="load" />
    <ContentState
      v-else-if="!latest.length"
      title="还没有文章"
      description="这里会展示小站最近发布的手记。"
    />
    <div v-else class="latest-grid">
      <PostCard v-for="(post, index) in latest" :key="post.id" :post="post" :index="index" compact />
    </div>
  </section>
</template>

<style scoped>
.latest-heading {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 17px 22px;
  margin-bottom: 13px;
}
.latest-heading h2 {
  font-family: var(--font-display);
  font-size: clamp(23px, 3vw, 32px);
  font-weight: 700;
  margin-top: 3px;
}
.latest-heading a {
  flex-shrink: 0;
}
.latest-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  align-items: stretch;
  gap: 12px;
}
@media (min-width: 900px) and (max-width: 1110px), (max-width: 700px) {
  .latest-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 479px) {
  .latest-heading {
    padding: 13px 14px;
  }
  .latest-heading a {
    padding-inline: 10px;
  }
}
</style>
