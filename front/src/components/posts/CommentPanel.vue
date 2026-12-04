<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { MessageCircle, Send, ThumbsUp } from '@lucide/vue'
import { commentApi, type CommentItem } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'
import { formatDate } from '@/utils/format'

const props = defineProps<{ articleId: string }>()
const auth = useAuthStore()
const comments = ref<CommentItem[]>([])
const repliesById = ref<Record<string, CommentItem[]>>({})
const expanded = ref<Record<string, boolean>>({})
const content = ref('')
const parentId = ref('0')
const loading = ref(false)
const submitting = ref(false)
const interactionBusy = ref(false)
const error = ref('')
const notice = ref('')
const remaining = computed(() => 200 - content.value.length)

async function load() {
  loading.value = true
  error.value = ''
  try {
    comments.value = await commentApi.top(props.articleId)
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    loading.value = false
  }
}
async function toggleReplies(comment: CommentItem) {
  const next = !expanded.value[comment.id]
  expanded.value = { ...expanded.value, [comment.id]: next }
  if (next && !repliesById.value[comment.id]) {
    try {
      repliesById.value = { ...repliesById.value, [comment.id]: await commentApi.replies(comment.id) }
    } catch (cause) {
      error.value = errorMessage(cause)
    }
  }
}
function replyTo(comment: CommentItem) {
  parentId.value = comment.id
  document.getElementById('article-comment-input')?.focus()
}
async function submit() {
  error.value = ''
  notice.value = ''
  if (!auth.isAuthenticated || !auth.user) {
    error.value = '请登录后再发表评论。'
    return
  }
  if (auth.user.id.length < 6 || auth.user.id.length > 10) {
    error.value = '当前账号 ID 与评论 DTO 要求的 6–10 位 speaker_id 不兼容，请联系站点维护者。'
    return
  }
  const text = content.value.trim()
  if (!text || text.length > 200) {
    error.value = '评论正文需要为 1 到 200 个字符。'
    return
  }
  submitting.value = true
  try {
    const raw = await commentApi.create(props.articleId, parentId.value, auth.user.id, text)
    notice.value = backendMessage(raw, '评论请求已提交。')
    content.value = ''
    parentId.value = '0'
    await load()
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    submitting.value = false
  }
}
async function interaction(action: 'like' | 'unlike' | 'collect' | 'uncollect') {
  error.value = ''
  notice.value = ''
  if (!auth.isAuthenticated) {
    error.value = '请登录后再操作。'
    return
  }
  interactionBusy.value = true
  try {
    const raw =
      action === 'like' || action === 'unlike'
        ? await commentApi.like(props.articleId, action)
        : await commentApi.collect(props.articleId, action)
    const labels = {
      like: '点赞请求已提交。',
      unlike: '取消点赞请求已提交。',
      collect: '收藏请求已提交。',
      uncollect: '取消收藏请求已提交。',
    }
    notice.value = backendMessage(raw, labels[action])
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    interactionBusy.value = false
  }
}
onMounted(() => {
  void load()
})
</script>

<template>
  <section class="comment-panel glass-card" aria-labelledby="comments-title" :aria-busy="loading">
    <header class="comment-heading">
      <div>
        <span class="eyebrow">A CONVERSATION</span>
        <h2 id="comments-title"><MessageCircle :size="19" /> 留言与互动</h2>
      </div>
      <span v-if="!loading">{{ comments.length }} 条顶层评论</span>
    </header>
    <div class="interaction-bar" aria-label="文章互动">
      <button :disabled="interactionBusy || !auth.isAuthenticated" @click="interaction('like')">
        <ThumbsUp :size="15" />点赞
      </button>
      <button :disabled="interactionBusy || !auth.isAuthenticated" @click="interaction('unlike')">
        取消点赞
      </button>
      <button :disabled="interactionBusy || !auth.isAuthenticated" @click="interaction('collect')">
        收藏
      </button>
      <button :disabled="interactionBusy || !auth.isAuthenticated" @click="interaction('uncollect')">
        取消收藏
      </button>
      <span v-if="!auth.isAuthenticated">登录后可用</span>
    </div>
    <p v-if="error" class="comment-message error" role="alert">{{ error }}</p>
    <p v-if="notice" class="comment-message success" role="status">{{ notice }}</p>
    <div v-if="loading" class="comment-empty">正在读取留言…</div>
    <div v-else-if="!comments.length" class="comment-empty">还没有留言，欢迎开启这段对话。</div>
    <ul v-else class="comment-list">
      <li v-for="comment in comments" :key="comment.id" class="comment-item">
        <div class="comment-author">
          <img :src="comment.avatar || '/images/avatar.svg'" alt="" width="38" height="38" />
          <div>
            <strong>{{ comment.name }}</strong><time>{{ formatDate(comment.publishedAt) }}</time>
          </div>
        </div>
        <p class="comment-content">{{ comment.content }}</p>
        <div class="comment-actions">
          <button type="button" @click="replyTo(comment)">回复</button
          ><button v-if="comment.replyCount" type="button" @click="toggleReplies(comment)">
            {{ expanded[comment.id] ? '收起' : `查看 ${comment.replyCount} 条回复` }}
          </button>
        </div>
        <ul v-if="expanded[comment.id]" class="reply-list">
          <li v-for="reply in repliesById[comment.id] || []" :key="reply.id">
            <strong>{{ reply.name }}</strong>
            <p>{{ reply.content }}</p>
            <time>{{ formatDate(reply.publishedAt) }}</time>
          </li>
        </ul>
      </li>
    </ul>
    <form class="comment-form" @submit.prevent="submit">
      <h3>
        {{ parentId === '0' ? '写下留言' : '回复这条留言' }}
        <button v-if="parentId !== '0'" type="button" @click="parentId = '0'">取消回复</button>
      </h3>
      <textarea
        id="article-comment-input"
        v-model="content"
        maxlength="200"
        rows="4"
        :placeholder="auth.user ? '友善交流，最多 200 个字。' : '请先登录后留言。'"
        :disabled="!auth.isAuthenticated"
      />
      <div>
        <small>{{ remaining }} 字可写</small
        ><button class="soft-button" type="submit" :disabled="submitting || !auth.isAuthenticated">
          <Send :size="14" />{{ submitting ? '发送中…' : '发送留言' }}
        </button>
      </div>
    </form>
  </section>
</template>

<style scoped>
.comment-panel {
  padding: clamp(19px, 3vw, 28px);
  margin-top: 22px;
}
.comment-heading {
  display: flex;
  justify-content: space-between;
  align-items: end;
  gap: 12px;
}
.comment-heading h2 {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 7px 0 0;
  font: 700 23px/1.3 var(--font-display);
}
.comment-heading > span,
.comment-empty {
  color: var(--muted);
  font-size: 13px;
}
.interaction-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  padding: 16px 0;
  margin-top: 13px;
  border-bottom: 1px solid var(--border);
}
.interaction-bar button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 9px;
  color: var(--accent);
  font-size: 13px;
}
.interaction-bar button:disabled {
  opacity: 0.55;
}
.interaction-bar > span {
  align-self: center;
  margin-left: auto;
  color: var(--muted);
  font-size: 12px;
}
.comment-empty {
  padding: 24px 0;
  text-align: center;
}
.comment-list,
.reply-list {
  display: grid;
  gap: 12px;
  padding: 15px 0;
  list-style: none;
}
.comment-item {
  padding-bottom: 14px;
  border-bottom: 1px dashed var(--border);
}
.comment-author {
  display: flex;
  align-items: center;
  gap: 10px;
}
.comment-author img {
  border-radius: 50%;
  object-fit: cover;
  background: var(--accent-soft);
}
.comment-author > div {
  display: grid;
  gap: 3px;
}
.comment-author time,
.reply-list time {
  color: var(--muted);
  font-size: 11px;
}
.comment-content {
  margin: 10px 0;
  white-space: pre-wrap;
  line-height: 1.8;
  overflow-wrap: anywhere;
}
.comment-actions {
  display: flex;
  gap: 14px;
}
.comment-actions button {
  color: var(--accent);
  font-size: 12px;
}
.reply-list {
  margin: 12px 0 0 18px;
  padding: 12px;
  border-left: 2px solid var(--border);
  background: color-mix(in srgb, var(--surface-solid) 60%, transparent);
  border-radius: 0 10px 10px 0;
}
.reply-list p {
  margin: 6px 0;
}
.comment-form {
  border-top: 1px solid var(--border);
  padding-top: 16px;
}
.comment-form h3 {
  display: flex;
  justify-content: space-between;
  font-size: 16px;
}
.comment-form h3 button {
  color: var(--accent);
  font-size: 12px;
}
.comment-form textarea {
  width: 100%;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: var(--surface-solid);
  color: var(--ink);
  resize: vertical;
  line-height: 1.8;
}
.comment-form > div {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  margin-top: 8px;
}
.comment-form small {
  color: var(--muted);
}
.comment-form .soft-button {
  padding: 8px 12px;
}
.comment-message {
  padding: 9px 11px;
  border-radius: 9px;
  font-size: 13px;
}
.error {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 9%, transparent);
}
.success {
  color: var(--accent);
  background: var(--accent-soft);
}
</style>
