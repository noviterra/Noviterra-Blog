<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Bot, ExternalLink, History, Send, Sparkles, UserRound, WandSparkles } from '@lucide/vue'
import ArticleBody from '@/components/posts/ArticleBody.vue'
import { agentApi, type AgentSessionItem, type AgentSource } from '@/services/api'
import { formatDate } from '@/utils/format'
import { superscriptCitations } from '@/utils/citations'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'
import { site } from '@/config/site'
import { nextChatFollowState } from '@/utils/chatScroll'

interface ChatMessage {
  id: number
  role: 'user' | 'assistant'
  content: string
  sources?: AgentSource[]
  streaming?: boolean
}

const auth = useAuthStore()
const query = ref('')
const sessionId = ref('0')
const messages = ref<ChatMessage[]>([])
const busy = ref(false)
const error = ref('')
const agentEnabled = ref(false)
const agentConfigured = ref(false)
const statusLoaded = ref(false)
const messageList = ref<HTMLElement>()
const sessions = ref<AgentSessionItem[]>([])
const sessionsBusy = ref(false)
const activeSession = ref('0')
const sessionLoading = ref('')
const sessionsError = ref('')
let messageID = 0
let activeStream: AbortController | undefined
let scrollFrame = 0
let followOutput = true
let lastScrollTop = 0
/** 助手回复交给 Markdown 渲染 [1] 这类引用序号换成上标 与下方的参考文章对应 */
function citedContent(message: ChatMessage) {
  return superscriptCitations(message.content, message.sources?.length ?? 0)
}
const canChat = computed(
  () =>
    auth.isAuthenticated &&
    agentEnabled.value &&
    agentConfigured.value &&
    site.dataSource !== 'demo' &&
    !busy.value,
)
const composerPlaceholder = computed(() =>
  auth.isAuthenticated ? '有什么问题向 Nova 提问' : '登录并开启服务后即可对话',
)
const apiStatus = computed(() => {
  if (!statusLoaded.value) return '正在读取服务状态…'
  if (!agentConfigured.value) return '尚未配置模型，由站主完成配置后即可使用。'
  if (!agentEnabled.value) return '站点助手当前已关闭。'
  return '已连接站内知识库，可以开始聊天。'
})
const agentStatusLabel = computed(() => {
  if (!statusLoaded.value) return '状态读取中'
  if (!agentConfigured.value) return '尚未就绪'
  if (!agentEnabled.value) return '已关闭'
  return '运行中'
})
const suggestions = ['这座小站主要记录什么？', '推荐一篇适合入门阅读的文章', '你从站内文章里学到了什么？']

async function scrollToBottom(force = false) {
  if (!force && !followOutput) return
  await nextTick()
  const list = messageList.value
  if (!list || (!force && !followOutput)) return
  list.scrollTop = list.scrollHeight
  lastScrollTop = list.scrollTop
}
function scheduleScrollToBottom() {
  if (!followOutput || scrollFrame) return
  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = 0
    void scrollToBottom()
  })
}
function onMessageListScroll() {
  const list = messageList.value
  if (!list) return
  followOutput = nextChatFollowState(
    followOutput,
    {
      scrollTop: list.scrollTop,
      scrollHeight: list.scrollHeight,
      clientHeight: list.clientHeight,
    },
    lastScrollTop,
  )
  lastScrollTop = list.scrollTop
}
function isAbortError(error: unknown) {
  return error instanceof DOMException && error.name === 'AbortError'
}

async function loadAgentStatus() {
  try {
    const raw = await agentApi.status()
    if (typeof raw === 'object' && raw !== null) {
      const payload = raw as Record<string, unknown>
      agentEnabled.value = payload.enabled === true
      agentConfigured.value = payload.configured === true
    }
    statusLoaded.value = true
  } catch (cause) {
    statusLoaded.value = true
    error.value = errorMessage(cause)
  }
}

function useSuggestion(text: string) {
  query.value = text
  void ask()
}

async function ask() {
  if (busy.value) return
  error.value = ''
  const text = query.value.trim()
  if (!text) return
  if (!auth.isAuthenticated || !auth.user) {
    error.value = '请先登录账号后再使用站点助手。'
    return
  }
  if (!statusLoaded.value) await loadAgentStatus()
  if (!agentConfigured.value || !agentEnabled.value) {
    error.value = apiStatus.value
    return
  }
  followOutput = true
  messages.value.push({
    id: ++messageID,
    role: 'user',
    content: text,
  })
  messages.value.push({
    id: ++messageID,
    role: 'assistant',
    content: '',
    sources: [],
    streaming: true,
  })
  const reply = messages.value[messages.value.length - 1]
  if (!reply) return
  query.value = ''
  busy.value = true
  await scrollToBottom(true)
  const controller = new AbortController()
  activeStream = controller
  try {
    await agentApi.chatStream(
      sessionId.value,
      text,
      auth.user.id,
      {
        onSession: (nextSessionId) => {
          sessionId.value = nextSessionId
          activeSession.value = nextSessionId
        },
        onSources: (sources) => {
          reply.sources = sources
          scheduleScrollToBottom()
        },
        onDelta: (delta) => {
          reply.content += delta
          scheduleScrollToBottom()
        },
        onDone: () => {
          reply.streaming = false
          scheduleScrollToBottom()
        },
      },
      controller.signal,
    )
    if (!reply.content.trim()) reply.content = '助手没有返回可展示的文本。'
    void loadSessions()
  } catch (cause) {
    if (isAbortError(cause)) return
    error.value = errorMessage(cause)
    if (!reply.content.trim()) {
      messages.value = messages.value.filter((message) => message.id !== reply.id)
    }
  } finally {
    reply.streaming = false
    if (activeStream === controller) activeStream = undefined
    busy.value = false
    await scrollToBottom()
  }
}
async function loadSessions() {
  if (!auth.isAuthenticated) {
    sessions.value = []
    sessionsError.value = ''
    return
  }
  sessionsBusy.value = true
  sessionsError.value = ''
  try {
    sessions.value = await agentApi.sessions()
  } catch (cause) {
    // 历史列表读取失败不打断对话 但要给出可重试的提示 不能伪装成“没有历史”
    sessions.value = []
    sessionsError.value = errorMessage(cause)
  } finally {
    sessionsBusy.value = false
  }
}
function resetConversation() {
  if (busy.value) return
  messages.value = []
  sessionId.value = '0'
  activeSession.value = '0'
  error.value = ''
  followOutput = true
  lastScrollTop = 0
  void loadSessions()
}
async function openSession(item: AgentSessionItem) {
  if (sessionLoading.value || busy.value) return
  sessionLoading.value = item.id
  error.value = ''
  try {
    const detail = await agentApi.session(item.id)
    sessionId.value = detail.id
    activeSession.value = detail.id
    messages.value = detail.messages.map((message) => ({
      id: ++messageID,
      role: message.role === 'assistant' ? ('assistant' as const) : ('user' as const),
      content: message.content,
      sources: message.sources,
    }))
    followOutput = true
    await scrollToBottom(true)
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    sessionLoading.value = ''
  }
}

onMounted(() => {
  if (auth.isAuthenticated && !auth.user) void auth.loadUser().catch(() => undefined)
  void loadAgentStatus()
  void loadSessions()
})
watch(
  () => auth.isAuthenticated,
  (ok) => {
    if (ok) void loadSessions()
    else sessions.value = []
  },
)
onBeforeUnmount(() => {
  activeStream?.abort()
  if (scrollFrame) cancelAnimationFrame(scrollFrame)
})
</script>

<template>
  <div class="assistant-page">
    <section class="assistant-shell glass-card">
      <aside class="assistant-sidebar">
        <div class="assistant-brand">
          <span><Bot :size="23" /></span>
          <div><strong>Noviterra AI</strong><small>站内知识助手</small></div>
        </div>
        <div class="assistant-state">
          <span :class="{ online: agentEnabled && agentConfigured }" />
          <p>{{ apiStatus }}</p>
        </div>
        <div class="sidebar-links">
          <button
            type="button"
            :class="{ active: activeSession === '0' }"
            :disabled="busy"
            @click="resetConversation"
          >
            <Sparkles :size="15" />新对话
          </button>
          <RouterLink to="/articles/study"><ExternalLink :size="15" />浏览文章</RouterLink>
        </div>
        <div class="session-panel">
          <h3><History :size="14" />历史对话</h3>
          <p v-if="sessionsBusy && !sessions.length" class="session-hint">正在读取…</p>
          <p v-else-if="!auth.isAuthenticated" class="session-hint">登录后查看自己的对话记录。</p>
          <p v-else-if="sessionsError" class="session-hint session-failed">
            {{ sessionsError }}
            <button type="button" @click="loadSessions">重试</button>
          </p>
          <p v-else-if="!sessions.length" class="session-hint">还没有历史对话。</p>
          <ul v-else>
            <li v-for="item in sessions" :key="item.id">
              <button
                type="button"
                :class="{ active: activeSession === item.id }"
                :disabled="busy || Boolean(sessionLoading)"
                @click="openSession(item)"
              >
                <span class="session-title">{{ item.title || '未命名对话' }}</span>
                <small>{{ sessionLoading === item.id ? '加载中…' : formatDate(item.createdAt) }}</small>
              </button>
            </li>
          </ul>
        </div>
        <p class="sidebar-foot">回答来自站内知识库，重要信息仍建议回到原文核对。</p>
      </aside>

      <main class="chat-main">
        <header class="chat-header">
          <div>
            <h1>有什么想聊的？</h1>
          </div>
          <span class="model-chip">{{ agentStatusLabel }}</span>
        </header>

        <div ref="messageList" class="message-list" aria-live="polite" @scroll.passive="onMessageListScroll">
          <section v-if="!messages.length" class="welcome-panel">
            <div class="welcome-orb"><WandSparkles :size="33" /></div>
            <h2>你好，我是 Nova</h2>
            <p>我可以根据站内文章回答问题，并给出来源。试试下面的问题吧。</p>
            <div class="suggestion-grid">
              <button
                v-for="suggestion in suggestions"
                :key="suggestion"
                type="button"
                @click="useSuggestion(suggestion)"
              >
                <Sparkles :size="13" />{{ suggestion }}
              </button>
            </div>
          </section>

          <article v-for="message in messages" :key="message.id" class="chat-message" :class="message.role">
            <div class="message-avatar">
              <Bot v-if="message.role === 'assistant'" :size="18" />
              <UserRound v-else :size="18" />
            </div>
            <div class="bubble-wrap">
              <!-- 助手回复渲染成排版后的正文 用户自己输入的内容保持原样 -->
              <ArticleBody
                v-if="message.role === 'assistant' && message.content"
                class="bubble bubble-rich"
                :content="citedContent(message)"
                format="markdown"
              />
              <div
                v-else-if="message.role === 'assistant' && message.streaming"
                class="typing-bubble"
                aria-label="助手正在输入"
              >
                <i /><i /><i />
              </div>
              <div v-else class="bubble">{{ message.content }}</div>
              <div
                v-if="message.role === 'assistant' && message.streaming && message.content"
                class="typing-bubble compact"
                aria-label="助手正在回答"
              >
                <i /><i /><i />
              </div>
              <div v-if="message.sources?.length" class="message-sources">
                <span>参考文章</span>
                <RouterLink
                  v-for="source in message.sources"
                  :key="`${source.articleId}-${source.chunkIndex}`"
                  :to="source.articleId ? `/posts/${source.articleId}` : '/articles/study'"
                >
                  <ExternalLink :size="12" />{{ source.title }}
                </RouterLink>
              </div>
            </div>
          </article>
        </div>

        <p v-if="error" class="chat-message-box error" role="alert">{{ error }}</p>

        <form class="chat-composer" @submit.prevent="ask">
          <textarea
            v-model="query"
            rows="2"
            maxlength="2000"
            :placeholder="composerPlaceholder"
            @keydown.enter.exact.prevent="ask"
          />
          <button type="submit" :disabled="!canChat || !query.trim()" aria-label="发送问题">
            <Send :size="18" />
          </button>
        </form>
        <p class="composer-note">AI 可能会产生不准确的内容，请结合来源判断。</p>
      </main>
    </section>
  </div>
</template>

<style scoped>
.assistant-page {
  min-height: calc(100svh - var(--site-header-height) - 110px);
}
.assistant-shell {
  display: grid;
  grid-template-columns: 232px minmax(0, 1fr);
  height: min(790px, calc(100svh - var(--site-header-height) - 76px));
  min-height: 620px;
  overflow: hidden;
}
.assistant-sidebar {
  display: flex;
  flex-direction: column;
  padding: 20px 14px;
  border-right: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface-solid) 55%, transparent);
}
.assistant-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 3px 7px 19px;
}
.assistant-brand > span {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 14px;
  color: #fff;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
}
.assistant-brand > div {
  display: grid;
  gap: 2px;
}
.assistant-brand strong {
  font: 700 15px/1.3 var(--font-display);
}
.assistant-brand small {
  color: var(--muted);
  font-size: 12px;
}
.assistant-state {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 11px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--secondary-soft) 48%, transparent);
}
.assistant-state > span {
  flex: 0 0 auto;
  width: 7px;
  height: 7px;
  margin-top: 5px;
  border-radius: 50%;
  background: var(--muted);
}
.assistant-state > span.online {
  background: #50c59a;
  box-shadow: 0 0 0 4px rgb(80 197 154 / 13%);
}
.assistant-state p {
  margin: 0;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.65;
}
.session-panel {
  display: grid;
  gap: 8px;
  margin-top: 18px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
}
.session-panel h3 {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: var(--muted);
  font-size: 13px;
  font-weight: 650;
}
.session-failed {
  color: var(--danger);
}
.session-failed button {
  margin-left: 4px;
  color: var(--accent);
  text-decoration: underline;
  text-underline-offset: 2px;
}
.session-hint {
  margin: 2px 0 0;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.7;
}
.session-panel ul {
  display: grid;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.session-panel button {
  display: grid;
  gap: 3px;
  width: 100%;
  padding: 9px 11px;
  border: 1px solid transparent;
  border-radius: 11px;
  color: var(--subtle);
  background: color-mix(in srgb, var(--surface-solid) 62%, transparent);
  text-align: left;
}
.session-panel button:hover:not(:disabled) {
  border-color: var(--field-border);
  background: var(--surface-solid);
}
.session-panel button.active {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 28%, transparent);
  background: var(--accent-soft);
}
.session-panel button:disabled {
  opacity: 0.65;
}
.session-title {
  overflow: hidden;
  font-size: 14px;
  line-height: 1.5;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.session-panel small {
  color: var(--muted);
  font-size: 12px;
}
.sidebar-links {
  display: grid;
  gap: 4px;
  margin-top: 17px;
}
.sidebar-links button,
.sidebar-links a,
.sidebar-admin button {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px;
  border-radius: 11px;
  color: var(--muted);
  font-size: 13px;
}
.sidebar-links button.active,
.sidebar-links button:hover,
.sidebar-links a:hover,
.sidebar-admin button:hover {
  color: var(--accent);
  background: var(--accent-soft);
}
.sidebar-links button:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}
.sidebar-admin {
  display: grid;
  gap: 3px;
  padding-top: 13px;
  margin-top: auto;
  border-top: 1px solid var(--border);
}
.sidebar-admin button:last-child {
  justify-content: flex-start;
}
.sidebar-admin svg:last-child {
  margin-left: auto;
  transition: transform 0.2s;
}
.sidebar-admin svg.rotated {
  transform: rotate(180deg);
}
.sidebar-foot {
  margin: 14px 7px 0;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.65;
}
.chat-main {
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow: hidden;
}
.chat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 14px;
  padding: 17px 24px;
  border-bottom: 1px solid var(--border);
}
.chat-header h1 {
  margin: 4px 0 0;
  font: 700 20px/1.3 var(--font-display);
}
.model-chip {
  max-width: 240px;
  padding: 6px 10px;
  overflow: hidden;
  border-radius: 999px;
  color: var(--muted);
  background: color-mix(in srgb, var(--secondary-soft) 48%, transparent);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.message-list {
  flex: 1;
  overflow-y: auto;
  padding: 26px clamp(18px, 4vw, 48px) 18px;
}
.welcome-panel {
  display: grid;
  justify-items: center;
  max-width: 650px;
  margin: min(10vh, 76px) auto 0;
  text-align: center;
}
.welcome-orb {
  display: grid;
  place-items: center;
  width: 72px;
  height: 72px;
  border-radius: 26px;
  color: #fff;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
  box-shadow: 0 20px 50px color-mix(in srgb, var(--accent) 25%, transparent);
  animation: orb-float 4s ease-in-out infinite;
}
.welcome-panel h2 {
  margin: 20px 0 8px;
  font: 740 30px/1.3 var(--font-display);
}
.welcome-panel > p {
  margin: 0;
  color: var(--muted);
  line-height: 1.8;
}
.suggestion-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 9px;
  width: 100%;
  margin-top: 24px;
}
.suggestion-grid button {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  padding: 13px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: color-mix(in srgb, var(--surface-solid) 72%, transparent);
  color: var(--subtle);
  text-align: left;
  font-size: 12px;
  line-height: 1.6;
}
.suggestion-grid button:hover {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 26%, var(--border));
  transform: translateY(-2px);
}
.chat-message {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  max-width: 860px;
  margin: 0 auto 18px;
}
.chat-message.user {
  flex-direction: row-reverse;
}
.message-avatar {
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  width: 34px;
  height: 34px;
  border-radius: 12px;
  color: #fff;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
}
.chat-message.user .message-avatar {
  color: var(--accent);
  background: var(--accent-soft);
}
.bubble-wrap {
  max-width: min(76%, 680px);
}
.bubble {
  padding: 12px 15px;
  border: 1px solid var(--border);
  border-radius: 6px 18px 18px;
  background: color-mix(in srgb, var(--surface-solid) 84%, transparent);
  line-height: 1.8;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.chat-message.user .bubble {
  color: #fff;
  border-color: transparent;
  border-radius: 18px 6px 18px 18px;
  background: linear-gradient(135deg, var(--accent), color-mix(in srgb, var(--accent) 68%, var(--secondary)));
}
/* 助手回复是排版后的正文 收紧文章版式适配气泡 避免标题与段距过大 */
.bubble-rich {
  min-width: 0;
  padding: 12px 16px 14px;
  white-space: normal;
  font-size: 15px;
}
.chat-message .bubble-rich :deep(h1) {
  margin: 1.1em 0 0.5em;
  font-size: 18px;
}
.chat-message .bubble-rich :deep(h2) {
  margin: 1.15em 0 0.5em;
  font-size: 16px;
}
.chat-message .bubble-rich :deep(h3) {
  margin: 1.1em 0 0.45em;
  font-size: 15px;
}
.chat-message .bubble-rich :deep(p) {
  margin: 0.62em 0;
}
.chat-message .bubble-rich :deep(ul),
.chat-message .bubble-rich :deep(ol) {
  margin: 0.62em 0;
}
.chat-message .bubble-rich :deep(li) {
  margin-block: 0.3em;
}
.chat-message .bubble-rich :deep(blockquote) {
  margin: 0.9em 0;
  padding: 1px 14px;
}
.chat-message .bubble-rich :deep(pre) {
  margin: 0.9em 0;
  padding: 32px 14px 14px;
  font-size: 13px;
}
.chat-message .bubble-rich :deep(table) {
  margin-block: 0.9em;
  font-size: 14px;
}
.chat-message .bubble-rich :deep(td),
.chat-message .bubble-rich :deep(th) {
  padding: 6px 11px;
  vertical-align: top;
}
/* 表头是短标签 不允许折行 过宽时由表格自身的横向滚动兜底 */
.chat-message .bubble-rich :deep(th) {
  white-space: nowrap;
}
.chat-message .bubble-rich :deep(hr) {
  margin-block: 1.15em;
}
.chat-message .bubble-rich :deep(img) {
  margin: 1em auto;
}
.chat-message .bubble-rich :deep(:is(h1, h2, h3, p, ul, ol, blockquote, pre, table, img):first-child) {
  margin-top: 0;
}
.chat-message .bubble-rich :deep(:is(h1, h2, h3, p, ul, ol, blockquote, pre, table, img):last-child) {
  margin-bottom: 0;
}
.chat-message .bubble-rich :deep(.chat-cite) {
  margin-left: 2px;
  padding: 0 4px;
  border-radius: 5px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 11px;
  font-weight: 650;
  line-height: 1.5;
}
.message-sources {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 7px;
  margin-top: 8px;
}
.message-sources > span {
  color: var(--muted);
  font-size: 12px;
}
.message-sources a {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 5px 8px;
  border-radius: 8px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 12px;
}
.typing-bubble {
  display: flex;
  gap: 5px;
  padding: 15px 17px;
  border-radius: 6px 18px 18px;
  background: color-mix(in srgb, var(--surface-solid) 84%, transparent);
}
.typing-bubble.compact {
  padding: 7px 4px 0;
  border: 0;
  background: transparent;
}
.typing-bubble i {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--muted);
  animation: typing 1s ease-in-out infinite;
}
.typing-bubble i:nth-child(2) {
  animation-delay: 0.15s;
}
.typing-bubble i:nth-child(3) {
  animation-delay: 0.3s;
}
.chat-message-box {
  margin: 0 24px 9px;
  padding: 9px 12px;
  border-radius: 10px;
  font-size: 12px;
}
.error {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 9%, transparent);
}
.success {
  color: var(--accent);
  background: var(--accent-soft);
}
.chat-composer {
  display: flex;
  align-items: flex-end;
  gap: 9px;
  margin: 0 24px;
  padding: 10px 10px 10px 14px;
  border: 1px solid color-mix(in srgb, var(--accent) 22%, var(--border));
  border-radius: 19px;
  background: color-mix(in srgb, var(--surface-solid) 86%, transparent);
  box-shadow: 0 10px 28px color-mix(in srgb, var(--accent) 8%, transparent);
}
.chat-composer textarea {
  flex: 1;
  min-height: 44px;
  max-height: 140px;
  padding: 8px 0;
  border: 0;
  outline: 0;
  resize: none;
  background: transparent;
  color: var(--ink);
  line-height: 1.7;
}
.chat-composer > button {
  display: grid;
  place-items: center;
  width: 42px;
  height: 42px;
  border-radius: 14px;
  color: #fff;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
}
.chat-composer > button:disabled {
  filter: grayscale(0.7);
}
.composer-note {
  margin: 7px 0 14px;
  color: var(--muted);
  text-align: center;
  font-size: 12px;
}
.config-drawer {
  max-height: 260px;
  overflow-y: auto;
  padding: 16px 24px;
  border-top: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface-solid) 70%, transparent);
}
.config-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
.config-grid label {
  display: grid;
  gap: 5px;
  color: var(--muted);
  font-size: 12px;
}
.config-grid label.full {
  grid-column: 1 / -1;
}
.config-grid input {
  width: 100%;
  min-height: 38px;
  padding: 8px 10px;
  border: 1px solid var(--field-border);
  border-radius: 9px;
  background: var(--surface-solid);
  color: var(--ink);
}
.config-drawer > button {
  margin-top: 10px;
}
@keyframes orb-float {
  50% {
    transform: translateY(-7px) rotate(4deg);
  }
}
@keyframes typing {
  50% {
    transform: translateY(-4px);
    opacity: 0.5;
  }
}
@media (max-width: 760px) {
  .assistant-shell {
    grid-template-columns: minmax(0, 1fr);
    height: calc(100svh - var(--site-header-height) - 52px);
    min-height: 560px;
    border-radius: 18px;
  }
  .assistant-sidebar {
    display: none;
  }
  .chat-header {
    padding-inline: 17px;
  }
  .model-chip {
    display: none;
  }
  .message-list {
    padding-inline: 15px;
  }
  .suggestion-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .bubble-wrap {
    max-width: 84%;
  }
  .chat-composer {
    margin-inline: 12px;
  }
  .config-drawer {
    padding-inline: 14px;
  }
  .config-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .config-grid label.full {
    grid-column: auto;
  }
}
</style>
