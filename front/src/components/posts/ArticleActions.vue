<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { Bookmark, LogIn, ThumbsUp } from '@lucide/vue'
import { useRoute, useRouter } from 'vue-router'
import { commentApi, type ArticleInteraction } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{ articleId: string }>()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const notice = ref('')
const interaction = ref<ArticleInteraction>({
  loggedIn: false,
  liked: false,
  collected: false,
  likeCount: 0,
  collectCount: 0,
})

async function load() {
  error.value = ''
  try {
    interaction.value = await commentApi.interaction(props.articleId)
  } catch (cause) {
    error.value = errorMessage(cause)
  }
}

async function toggle(kind: 'like' | 'collect') {
  error.value = ''
  notice.value = ''
  if (!auth.isAuthenticated) {
    await router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  if (busy.value) return
  busy.value = true
  const active = kind === 'like' ? interaction.value.liked : interaction.value.collected
  try {
    const raw =
      kind === 'like'
        ? await commentApi.like(props.articleId, active ? 'unlike' : 'like')
        : await commentApi.collect(props.articleId, active ? 'uncollect' : 'collect')
    notice.value = backendMessage(raw, active ? '已取消。' : '操作成功。')
    await load()
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = false
  }
}

onMounted(() => {
  void load()
})
watch(() => props.articleId, load)
</script>

<template>
  <section class="article-actions glass-card" aria-label="文章互动">
    <div class="action-copy">
      <span class="eyebrow">KEEP THE STORY GROWING</span>
      <strong>喜欢这段文字吗？</strong>
      <small>点个赞，或把它收进自己的阅读清单。</small>
    </div>
    <div class="action-buttons">
      <button
        type="button"
        :class="{ active: interaction.liked }"
        :disabled="busy"
        :aria-pressed="interaction.liked"
        @click="toggle('like')"
      >
        <span><ThumbsUp :size="18" :fill="interaction.liked ? 'currentColor' : 'none'" /></span>
        <strong>{{ interaction.liked ? '已点赞' : '点赞' }}</strong>
        <small>{{ interaction.likeCount }}</small>
      </button>
      <button
        type="button"
        :class="{ active: interaction.collected }"
        :disabled="busy"
        :aria-pressed="interaction.collected"
        @click="toggle('collect')"
      >
        <span><Bookmark :size="18" :fill="interaction.collected ? 'currentColor' : 'none'" /></span>
        <strong>{{ interaction.collected ? '已收藏' : '收藏' }}</strong>
        <small>{{ interaction.collectCount }}</small>
      </button>
      <RouterLink
        v-if="!auth.isAuthenticated"
        class="login-action"
        :to="{ path: '/login', query: { redirect: route.fullPath } }"
      >
        <LogIn :size="14" />登录后互动
      </RouterLink>
    </div>
    <p v-if="error" class="action-message error" role="alert">{{ error }}</p>
    <p v-if="notice" class="action-message success" role="status">{{ notice }}</p>
  </section>
</template>

<style scoped>
.article-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 16px;
  padding: 18px 20px;
  margin-top: 25px;
  background:
    radial-gradient(
      circle at 92% 20%,
      color-mix(in srgb, var(--secondary) 16%, transparent),
      transparent 34%
    ),
    var(--surface);
}
.action-copy {
  display: grid;
  gap: 4px;
  min-width: 0;
}
.action-copy .eyebrow {
  font-size: 10px;
}
.action-copy strong {
  color: var(--ink);
  font: 700 17px/1.4 var(--font-display);
}
.action-copy small {
  color: var(--muted);
  font-size: 12px;
}
.action-buttons {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.action-buttons button {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 42px;
  padding: 6px 12px 6px 7px;
  border: 1px solid var(--border);
  border-radius: 999px;
  color: var(--muted);
  background: color-mix(in srgb, var(--surface-solid) 76%, transparent);
  transition:
    color 0.2s,
    background 0.2s,
    transform 0.2s;
}
.action-buttons button:hover {
  color: var(--accent);
  transform: translateY(-1px);
}
.action-buttons button.active {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 35%, transparent);
  background: var(--accent-soft);
}
.action-buttons button > span {
  display: grid;
  place-items: center;
  width: 29px;
  height: 29px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--accent) 10%, transparent);
}
.action-buttons button strong {
  font-size: 12px;
}
.action-buttons button small {
  color: inherit;
  font-size: 11px;
  opacity: 0.72;
}
.login-action {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--accent);
  font-size: 12px;
}
.action-message {
  width: 100%;
  margin: 0;
  padding: 7px 9px;
  border-radius: 8px;
  font-size: 12px;
}
.action-message.error {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 9%, transparent);
}
.action-message.success {
  color: var(--accent);
  background: var(--accent-soft);
}
@media (max-width: 650px) {
  .article-actions {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
