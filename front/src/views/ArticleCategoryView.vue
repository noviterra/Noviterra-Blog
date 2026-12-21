<script setup lang="ts">
import { computed, onBeforeUnmount, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { categoryLink, defaultArticleCategory, findCategory } from '@/config/articles'
import SearchInput from '@/components/common/SearchInput.vue'
import TagFilter from '@/components/posts/TagFilter.vue'
import PostCard from '@/components/posts/PostCard.vue'
import PostSkeleton from '@/components/posts/PostSkeleton.vue'
import ContentState from '@/components/common/ContentState.vue'
import { usePostsStore } from '@/stores/posts'
import type { PostCategory } from '@/types/blog'
import { paginationItems } from '@/utils/pagination'

const posts = usePostsStore()
const route = useRoute()
const router = useRouter()
const category = computed(() => findCategory(route.params.category) ?? defaultArticleCategory)
const categoryFilters: ReadonlyArray<{ label: string; value: PostCategory | '' }> = [
  { label: '全部', value: '' },
  { label: '学习', value: '学习' },
  { label: '生活', value: '生活' },
  { label: '游戏', value: '游戏' },
  { label: '阅读', value: '阅读' },
  { label: '分享', value: '分享' },
]
const pageItems = computed(() => paginationItems(posts.page, posts.totalPages))

function normalizeCategoryQuery(value: unknown): PostCategory | '' {
  return typeof value === 'string' && categoryFilters.some((item) => item.value === value)
    ? (value as PostCategory)
    : ''
}

watch(
  [() => category.value.slug, () => route.query.q, () => route.query.category],
  ([, value, categoryValue]) => {
    if (route.name !== 'article-category') return
    posts.category = category.value
    posts.filterCategory = normalizeCategoryQuery(categoryValue)
    void posts.load(typeof value === 'string' ? value : '', 1)
  },
  { immediate: true },
)
watch(
  () => route.query.tag,
  (value) => {
    if (route.name !== 'article-category') return
    posts.activeTag = typeof value === 'string' ? value : ''
    void posts.load(posts.keyword, 1)
  },
  { immediate: true },
)
watch(
  () => posts.sort,
  () => {
    if (route.name === 'article-category') void posts.load(posts.keyword, 1)
  },
)
onBeforeUnmount(() => posts.cancel())
function retry() {
  void posts.load(posts.keyword, posts.page)
}
function goToPage(next: number) {
  if (posts.loading || next < 1 || next > posts.totalPages) return
  void posts.load(posts.keyword, next)
}
function clear() {
  void router.replace(categoryLink(category.value))
}
function selectCategory(value: PostCategory | '') {
  if (posts.filterCategory === value) return
  void router.replace({
    name: 'article-category',
    params: route.params,
    query: { ...route.query, category: value || undefined },
  })
}
</script>

<template>
  <div class="stack">
    <header class="glass-card story-panel category-header">
      <h1 class="page-heading">{{ category.title }}札记</h1>
      <div class="category-filters" role="group" aria-label="文章分类筛选">
        <button
          v-for="item in categoryFilters"
          :key="item.label"
          type="button"
          :class="{ active: posts.filterCategory === item.value }"
          :aria-pressed="posts.filterCategory === item.value"
          @click="selectCategory(item.value)"
        >
          {{ item.label }}
        </button>
      </div>
      <div class="category-search"><SearchInput :key="category.slug" /></div>
      <TagFilter />
      <div class="filter-tools">
        <label>
          排序
          <select v-model="posts.sort">
            <option value="latest">最新发布</option>
            <option value="oldest">最早发布</option>
          </select>
        </label>
      </div>
    </header>
    <section aria-labelledby="posts-heading" :aria-busy="posts.loading">
      <div class="feed-heading glass-card">
        <h2 id="posts-heading">{{ posts.keyword ? `「${posts.keyword}」的搜索结果` : '文章列表' }}</h2>
        <span>共 {{ posts.totalCount }} 篇</span>
      </div>
      <PostSkeleton v-if="posts.loading && !posts.posts.length" />
      <ContentState
        v-else-if="posts.error && !posts.posts.length"
        title="文章暂时无法加载"
        :description="posts.error"
        retry
        @retry="retry"
      />
      <ContentState
        v-else-if="!posts.visiblePosts.length"
        title="已加载的内容中没有匹配文章"
        description="可以试试其他关键词或标签。"
      >
        <button v-if="posts.keyword || posts.activeTag" class="soft-button" type="button" @click="clear">
          清除筛选
        </button>
      </ContentState>
      <div v-else class="post-masonry">
        <PostCard
          v-for="(post, index) in posts.visiblePosts"
          :key="post.id"
          :post="post"
          :index="index"
          compact
        />
      </div>
      <div v-if="posts.error && posts.posts.length" class="load-controls glass-card" role="alert">
        {{ posts.error }} <button class="soft-button" type="button" @click="retry">重试</button>
      </div>
      <nav v-if="posts.totalPages > 1" class="article-pager" aria-label="文章分页">
        <button
          v-if="posts.page > 1"
          type="button"
          class="pager-step"
          :disabled="posts.loading"
          @click="goToPage(posts.page - 1)"
        >
          上一页
        </button>
        <template v-for="(item, index) in pageItems" :key="`${item}-${index}`">
          <span v-if="item === 'ellipsis'" class="pager-ellipsis" aria-hidden="true">…</span>
          <button
            v-else
            type="button"
            class="pager-page"
            :class="{ active: item === posts.page }"
            :aria-current="item === posts.page ? 'page' : undefined"
            :disabled="posts.loading"
            @click="goToPage(item)"
          >
            {{ item }}
          </button>
        </template>
        <button
          type="button"
          class="pager-step"
          :disabled="posts.loading || posts.page >= posts.totalPages"
          @click="goToPage(posts.page + 1)"
        >
          下一页
        </button>
      </nav>
    </section>
  </div>
</template>

<style scoped>
.category-header h1 {
  margin: 12px 0 4px;
}
.category-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
}
.category-filters button {
  min-width: 62px;
  padding: 7px 14px;
  border: 1px solid var(--border);
  border-radius: 999px;
  color: var(--subtle);
  background: var(--surface-solid);
  font-size: 13px;
  transition:
    color 0.16s ease,
    border-color 0.16s ease,
    background 0.16s ease;
}
.category-filters button:hover {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 38%, var(--border));
  background: var(--accent-soft);
}
.category-filters button.active {
  color: var(--surface-solid);
  border-color: transparent;
  background: var(--accent);
  font-weight: 700;
}
.category-search {
  margin: 18px 0 13px;
  max-width: 480px;
}
.filter-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin-top: 12px;
}
.filter-tools label {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--muted);
  font-size: 13px;
}
.filter-tools select {
  padding: 7px 10px;
  border: 1px solid var(--border);
  border-radius: 9px;
  background: var(--surface-solid);
  color: var(--ink);
}
.feed-heading {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 14px;
  padding: 13px 18px;
  margin-bottom: 15px;
}
.feed-heading h2 {
  font-size: clamp(17px, 2.1vw, 22px);
  font-weight: 650;
  overflow-wrap: anywhere;
}
.feed-heading span {
  font-size: 13px;
  color: var(--muted);
  flex-shrink: 0;
}
.load-controls {
  margin: 15px auto 0;
  padding: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 12px;
}
.article-pager {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 24px;
}
.pager-page,
.pager-step {
  height: 34px;
  border: 1px solid var(--border);
  border-radius: 9px;
  color: var(--muted);
  background: var(--surface-solid);
  font-size: 13px;
}
.pager-page {
  min-width: 34px;
}
.pager-page.active {
  color: var(--surface-solid);
  border-color: transparent;
  background: var(--accent);
  font-weight: 700;
}
.pager-step {
  padding: 0 12px;
}
.pager-page:not(:disabled):hover,
.pager-step:not(:disabled):hover {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 38%, transparent);
}
.pager-page.active:not(:disabled):hover {
  color: var(--surface-solid);
  border-color: transparent;
}
.pager-page:disabled,
.pager-step:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}
.pager-ellipsis {
  display: inline-grid;
  place-items: center;
  width: 28px;
  height: 34px;
  color: var(--muted);
  font-size: 14px;
}
@media (max-width: 540px) {
  .feed-heading,
  .filter-tools {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
