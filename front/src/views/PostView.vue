<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { ArrowLeft, CalendarDays, Leaf } from '@lucide/vue'
import { useRoute } from 'vue-router'
import ArticleBody from '@/components/posts/ArticleBody.vue'
import CommentPanel from '@/components/posts/CommentPanel.vue'
import ContentState from '@/components/common/ContentState.vue'
import type { PostDetail } from '@/types/blog'
import { repository } from '@/services/repository'
import { ApiError, errorMessage } from '@/services/http'
import { formatDate } from '@/utils/format'
import { site } from '@/config/site'
import { categoryLink } from '@/config/articles'
import { useReadingStore } from '@/stores/reading'
const route = useRoute()
const reading = useReadingStore()
const post = ref<PostDetail>()
const coverFailed = ref(false)
const loading = ref(false)
const error = ref('')
const notFound = ref(false)
const postSource = computed(() => (route.query.from === 'home' ? 'home' : 'articles'))
const backTarget = computed(() => (postSource.value === 'home' ? { name: 'home' } : categoryLink()))
const backLabel = computed(() => (postSource.value === 'home' ? '返回首页' : '返回文章列表'))
let controller: AbortController | undefined
let version = 0
async function load() {
  controller?.abort()
  controller = new AbortController()
  const current = ++version
  loading.value = true
  error.value = ''
  post.value = undefined
  notFound.value = false
  reading.clearArticle()
  try {
    const result = await repository.getPost(String(route.params.id), controller.signal)
    if (current !== version) return
    post.value = result
    coverFailed.value = false
    reading.setArticle(result.title, result.content, result.publisherId, result.tags)
    document.title = result.title + ' · Noviterra'
  } catch (cause) {
    if (current === version && !controller.signal.aborted) {
      error.value = errorMessage(cause)
      notFound.value = cause instanceof ApiError && cause.status === 404
    }
  } finally {
    if (current === version) loading.value = false
  }
}
watch(
  () => route.params.id,
  () => {
    void load()
  },
  { immediate: true },
)
onUnmounted(() => {
  version++
  controller?.abort()
  reading.clearArticle()
})
</script>
<template>
  <div>
    <RouterLink :to="backTarget" class="back-link soft-button"
      ><ArrowLeft :size="14" /> {{ backLabel }}</RouterLink
    >
    <div v-if="loading" class="article-loading glass-card" role="status">
      <Leaf :size="28" class="animate-pulse" />
      <p>正在翻开这页故事…</p>
    </div>
    <ContentState
      v-else-if="error"
      :title="notFound ? '这篇故事，暂时找不到了' : '故事还在路上'"
      :description="error"
      :retry="!notFound"
      @retry="load"
      ><RouterLink v-if="notFound" to="/" class="soft-button">回到首页</RouterLink></ContentState
    >
    <article v-else-if="post" class="reading-card glass-card">
      <figure class="reading-cover">
        <img
          :src="!coverFailed && post.cover ? post.cover : '/images/quiet-lake.svg'"
          :alt="post.cover && !coverFailed ? `${post.title} 封面` : ''"
          width="1200"
          height="625"
          decoding="async"
          @error="coverFailed = true"
        />
      </figure>
      <div class="reading-tags">
        <span v-for="tag in post.tags" :key="tag"># {{ tag }}</span
        ><span v-if="site.dataSource === 'demo'">演示文章</span>
      </div>
      <h1 class="page-heading">{{ post.title }}</h1>
      <div class="reading-meta">
        <CalendarDays :size="13" /><time>{{ formatDate(post.publishedAt) }}</time
        ><span v-if="post.updatedAt > post.publishedAt">· 更新于 {{ formatDate(post.updatedAt) }}</span>
        <span v-if="post.publisherId">
          · 作者
          <RouterLink class="author-name" :to="{ name: 'author', params: { id: post.publisherId } }">{{
            reading.author?.username || post.publisherId
          }}</RouterLink>
        </span>
        <span v-if="post.status === 1">· 已发布</span>
      </div>
      <p class="reading-intro highlight-block">{{ post.excerpt }}</p>
      <ArticleBody :content="post.content" :demo="site.dataSource === 'demo'" />
      <div class="reading-end">
        <Leaf :size="18" />
        <p>感谢读到这里，愿你也有温柔的一天。</p>
        <RouterLink :to="categoryLink()" class="soft-button"
          ><ArrowLeft :size="14" /> 浏览学习札记</RouterLink
        >
      </div>
    </article>
    <!-- 评论区独立成板 与正文之间只留一块卡片间距 避免和正文混在一起 -->
    <CommentPanel
      v-if="post && site.dataSource !== 'demo'"
      class="post-comments"
      :article-id="post.id"
      :show-interaction="false"
      @count="reading.setCommentCount"
    />
  </div>
</template>
<style scoped>
.back-link {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 14px;
  margin-bottom: 20px;
}
.reading-card {
  padding: 33px 36px;
}
.reading-cover {
  margin: -33px -36px 28px;
  overflow: hidden;
  border-radius: calc(var(--radius) - 1px) calc(var(--radius) - 1px) 0 0;
  border-bottom: 1px solid var(--border);
  background: color-mix(in srgb, var(--accent-soft) 42%, var(--surface-solid));
}
.reading-cover img {
  display: block;
  width: 100%;
  height: auto;
  aspect-ratio: 1.92;
  object-fit: cover;
}
/* 用兄弟选择器压过组件自带的 margin-top 与文章列表中两张卡片的间隔保持同一量级 */
.reading-card + .post-comments {
  margin-top: 14px;
}
.reading-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  color: var(--accent);
  font-size: 12px;
}
.reading-card h1 {
  margin: 16px 0;
  overflow-wrap: anywhere;
}
.reading-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12px;
  color: var(--muted);
}
.reading-intro {
  /* 背景交给全局 .highlight-block 与正文文本框共用同一套配色 */
  font-size: 15px;
  line-height: 1.9;
  padding: 18px 20px;
  margin-block: 27px;
}
.author-name {
  color: var(--accent);
  font-weight: 600;
}
.reading-end {
  text-align: center;
  padding: 28px 0 7px;
  margin-top: 35px;
  border-top: 1px dashed var(--border);
}
.reading-end > svg {
  margin: auto;
  color: var(--accent);
}
.reading-end p {
  color: var(--muted);
  font-size: 13px;
  margin-block: 12px 20px;
}
.article-loading {
  min-height: 450px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 20px;
  color: var(--muted);
  font-size: 14px;
}
@media (max-width: 639px) {
  .reading-card {
    padding: 26px 21px;
  }
  .reading-cover {
    margin: -26px -21px 22px;
  }
  .reading-card h1 {
    font-size: 24px;
  }
  .reading-intro {
    padding: 15px;
  }
}
</style>
