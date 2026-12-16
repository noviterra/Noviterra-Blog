<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Bookmark, ChevronDown, Heart, MessageCircle, Send, ThumbsUp } from '@lucide/vue'
import CommentNode from '@/components/posts/CommentNode.vue'
import { commentApi, type ArticleInteraction, type CommentItem } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'
import { buildCommentForest } from '@/utils/comments'
import { formatDate } from '@/utils/format'

const props = defineProps<{
  articleId?: string
  address?: string
  showInteraction?: boolean
  title?: string
}>()
const emit = defineEmits<{ count: [value: number] }>()
const auth = useAuthStore()
const comments = ref<CommentItem[]>([])
const repliesById = ref<Record<string, CommentItem[]>>({})
const expanded = ref<Record<string, boolean>>({})
const replyLoading = ref<Record<string, boolean>>({})
const content = ref('')
const parentId = ref('0')
const parentName = ref('')
const loading = ref(false)
const submitting = ref(false)
const interactionBusy = ref(false)
const error = ref('')
const notice = ref('')
const interaction = ref<ArticleInteraction>({
  loggedIn: false,
  liked: false,
  collected: false,
  likeCount: 0,
  collectCount: 0,
})
const remaining = computed(() => 200 - content.value.length)
const commentAddress = computed(() => props.address || props.articleId || '')
const withInteraction = computed(() => props.showInteraction !== false && Boolean(props.articleId))
const totalReplies = computed(() =>
  comments.value.reduce((total, comment) => total + (comment.replyCount ?? 0), 0),
)
/** 顶层评论与其回复分开返回 对外只给合并后的总条数 */
const commentTotal = computed(() => comments.value.length + totalReplies.value)
watch(commentTotal, (value) => emit('count', value), { immediate: true })

function buildChildren(root: CommentItem): CommentItem[] {
  return buildCommentForest(root.id, repliesById.value[root.id] ?? [])
}

async function loadInteraction() {
  if (!withInteraction.value) return
  try {
    interaction.value = await commentApi.interaction(String(props.articleId))
  } catch (cause) {
    error.value = errorMessage(cause)
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const top = await commentApi.top(commentAddress.value)
    await loadInteraction()
    comments.value = top
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    loading.value = false
  }
}

async function toggleReplies(comment: CommentItem) {
  const next = !expanded.value[comment.id]
  expanded.value = { ...expanded.value, [comment.id]: next }
  if (!next || repliesById.value[comment.id]) return
  replyLoading.value = { ...replyLoading.value, [comment.id]: true }
  try {
    repliesById.value = {
      ...repliesById.value,
      [comment.id]: await commentApi.replies(comment.id),
    }
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    replyLoading.value = { ...replyLoading.value, [comment.id]: false }
  }
}

function replyTo(comment: CommentItem) {
  parentId.value = comment.id
  parentName.value = comment.name
  document.getElementById('article-comment-input')?.focus()
}

function cancelReply() {
  parentId.value = '0'
  parentName.value = ''
}

async function submit() {
  error.value = ''
  notice.value = ''
  if (!auth.isAuthenticated || !auth.user) {
    error.value = '请登录后再发表评论。'
    return
  }
  const text = content.value.trim()
  if (!text || text.length > 200) {
    error.value = '评论正文需要为 1 到 200 个字符。'
    return
  }
  submitting.value = true
  try {
    const raw = props.address
      ? await commentApi.createSite(commentAddress.value, parentId.value, auth.user.id, text)
      : await commentApi.create(String(props.articleId), parentId.value, auth.user.id, text)
    notice.value = backendMessage(raw, parentId.value === '0' ? '评论已发布。' : '回复已发布。')
    content.value = ''
    cancelReply()
    repliesById.value = {}
    expanded.value = {}
    await load()
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    submitting.value = false
  }
}

async function toggleInteraction(kind: 'like' | 'collect') {
  error.value = ''
  notice.value = ''
  if (!auth.isAuthenticated) {
    error.value = '请登录后再点赞或收藏。'
    return
  }
  interactionBusy.value = true
  try {
    const active = kind === 'like' ? interaction.value.liked : interaction.value.collected
    const raw =
      kind === 'like'
        ? await commentApi.like(String(props.articleId), active ? 'unlike' : 'like')
        : await commentApi.collect(String(props.articleId), active ? 'uncollect' : 'collect')
    notice.value = backendMessage(raw, active ? '已取消。' : '操作成功。')
    await loadInteraction()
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
        <h2 id="comments-title"><MessageCircle :size="20" /> {{ title || '交流角落' }}</h2>
      </div>
      <span>共 {{ comments.length + totalReplies }} 条评论</span>
    </header>

    <div v-if="withInteraction" class="interaction-bar" aria-label="文章互动">
      <button
        type="button"
        :class="{ active: interaction.liked }"
        :disabled="interactionBusy"
        :aria-pressed="interaction.liked"
        @click="toggleInteraction('like')"
      >
        <span class="reaction-icon"
          ><ThumbsUp :size="17" :fill="interaction.liked ? 'currentColor' : 'none'"
        /></span>
        <strong>{{ interaction.liked ? '已点赞' : '点赞' }}</strong>
        <small>{{ interaction.likeCount }}</small>
      </button>
      <button
        type="button"
        :class="{ active: interaction.collected }"
        :disabled="interactionBusy"
        :aria-pressed="interaction.collected"
        @click="toggleInteraction('collect')"
      >
        <span class="reaction-icon"
          ><Bookmark :size="17" :fill="interaction.collected ? 'currentColor' : 'none'"
        /></span>
        <strong>{{ interaction.collected ? '已收藏' : '收藏' }}</strong>
        <small>{{ interaction.collectCount }}</small>
      </button>
      <span v-if="!interaction.loggedIn" class="login-hint">
        <Heart :size="12" /> 登录后可以点赞、收藏和回复
      </span>
    </div>

    <p v-if="error" class="comment-message error" role="alert">{{ error }}</p>
    <p v-if="notice" class="comment-message success" role="status">{{ notice }}</p>

    <div v-if="loading" class="comment-empty">正在读取讨论…</div>
    <div v-else-if="!comments.length" class="comment-empty">还没有评论，来开启第一段对话吧。</div>
    <ul v-else class="comment-list">
      <li v-for="comment in comments" :key="comment.id" class="comment-root">
        <div class="root-card">
          <div class="comment-author">
            <img :src="comment.avatar || '/images/avatar.svg'" alt="" width="42" height="42" />
            <div>
              <strong>{{ comment.name }}</strong>
              <time>{{ formatDate(comment.publishedAt) }}</time>
            </div>
          </div>
          <p class="comment-content">{{ comment.content }}</p>
          <div class="comment-actions">
            <button type="button" @click="replyTo(comment)">回复</button>
            <button v-if="comment.replyCount" type="button" @click="toggleReplies(comment)">
              {{ expanded[comment.id] ? '收起回复' : `展开 ${comment.replyCount} 条回复` }}
              <ChevronDown :size="11" :class="{ rotated: expanded[comment.id] }" />
            </button>
          </div>
        </div>
        <div v-if="expanded[comment.id]" class="root-replies">
          <p v-if="replyLoading[comment.id]" class="reply-loading">正在展开整棵评论树…</p>
          <CommentNode
            v-for="child in buildChildren(comment)"
            :key="child.id"
            :comment="child"
            :depth="1"
            @reply="replyTo"
          />
        </div>
      </li>
    </ul>

    <form class="comment-form" @submit.prevent="submit">
      <div class="composer-title">
        <div>
          <strong>{{ parentId === '0' ? '写下你的想法' : `回复 ${parentName}` }}</strong>
          <small>友善交流，每人可以多次评论和回复。</small>
        </div>
        <button v-if="parentId !== '0'" type="button" @click="cancelReply">取消回复</button>
      </div>
      <textarea
        id="article-comment-input"
        v-model="content"
        maxlength="200"
        rows="4"
        :placeholder="auth.user ? '说点什么吧…' : '请先登录后留言。'"
        :disabled="!auth.isAuthenticated"
      />
      <div class="composer-footer">
        <small>{{ remaining }} 字可写</small>
        <button class="soft-button" type="submit" :disabled="submitting || !auth.isAuthenticated">
          <Send :size="14" />{{ submitting ? '发送中…' : '发布评论' }}
        </button>
      </div>
    </form>
  </section>
</template>

<style scoped>
.comment-panel {
  padding: clamp(20px, 3vw, 30px);
  margin-top: 24px;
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
  margin: 6px 0 0;
  font: 700 24px/1.3 var(--font-display);
}
.comment-heading > span,
.comment-empty {
  color: var(--muted);
  font-size: 13px;
}
.interaction-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  padding: 17px 0;
  margin-top: 15px;
  border-block: 1px solid var(--border);
}
.interaction-bar button {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 42px;
  padding: 7px 13px 7px 8px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: color-mix(in srgb, var(--surface-solid) 72%, transparent);
  color: var(--muted);
  transition:
    transform 0.2s,
    color 0.2s,
    background 0.2s;
}
.interaction-bar button:hover {
  transform: translateY(-1px);
}
.interaction-bar button.active {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 32%, transparent);
  background: var(--accent-soft);
}
.reaction-icon {
  display: grid;
  place-items: center;
  width: 29px;
  height: 29px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--accent) 10%, transparent);
}
.interaction-bar button.active .reaction-icon {
  animation: reaction-pop 0.32s ease;
}
.interaction-bar strong {
  font-size: 13px;
}
.interaction-bar small {
  min-width: 1ch;
  color: inherit;
  font-size: 12px;
  opacity: 0.72;
}
.login-hint {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-left: auto;
  color: var(--muted);
  font-size: 12px;
}
.comment-list,
.root-replies {
  display: grid;
  gap: 13px;
  padding: 18px 0;
  list-style: none;
}
.comment-root {
  display: grid;
  gap: 10px;
}
.root-card {
  padding: 17px 18px;
  border: 1px solid color-mix(in srgb, var(--border) 75%, transparent);
  border-radius: 18px;
  background: color-mix(in srgb, var(--surface-solid) 82%, transparent);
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
  gap: 2px;
}
.comment-author time {
  color: var(--muted);
  font-size: 12px;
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
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--muted);
  font-size: 12px;
}
.comment-actions button:hover {
  color: var(--accent);
}
.comment-actions svg {
  transition: transform 0.2s ease;
}
.comment-actions svg.rotated {
  transform: rotate(180deg);
}
.root-replies {
  margin-left: 20px;
  padding: 0 0 0 18px;
  border-left: 1px solid color-mix(in srgb, var(--accent) 24%, var(--border));
}
.reply-loading {
  color: var(--muted);
  font-size: 13px;
}
.comment-empty {
  padding: 30px 0;
  text-align: center;
}
.comment-form {
  padding-top: 18px;
  border-top: 1px solid var(--field-border);
}
.composer-title,
.composer-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}
.composer-title > div {
  display: grid;
  gap: 3px;
}
.composer-title small,
.composer-footer small {
  color: var(--muted);
  font-size: 12px;
}
.composer-title button {
  color: var(--accent);
  font-size: 12px;
}
.comment-form textarea {
  width: 100%;
  margin-top: 12px;
  padding: 13px;
  border: 1px solid var(--field-border);
  border-radius: 14px;
  background: color-mix(in srgb, var(--surface-solid) 82%, transparent);
  color: var(--ink);
  resize: vertical;
  line-height: 1.8;
}
.composer-footer {
  margin-top: 9px;
}
.comment-message {
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: 10px;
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
@keyframes reaction-pop {
  50% {
    transform: scale(1.22) rotate(-8deg);
  }
}
@media (max-width: 560px) {
  .comment-heading {
    align-items: flex-start;
    flex-direction: column;
  }
  .login-hint {
    margin-left: 0;
  }
  .root-replies {
    margin-left: 6px;
    padding-left: 10px;
  }
  .root-card {
    padding: 15px;
  }
}
</style>
