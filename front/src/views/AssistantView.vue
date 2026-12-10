<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Bot, Send, Settings2 } from '@lucide/vue'
import { agentApi } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'
import { site } from '@/config/site'

const auth = useAuthStore()
const query = ref('')
const answer = ref('')
const sessionId = ref('0')
const sources = ref<
  Array<{ articleId: string; title: string; snippet: string; score: number; chunkIndex: number }>
>([])
const busy = ref(false)
const error = ref('')
const notice = ref('')
const configureOpen = ref(false)
const apiKey = ref('')
const baseUrl = ref('')
const model = ref('')
const provider = ref('')
const embeddingModel = ref('')
const configBusy = ref(false)
const agentEnabled = ref(false)
const agentConfigured = ref(false)
const statusBusy = ref(false)
const statusLoaded = ref(false)
const canConfigure = computed(() => auth.isSuperAdmin)
const apiStatus = computed(() => {
  if (!statusLoaded.value) return '正在读取 Agent 服务状态…'
  if (!agentConfigured.value) return 'Agent 尚未配置模型，超级管理员完成配置后即可使用。'
  if (!agentEnabled.value) return 'Agent 当前已关闭，仅超级管理员可以重新开启。'
  return 'Agent 已开启；回答会依据站内知识库提供来源。'
})
async function loadAgentStatus() {
  try {
    const raw = await agentApi.status()
    if (typeof raw === 'object' && raw !== null) {
      const payload = raw as Record<string, unknown>
      agentEnabled.value = payload.enabled === true
      agentConfigured.value = payload.configured === true
      if (typeof payload.provider === 'string' && !provider.value) provider.value = payload.provider
      if (typeof payload.model === 'string' && !model.value) model.value = payload.model
    }
    statusLoaded.value = true
  } catch (cause) {
    statusLoaded.value = true
    error.value = errorMessage(cause)
  }
}
async function toggleAgent() {
  if (!canConfigure.value) {
    error.value = '仅超级管理员可以开启或关闭 Agent。'
    return
  }
  error.value = ''
  notice.value = ''
  statusBusy.value = true
  try {
    const raw = await agentApi.setEnabled(!agentEnabled.value)
    await loadAgentStatus()
    notice.value = backendMessage(raw, agentEnabled.value ? 'Agent 已开启。' : 'Agent 已关闭。')
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    statusBusy.value = false
  }
}
async function ask() {
  if (site.dataSource === 'demo') {
    error.value = '演示模式不会连接 Agent 服务。'
    return
  }
  error.value = ''
  notice.value = ''
  answer.value = ''
  sources.value = []
  const text = query.value.trim()
  if (!text) {
    error.value = '请先写下你想问的问题。'
    return
  }
  if (!auth.isAuthenticated || !auth.user) {
    error.value = '请先登录账号后再使用站点助手。'
    return
  }
  if (!statusLoaded.value) await loadAgentStatus()
  if (!agentConfigured.value || !agentEnabled.value) {
    error.value = apiStatus.value
    return
  }
  busy.value = true
  try {
    const raw = await agentApi.chat(sessionId.value, text, auth.user.id)
    if (typeof raw === 'object' && raw !== null) {
      const payload = raw as Record<string, unknown>
      answer.value = typeof payload.content === 'string' ? payload.content.trim() : ''
      const returnedSession = payload.session_id
      if (typeof returnedSession === 'string' || typeof returnedSession === 'number') {
        sessionId.value = String(returnedSession)
      }
      if (Array.isArray(payload.sources)) {
        sources.value = payload.sources.flatMap((item) => {
          if (typeof item !== 'object' || item === null) return []
          const source = item as Record<string, unknown>
          if (typeof source.title !== 'string') return []
          const articleID = source.article_id
          return [
            {
              articleId:
                typeof articleID === 'string' || typeof articleID === 'number' ? String(articleID) : '',
              title: source.title,
              snippet: typeof source.snippet === 'string' ? source.snippet : '',
              score: typeof source.score === 'number' ? source.score : 0,
              chunkIndex: typeof source.chunk_index === 'number' ? source.chunk_index : 0,
            },
          ]
        })
      }
    }
    answer.value ||= '助手没有返回可展示的文本。'
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = false
  }
}
async function deploy() {
  error.value = ''
  notice.value = ''
  if (!canConfigure.value) {
    error.value = '只有超级管理员账号可以打开此设置。'
    return
  }
  if (!apiKey.value.trim() || !baseUrl.value.trim() || !model.value.trim() || !provider.value.trim()) {
    error.value = '请完整填写服务商、模型、服务地址和密钥。'
    return
  }
  if (!/^https:\/\//i.test(baseUrl.value.trim())) {
    error.value = '服务地址需要使用 HTTPS。'
    return
  }
  configBusy.value = true
  try {
    const raw = await agentApi.deploy({
      api_key: apiKey.value,
      base_url: baseUrl.value.trim(),
      model: model.value.trim(),
      provider: provider.value.trim(),
      embedding_model: embeddingModel.value.trim() || undefined,
    })
    await loadAgentStatus()
    notice.value = backendMessage(raw, '配置请求已返回。')
    apiKey.value = ''
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    configBusy.value = false
  }
}
onMounted(() => {
  if (auth.isAuthenticated && !auth.user) void auth.loadUser().catch(() => undefined)
  void loadAgentStatus()
})
</script>
<template>
  <div class="stack assistant-view">
    <header class="glass-card story-panel">
      <span class="eyebrow"><Bot :size="16" /> EXPERIMENTAL / SITE ASSISTANT</span>
      <h1 class="page-heading">站点助手</h1>
      <p>{{ apiStatus }}</p>
      <div class="agent-state">
        <span :class="['state-pill', { active: agentEnabled && agentConfigured }]">
          {{ agentEnabled && agentConfigured ? '服务已开启' : agentConfigured ? '服务已关闭' : '尚未配置' }}
        </span>
        <button
          v-if="canConfigure"
          class="soft-button"
          type="button"
          :disabled="statusBusy || !agentConfigured"
          @click="toggleAgent"
        >
          {{ statusBusy ? '切换中…' : agentEnabled ? '关闭 Agent' : '开启 Agent' }}
        </button>
      </div>
    </header>
    <section class="glass-card assistant-card">
      <h2>向助手提问</h2>
      <p class="note">登录后可连续对话；服务端会按账号隔离会话，并依据站内文章提供带来源的回答。</p>
      <form @submit.prevent="ask">
        <label for="assistant-query">你的问题</label
        ><textarea
          id="assistant-query"
          v-model="query"
          rows="4"
          maxlength="2000"
          placeholder="例如：这座小站主要记录什么？"
          required
        /><button
          class="soft-button"
          :disabled="
            busy ||
            statusBusy ||
            site.dataSource === 'demo' ||
            !auth.isAuthenticated ||
            !agentConfigured ||
            !agentEnabled
          "
        >
          <Send :size="15" />{{ busy ? '正在发送…' : '发送给助手' }}
        </button>
      </form>
      <div v-if="answer" class="answer" role="status">
        <strong>助手回应</strong>
        <p>{{ answer }}</p>
      </div>
      <ul v-if="sources.length" class="answer-sources" aria-label="回答来源">
        <li v-for="source in sources" :key="`${source.articleId}-${source.chunkIndex}`">
          <RouterLink v-if="source.articleId" :to="`/posts/${source.articleId}`">
            {{ source.title }}
          </RouterLink>
          <strong v-else>{{ source.title }}</strong>
          <span>{{ source.snippet }}</span>
        </li>
      </ul>
      <p v-if="error" class="message error" role="alert">{{ error }}</p>
      <p v-if="notice" class="message success" role="status">{{ notice }}</p>
    </section>
    <section v-if="canConfigure" class="glass-card assistant-card">
      <button
        class="settings-trigger"
        type="button"
        :aria-expanded="configureOpen"
        @click="configureOpen = !configureOpen"
      >
        <Settings2 :size="17" />助手服务配置
      </button>
      <p class="note">
        模型配置仅对 role=2 的超级管理员开放并加密保存。切换向量模型后，请重建知识库以保持检索结果一致。
      </p>
      <form v-if="configureOpen" class="config-form" @submit.prevent="deploy">
        <label
          >服务商标识<input
            v-model.trim="provider"
            maxlength="40"
            required
            placeholder="例如 openai-compatible"
        /></label>
        <label>模型名称<input v-model.trim="model" maxlength="100" required placeholder="模型 ID" /></label>
        <label
          >向量模型<input
            v-model.trim="embeddingModel"
            maxlength="100"
            placeholder="可选，例如 text-embedding-3-small"
        /></label>
        <label
          >兼容 API 地址<input
            v-model.trim="baseUrl"
            type="url"
            required
            placeholder="https://api.example.com/v1"
        /></label>
        <label>API Key<input v-model="apiKey" type="password" autocomplete="off" required /></label>
        <button class="soft-button" :disabled="configBusy">
          {{ configBusy ? '提交中…' : '提交配置请求' }}
        </button>
      </form>
    </section>
  </div>
</template>
<style scoped>
.assistant-view {
  max-width: 950px;
  margin-inline: auto;
}
.assistant-view header p,
.note {
  color: var(--muted);
  font-size: 14px;
  line-height: 1.8;
}
.agent-state {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 14px;
}
.state-pill {
  display: inline-flex;
  align-items: center;
  min-height: 32px;
  padding: 5px 11px;
  border-radius: 999px;
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 9%, transparent);
  font-size: 13px;
  font-weight: 650;
}
.state-pill.active {
  color: var(--accent);
  background: var(--accent-soft);
}
.assistant-card {
  padding: clamp(20px, 3vw, 30px);
}
.assistant-card h2 {
  margin: 0 0 8px;
  font: 650 22px/1.4 var(--font-display);
}
.assistant-card form,
.config-form {
  display: grid;
  gap: 12px;
  margin-top: 15px;
}
.assistant-card label {
  display: grid;
  gap: 7px;
  font-size: 14px;
  font-weight: 650;
}
textarea,
input {
  width: 100%;
  padding: 11px 13px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-solid);
  color: var(--ink);
}
textarea {
  resize: vertical;
  line-height: 1.8;
}
.assistant-card .soft-button {
  justify-self: start;
}
.answer {
  margin-top: 17px;
  padding: 15px;
  border-radius: 11px;
  background: var(--accent-soft);
  line-height: 1.8;
  white-space: pre-wrap;
}
.answer p {
  margin-bottom: 0;
}
.answer-sources {
  display: grid;
  gap: 9px;
  padding: 0;
  margin: 12px 0 0;
  list-style: none;
}
.answer-sources li {
  display: grid;
  gap: 4px;
  padding: 11px 13px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: color-mix(in srgb, var(--surface-solid) 72%, transparent);
}
.answer-sources a {
  color: var(--accent);
  font-weight: 650;
}
.answer-sources span {
  color: var(--muted);
  font-size: 13px;
  line-height: 1.65;
}
.settings-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--accent);
  font-weight: 650;
}
.message {
  padding: 10px 12px;
  border-radius: 9px;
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
