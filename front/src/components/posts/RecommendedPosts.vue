<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { BookOpen, ChevronLeft, ChevronRight } from '@lucide/vue'
import { site } from '@/config/site'
import { articleManagementApi } from '@/services/api'
import { repository } from '@/services/repository'
import { useReadingStore } from '@/stores/reading'
import type { Post } from '@/types/blog'
import { paginationItems } from '@/utils/pagination'
import { rankRecommendations } from '@/utils/recommendations'

const route = useRoute()
const reading = useReadingStore()
const articles = shallowRef<Post[]>([])
const loading = ref(false)
const failed = ref(false)
const retry = ref(0)
const pageSize = 10
const page = ref(1)
const jumpPage = ref<number>()
const ranked = computed(() => rankRecommendations(articles.value, String(route.params.id), reading.tags))
const totalPages = computed(() => Math.ceil(ranked.value.length / pageSize))
const offset = computed(() => (page.value - 1) * pageSize)
const visible = computed(() => ranked.value.slice(offset.value, offset.value + pageSize))

watch(
  [() => reading.publisherId, () => route.params.id, retry],
  async ([publisherId], _, onCleanup) => {
    const controller = new AbortController()
    const signal = controller.signal
    onCleanup(() => controller.abort())
    articles.value = []
    failed.value = false
    page.value = 1
    jumpPage.value = undefined
    if (!publisherId) return
    loading.value = true
    const posts: Post[] = []
    try {
      for (let index = 1; ; index++) {
        const result =
          site.dataSource === 'demo'
            ? await repository.listPosts({ page: index, pageSize: site.pageSize, keyword: '' }, signal)
            : await articleManagementApi.listByUser(publisherId, index, site.pageSize, signal)
        if (signal.aborted) return
        posts.push(...result.items)
        if (!result.hasMore || !result.items.length) break
      }
      articles.value = posts
    } catch {
      if (!signal.aborted) failed.value = true
    } finally {
      if (!signal.aborted) loading.value = false
    }
  },
  { immediate: true },
)

function jump() {
  if (jumpPage.value && jumpPage.value >= 1 && jumpPage.value <= totalPages.value) {
    page.value = jumpPage.value
    jumpPage.value = undefined
  }
}
</script>

<template>
  <section
    v-if="loading || failed || ranked.length"
    class="recommendations glass-card"
    aria-labelledby="recommend-title"
  >
    <h2 id="recommend-title" class="widget-title"><BookOpen aria-hidden="true" />猜你想读</h2>
    <p v-if="loading" role="status">正在整理推荐文章…</p>
    <p v-else-if="failed" role="alert">
      推荐文章暂时无法加载。<button type="button" @click="retry++">重试</button>
    </p>
    <ol v-else :start="offset + 1">
      <li v-for="(post, index) in visible" :key="post.id">
        <span class="rank" :data-rank="offset + index + 1" aria-hidden="true">{{ offset + index + 1 }}</span>
        <RouterLink
          :to="{ name: 'post', params: { id: post.id } }"
          target="_blank"
          rel="noopener"
          :title="`[${post.category || '未分类'}]${post.title}`"
          >[{{ post.category || '未分类' }}]{{ post.title }}</RouterLink
        >
      </li>
    </ol>
    <nav v-if="totalPages > 1" aria-label="推荐文章分页">
      <button v-if="page > 1" type="button" aria-label="上一页" @click="page--">
        <ChevronLeft :size="14" />
      </button>
      <template v-for="(item, index) in paginationItems(page, totalPages)" :key="index">
        <span v-if="item === 'ellipsis'" aria-hidden="true">…</span>
        <button v-else type="button" :aria-current="item === page ? 'page' : undefined" @click="page = item">
          {{ item }}
        </button>
      </template>
      <button v-if="page < totalPages" type="button" aria-label="下一页" @click="page++">
        <ChevronRight :size="14" />
      </button>
      <form v-if="totalPages > 7" @submit.prevent="jump">
        <input
          v-model.number="jumpPage"
          aria-label="推荐页码"
          type="number"
          min="1"
          :max="totalPages"
          required
        />
        <button type="submit">跳转</button>
      </form>
    </nav>
  </section>
</template>

<style scoped>
.recommendations {
  padding: 19px 15px;
}
.widget-title {
  margin: 0 0 10px 3px;
}
p {
  color: var(--muted);
  font-size: 13px;
}
p button,
li a:hover {
  color: var(--accent);
}
li {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-block: 7px;
  font-size: 13px;
  line-height: 1.6;
}
li a {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
  color: var(--subtle);
}
.rank {
  display: grid;
  place-items: center;
  flex: none;
  min-width: 20px;
  height: 20px;
  padding-inline: 3px;
  border-radius: 6px;
  color: var(--muted);
  background: color-mix(in srgb, currentColor 10%, transparent);
  font: 600 11px var(--font-code);
}
.rank[data-rank='1'] {
  color: #e04f72;
}
.rank[data-rank='2'] {
  color: #d17c27;
}
.rank[data-rank='3'] {
  color: #aa63d3;
}
.rank[data-rank='4'] {
  color: var(--accent);
}
.rank[data-rank='5'] {
  color: #299c7e;
}
nav,
form {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  flex-wrap: wrap;
}
nav {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--border);
  font-size: 12px;
  color: var(--muted);
}
nav button {
  display: grid;
  place-items: center;
  min-width: 24px;
  height: 26px;
  padding-inline: 5px;
  border-radius: 6px;
  background: color-mix(in srgb, var(--surface-solid) 80%, transparent);
}
nav button:hover {
  color: var(--accent);
  background: var(--accent-soft);
}
nav button[aria-current] {
  background: var(--accent);
  color: var(--surface-solid);
}
form input {
  width: 52px;
  height: 26px;
  padding: 2px 4px;
  border: 1px solid var(--field-border);
  border-radius: 6px;
  background: var(--field-bg);
}
</style>
