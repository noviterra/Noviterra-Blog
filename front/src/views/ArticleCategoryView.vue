<script setup lang="ts">
import { computed, onBeforeUnmount, watch } from 'vue'
import { ArrowDown, BookOpen, LoaderCircle } from '@lucide/vue'
import { useRoute, useRouter } from 'vue-router'
import { categoryLink, defaultArticleCategory, findCategory } from '@/config/articles'
import SearchInput from '@/components/common/SearchInput.vue'
import TagFilter from '@/components/posts/TagFilter.vue'
import PostCard from '@/components/posts/PostCard.vue'
import PostSkeleton from '@/components/posts/PostSkeleton.vue'
import ContentState from '@/components/common/ContentState.vue'
import { usePostsStore } from '@/stores/posts'

const posts = usePostsStore()
const route = useRoute()
const router = useRouter()
const category = computed(() => findCategory(route.params.category) ?? defaultArticleCategory)
watch(
  [() => category.value.slug, () => route.query.q],
  ([, value]) => {
    if (route.name !== 'article-category') return
    posts.category = category.value
    void posts.load(typeof value === 'string' ? value : '')
  },
  { immediate: true },
)
watch(
  () => route.query.tag,
  (value) => {
    if (route.name === 'article-category') posts.activeTag = typeof value === 'string' ? value : ''
  },
  { immediate: true },
)
onBeforeUnmount(() => posts.cancel())
function retry() {
  void posts.load(posts.keyword, posts.page === 0)
}
function loadMore() {
  void posts.load(posts.keyword, false)
}
function clear() {
  void router.replace(categoryLink(category.value))
}
</script>

<template>
  <div class="stack">
    <header class="glass-card story-panel category-header">
      <span class="eyebrow"><BookOpen :size="16" /> THE READING ROOM / 文章</span>
      <h1 class="page-heading">{{ category.title }}札记</h1>
      <p>{{ category.description }}</p>
      <div class="category-search"><SearchInput :key="category.slug" /></div>
      <TagFilter />
      <p class="filter-note">关键词使用现有文章搜索；分类和标签仅筛选已加载的内容。</p>
    </header>
    <section aria-labelledby="posts-heading" :aria-busy="posts.loading">
      <div class="feed-heading glass-card">
        <h2 id="posts-heading">{{ posts.keyword ? `「${posts.keyword}」的搜索结果` : '文章列表' }}</h2>
        <span>{{ posts.visiblePosts.length }} 篇符合条件</span>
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
        :description="
          posts.hasMore ? '加载更多后会继续筛选，也可以试试其他关键词或标签。' : '可以试试其他关键词或标签。'
        "
      >
        <button v-if="posts.keyword || posts.activeTag" class="soft-button" type="button" @click="clear">
          清除筛选
        </button>
      </ContentState>
      <div v-else class="post-masonry">
        <PostCard v-for="(post, index) in posts.visiblePosts" :key="post.id" :post="post" :index="index" />
      </div>
      <div v-if="posts.error && posts.posts.length" class="load-controls glass-card" role="alert">
        {{ posts.error }} <button class="soft-button" type="button" @click="retry">重试</button>
      </div>
      <div v-else-if="posts.hasMore" class="load-controls">
        <button class="soft-button" type="button" :disabled="posts.loading" @click="loadMore">
          <LoaderCircle v-if="posts.loading" class="animate-spin" /><ArrowDown v-else />
          {{ posts.loading ? '正在加载…' : '加载更多文章' }}
        </button>
      </div>
    </section>
  </div>
</template>

<style scoped>
.category-header > .eyebrow {
  display: flex;
  align-items: center;
  gap: 8px;
}
.category-header h1 {
  margin: 12px 0 4px;
}
.category-header > p {
  margin: 0;
}
.category-search {
  margin: 23px 0 13px;
  max-width: 480px;
}
.category-header .filter-note {
  color: var(--muted);
  font-size: 13px;
  margin-top: 10px;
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
</style>
