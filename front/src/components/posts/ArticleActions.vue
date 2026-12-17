<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { Bookmark, Eye, MessageCircle, ThumbsUp } from '@lucide/vue'
import { useRoute, useRouter } from 'vue-router'
import { commentApi, type ArticleInteraction } from '@/services/api'
import { errorMessage } from '@/services/http'
import { backendMessage } from '@/services/backend'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useReadingStore } from '@/stores/reading'

/** 文章页右侧的竖排互动图标 固定在目录下方 */
const props = defineProps<{ articleId: string }>()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const reading = useReadingStore()
const toast = useToastStore()
const busy = ref(false)
const interaction = ref<ArticleInteraction>({
  loggedIn: false,
  liked: false,
  collected: false,
  likeCount: 0,
  collectCount: 0,
  viewCount: 0,
})

async function load() {
  try {
    interaction.value = await commentApi.interaction(props.articleId)
  } catch (cause) {
    toast.fail(errorMessage(cause))
  }
}

async function toggle(kind: 'like' | 'collect') {
  if (!auth.isAuthenticated) {
    await router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  if (busy.value) return
  busy.value = true
  const active = kind === 'like' ? interaction.value.liked : interaction.value.collected
  try {
    // 点赞与收藏是两个不同的接口 别再共用同一次调用
    const raw =
      kind === 'like'
        ? await commentApi.like(props.articleId, active ? 'unlike' : 'like')
        : await commentApi.collect(props.articleId, active ? 'uncollect' : 'collect')
    await load()
    const fallback = active
      ? kind === 'like'
        ? '已取消点赞！'
        : '已取消收藏！'
      : kind === 'like'
        ? '点赞成功！'
        : '收藏成功！'
    toast.success(backendMessage(raw, fallback))
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    busy.value = false
  }
}

function jumpToComments() {
  const target = document.getElementById('comments-title')
  if (!target) return
  target.scrollIntoView({
    behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
    block: 'start',
  })
}

onMounted(() => {
  void load()
})
watch(() => props.articleId, load)
</script>

<template>
  <section class="action-rail glass-card" aria-label="文章互动">
    <div class="action-item">
      <button type="button" class="action-dot" title="查看评论" @click="jumpToComments">
        <MessageCircle :size="18" />
      </button>
      <span class="action-label"
        >评论 <b>{{ reading.commentCount }}</b></span
      >
    </div>
    <div class="action-item">
      <button
        type="button"
        class="action-dot"
        :class="{ active: interaction.liked }"
        :disabled="busy"
        :aria-pressed="interaction.liked"
        :title="interaction.liked ? '已经点赞 点击取消' : auth.isAuthenticated ? '点赞' : '登录后点赞'"
        @click="toggle('like')"
      >
        <ThumbsUp :size="18" :fill="interaction.liked ? 'currentColor' : 'none'" />
      </button>
      <span class="action-label" :class="{ active: interaction.liked }">
        {{ interaction.liked ? '已赞' : '点赞' }} <b>{{ interaction.likeCount }}</b>
      </span>
    </div>
    <div class="action-item">
      <button
        type="button"
        class="action-dot"
        :class="{ active: interaction.collected }"
        :disabled="busy"
        :aria-pressed="interaction.collected"
        :title="interaction.collected ? '已经收藏 点击取消' : auth.isAuthenticated ? '收藏' : '登录后收藏'"
        @click="toggle('collect')"
      >
        <Bookmark :size="18" :fill="interaction.collected ? 'currentColor' : 'none'" />
      </button>
      <span class="action-label" :class="{ active: interaction.collected }">
        {{ interaction.collected ? '已藏' : '收藏' }} <b>{{ interaction.collectCount }}</b>
      </span>
    </div>
    <div class="action-item">
      <span class="action-dot view-dot" title="文章浏览量" aria-label="文章浏览量">
        <Eye :size="18" />
      </span>
      <span class="action-label"
        >浏览 <b>{{ interaction.viewCount }}</b></span
      >
    </div>
  </section>
</template>

<style scoped>
.action-rail {
  display: flex;
  align-items: flex-start;
  justify-content: space-around;
  gap: 8px;
  padding: 15px 12px;
}
.action-item {
  display: grid;
  justify-items: center;
  gap: 6px;
  min-width: 0;
}
.action-dot {
  display: grid;
  place-items: center;
  width: 42px;
  height: 42px;
  border: 1px solid color-mix(in srgb, var(--accent) 20%, var(--border));
  border-radius: 50%;
  color: var(--accent);
  background: color-mix(in srgb, var(--surface-solid) 82%, transparent);
  transition:
    transform 0.18s ease,
    color 0.18s ease,
    border-color 0.18s ease,
    background 0.18s ease;
}
.action-dot:hover {
  transform: translateY(-2px);
  border-color: color-mix(in srgb, var(--accent) 45%, transparent);
  background: var(--accent-soft);
}
.view-dot:hover {
  transform: none;
  border-color: color-mix(in srgb, var(--accent) 20%, var(--border));
  background: color-mix(in srgb, var(--surface-solid) 82%, transparent);
}
.action-dot.active {
  color: #e2445f;
  border-color: color-mix(in srgb, #e2445f 45%, transparent);
  background: color-mix(in srgb, #e2445f 12%, transparent);
}
.action-label {
  display: inline-flex;
  align-items: baseline;
  gap: 3px;
  color: var(--muted);
  font-size: 11px;
  white-space: nowrap;
}
.action-label b {
  color: var(--subtle);
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.action-label.active,
.action-label.active b {
  color: #e2445f;
}
:root.dark .action-dot.active {
  color: #ff8095;
  border-color: color-mix(in srgb, #ff8095 45%, transparent);
}
:root.dark .action-label.active,
:root.dark .action-label.active b {
  color: #ff8095;
}
</style>
