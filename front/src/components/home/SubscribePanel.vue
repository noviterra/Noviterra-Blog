<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { BellRing, CheckCircle2, LogIn, Mail, ShieldCheck } from '@lucide/vue'
import { siteApi } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const email = ref('')
const busy = ref<'subscribe' | 'unsubscribe'>()
const error = ref('')
const notice = ref('')
const privacy = ref('仅保存账号已验证的邮箱和订阅时间，用于站点更新通知；不会公开邮箱，退订后删除订阅记录。')

watch(
  () => auth.user?.email,
  (value) => {
    if (value && !email.value) email.value = value
  },
  { immediate: true },
)
onMounted(() => {
  if (auth.isAuthenticated && !auth.user) void auth.loadUser().catch(() => undefined)
})

async function submit(action: 'subscribe' | 'unsubscribe') {
  error.value = ''
  notice.value = ''
  if (!auth.isAuthenticated) {
    error.value = '请先登录，再管理订阅。'
    return
  }
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.value.trim())) {
    error.value = '请输入有效邮箱。'
    return
  }
  busy.value = action
  try {
    const result = await siteApi.subscribe(email.value.trim(), action === 'subscribe')
    privacy.value = result.privacyNotice
    notice.value = backendMessage(
      result.raw,
      result.changed
        ? action === 'subscribe'
          ? '订阅成功，新的故事会送到你的邮箱。'
          : '已退订，订阅记录已删除。'
        : action === 'subscribe'
          ? '这个邮箱已经订阅过了。'
          : '这个邮箱当前没有订阅记录。',
    )
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = undefined
  }
}
</script>

<template>
  <section id="subscribe" class="subscribe-panel glass-card">
    <div class="subscribe-intro">
      <h2><Mail :size="18" aria-hidden="true" />邮件订阅</h2>
      <p>小站有新故事时寄一封信给你，随时可以退订。</p>
      <p class="privacy-note"><ShieldCheck :size="13" aria-hidden="true" />{{ privacy }}</p>
    </div>
    <div class="subscribe-action">
      <div v-if="!auth.isAuthenticated" class="login-state">
        <LogIn :size="18" aria-hidden="true" />
        <span>登录后即可订阅或退订。</span>
        <RouterLink class="soft-button" :to="{ path: '/login', query: { redirect: '/' } }"
          >前往登录</RouterLink
        >
      </div>
      <form v-else @submit.prevent="submit('subscribe')">
        <label for="subscribe-email">订阅邮箱</label>
        <div class="email-field">
          <Mail :size="15" aria-hidden="true" />
          <input
            id="subscribe-email"
            v-model.trim="email"
            type="email"
            autocomplete="email"
            maxlength="254"
            required
          />
        </div>
        <div class="subscribe-buttons">
          <button class="soft-button" type="submit" :disabled="Boolean(busy)">
            <BellRing :size="14" aria-hidden="true" />{{ busy === 'subscribe' ? '订阅中…' : '订阅更新' }}
          </button>
          <button
            class="unsubscribe-button"
            type="button"
            :disabled="Boolean(busy)"
            @click="submit('unsubscribe')"
          >
            {{ busy === 'unsubscribe' ? '退订中…' : '退订' }}
          </button>
        </div>
      </form>
      <p v-if="error" class="form-message error" role="alert">{{ error }}</p>
      <p v-if="notice" class="form-message success" role="status">
        <CheckCircle2 :size="15" aria-hidden="true" />{{ notice }}
      </p>
    </div>
  </section>
</template>

<style scoped>
.subscribe-panel {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(260px, 380px);
  align-items: center;
  gap: clamp(16px, 2.4vw, 30px);
  padding: clamp(18px, 2.6vw, 26px);
  background:
    radial-gradient(circle at 88% 8%, color-mix(in srgb, var(--secondary) 14%, transparent), transparent 42%),
    var(--surface);
}
.subscribe-intro h2 {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  font: 700 20px/1.5 var(--font-display);
  color: var(--ink);
}
.subscribe-intro > p {
  margin: 9px 0 0;
  color: var(--subtle);
  font-size: 14px;
  line-height: 1.85;
}
.privacy-note {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  margin-top: 12px !important;
  color: var(--muted) !important;
  font-size: 12px !important;
  line-height: 1.8 !important;
}
.privacy-note svg {
  flex-shrink: 0;
  margin-top: 4px;
  color: var(--secondary);
}
.subscribe-action {
  display: grid;
  gap: 10px;
  min-width: 0;
}
.subscribe-action form {
  display: grid;
  gap: 9px;
}
.subscribe-action label {
  color: var(--subtle);
  font-size: 13px;
  font-weight: 650;
}
.email-field {
  display: flex;
  align-items: center;
  gap: 9px;
  min-height: 46px;
  padding: 0 13px;
  border: 1px solid var(--field-border);
  border-radius: 13px;
  color: var(--muted);
  background: color-mix(in srgb, var(--surface-solid) 82%, transparent);
}
.email-field:focus-within {
  border-color: var(--accent);
}
.email-field input {
  width: 100%;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--ink);
}
.subscribe-buttons {
  display: flex;
  align-items: center;
  gap: 10px;
}
.unsubscribe-button {
  padding: 10px 12px;
  color: var(--muted);
  font-size: 13px;
}
.unsubscribe-button:hover {
  color: var(--danger);
}
.login-state {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 10px;
  color: var(--muted);
  font-size: 13px;
}
.form-message {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 9px 12px;
  margin: 0;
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
@media (max-width: 719px) {
  .subscribe-panel {
    grid-template-columns: minmax(0, 1fr);
  }
  .login-state {
    justify-content: flex-start;
  }
}
</style>
