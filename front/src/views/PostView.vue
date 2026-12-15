<script setup lang="ts">
import { onUnmounted, ref, watch } from 'vue'
import { ArrowLeft, CalendarDays, Leaf } from '@lucide/vue'
import { useRoute } from 'vue-router'
import ArticleBody from '@/components/posts/ArticleBody.vue'
import ArticleActions from '@/components/posts/ArticleActions.vue'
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
const loading = ref(false)
const error = ref('')
const notFound = ref(false)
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
    reading.setArticle(result.title, result.content, result.publisherId || '')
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
    <RouterLink to="/" class="back-link soft-button"><ArrowLeft :size="14" /> 返回首页</RouterLink>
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
      <p class="reading-intro">{{ post.excerpt }}</p>
      <ArticleBody :content="post.content" :demo="site.dataSource === 'demo'" />
      <ArticleActions v-if="site.dataSource !== 'demo'" :article-id="post.id" />
      <CommentPanel v-if="site.dataSource !== 'demo'" :article-id="post.id" :show-interaction="false" />
      <div class="reading-end">
        <Leaf :size="18" />
        <p>感谢读到这里，愿你也有温柔的一天。</p>
        <RouterLink :to="categoryLink()" class="soft-button"
          ><ArrowLeft :size="14" /> 浏览学习札记</RouterLink
        >
      </div>
    </article>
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
  font-size: 15px;
  /* 简介用淡蓝高亮块 与正文的白底区分开 */
  color: color-mix(in srgb, var(--accent) 55%, var(--ink));
  line-height: 1.9;
  padding: 18px 20px;
  margin-block: 27px;
  background: linear-gradient(
    120deg,
    color-mix(in srgb, var(--accent) 15%, transparent),
    color-mix(in srgb, var(--secondary) 12%, transparent)
  );
  border: 1px solid color-mix(in srgb, var(--accent) 22%, transparent);
  border-left: 3px solid var(--accent);
  border-radius: 12px;
}
.author-name {
  color: var(--accent);
  font-weight: 600;
}
.reading-card :deep(.article-actions) {
  margin-top: 30px;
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
  .reading-card h1 {
    font-size: 24px;
  }
  .reading-intro {
    padding: 15px;
  }
}
</style>
