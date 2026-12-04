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
const busy = ref(false)
const error = ref('')
const notice = ref('')
const configureOpen = ref(false)
const apiKey = ref('')
const baseUrl = ref('')
const model = ref('')
const provider = ref('')
const configBusy = ref(false)
const canConfigure = computed(() => auth.isSuperAdmin)
const apiStatus =
  'Agent 路由已注册，但当前后端 Chat / Deploy 逻辑仍是空实现；接口响应为空时，页面会如实显示该状态。'
async function ask() {
  if (site.dataSource === 'demo') {
    error.value = '演示模式不会连接 Agent 服务。'
    return
  }
  error.value = ''
  notice.value = ''
  answer.value = ''
  const text = query.value.trim()
  if (!text) {
    error.value = '请先写下你想问的问题。'
    return
  }
  busy.value = true
  try {
    const raw = await agentApi.chat(0, text, auth.user?.id || 'guest')
    const content =
      typeof raw === 'object' && raw !== null && 'content' in raw && typeof raw.content === 'string'
        ? raw.content.trim()
        : ''
    answer.value = content || '服务端已收到请求，但当前 Agent 逻辑尚未返回回答。'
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
    })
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
})
</script>
<template>
  <div class="stack assistant-view">
    <header class="glass-card story-panel">
      <span class="eyebrow"><Bot :size="16" /> EXPERIMENTAL / SITE ASSISTANT</span>
      <h1 class="page-heading">站点助手</h1>
      <p>{{ apiStatus }}</p>
    </header>
    <section class="glass-card assistant-card">
      <h2>向助手提问</h2>
      <p class="note">
        对话请求遵守现有字段：session_id、query、user。当前 session_id 暂用
        0，待服务端定义会话创建与续聊契约。
      </p>
      <form @submit.prevent="ask">
        <label for="assistant-query">你的问题</label
        ><textarea
          id="assistant-query"
          v-model="query"
          rows="4"
          maxlength="2000"
          placeholder="例如：这座小站主要记录什么？"
          required
        /><button class="soft-button" :disabled="busy || site.dataSource === 'demo'">
          <Send :size="15" />{{ busy ? '正在发送…' : '发送给助手' }}
        </button>
      </form>
      <div v-if="answer" class="answer" role="status">
        <strong>助手回应</strong>
        <p>{{ answer }}</p>
      </div>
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
        后端 /deploy 当前未接鉴权中间件且逻辑未实现。此表单不会保存密钥；请先在服务端补上权限校验，并仅通过
        HTTPS 提交真实凭据。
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
