<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import { ArrowLeft, AtSign, KeyRound, Mail, UserRound } from '@lucide/vue'
import { useRoute, useRouter } from 'vue-router'
import { identityApi } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'
import { site } from '@/config/site'

type AuthMode = 'id' | 'email' | 'register' | 'forgot'
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const mode = ref<AuthMode>('id')
const id = ref('')
const password = ref('')
const email = ref('')
const code = ref('')
const newPassword = ref('')
const busy = ref(false)
const sendingCode = ref(false)
const cooldown = ref(0)
const error = ref('')
const notice = ref('')
let cooldownTimer: ReturnType<typeof setInterval> | undefined

function validEmail(value: string) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim())
}
function startCooldown() {
  cooldown.value = 60
  cooldownTimer = setInterval(() => {
    cooldown.value -= 1
    if (cooldown.value <= 0) {
      clearInterval(cooldownTimer)
      cooldownTimer = undefined
    }
  }, 1000)
}
async function sendCode() {
  error.value = ''
  notice.value = ''
  if (!validEmail(email.value)) {
    error.value = '请先填写有效的邮箱地址。'
    return
  }
  if (cooldown.value || sendingCode.value) return
  const codeType =
    mode.value === 'register' ? 'register' : mode.value === 'forgot' ? 'forget_password' : 'login'
  sendingCode.value = true
  try {
    const raw = await identityApi.sendVerificationCode(email.value.trim(), codeType)
    notice.value = backendMessage(raw, '验证码已发送，请查收邮件。')
    startCooldown()
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    sendingCode.value = false
  }
}
function validateAccount() {
  const account = id.value.trim()
  if (account.length < 6 || account.length > 10) return '账号长度需要为 6 到 10 位。'
  if (mode.value === 'id' && (password.value.length < 6 || password.value.length > 20))
    return '密码长度需要为 6 到 20 位。'
  return ''
}
async function submit() {
  error.value = ''
  notice.value = ''
  if (mode.value === 'id' || mode.value === 'register' || mode.value === 'forgot') {
    const accountError = validateAccount()
    if (accountError) {
      error.value = accountError
      return
    }
  }
  if (mode.value !== 'id' && !validEmail(email.value)) {
    error.value = '请填写有效的邮箱地址。'
    return
  }
  if (
    (mode.value === 'email' || mode.value === 'register' || mode.value === 'forgot') &&
    !/^\d{6}$/.test(code.value)
  ) {
    error.value = '验证码为 6 位数字。'
    return
  }
  if ((mode.value === 'register' || mode.value === 'forgot') && newPassword.value.length < 6) {
    error.value = '新密码至少需要 6 位。'
    return
  }
  if (newPassword.value.length > 20) {
    error.value = '密码最多为 20 位。'
    return
  }
  busy.value = true
  try {
    if (mode.value === 'id') {
      await auth.loginById(id.value.trim(), password.value)
      const target =
        typeof route.query.redirect === 'string' &&
        route.query.redirect.startsWith('/') &&
        !route.query.redirect.startsWith('//')
          ? route.query.redirect
          : '/account'
      await router.replace(target)
    } else if (mode.value === 'email') {
      await auth.loginByEmail(email.value.trim(), code.value)
      await router.replace('/account')
    } else if (mode.value === 'register') {
      const raw = await identityApi.register({
        id: id.value.trim(),
        password: newPassword.value,
        email: email.value.trim(),
        verificationCode: code.value,
      })
      notice.value = backendMessage(raw, '账号已创建，请登录。')
      mode.value = 'id'
      password.value = ''
      newPassword.value = ''
      code.value = ''
    } else {
      const raw = await identityApi.forgotPassword({
        id: id.value.trim(),
        email: email.value.trim(),
        verificationCode: code.value,
        newPassword: newPassword.value,
      })
      notice.value = backendMessage(raw, '密码已重置，请使用新密码登录。')
      mode.value = 'id'
      password.value = ''
      newPassword.value = ''
      code.value = ''
    }
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = false
  }
}
function selectMode(next: AuthMode) {
  mode.value = next
  error.value = ''
  notice.value = ''
  code.value = ''
}
onUnmounted(() => {
  if (cooldownTimer) clearInterval(cooldownTimer)
})
</script>

<template>
  <div v-if="site.dataSource === 'demo'" class="auth-shell">
    <div class="glass-card auth-card">
      <span class="eyebrow">DEMO MODE</span>
      <h1>账号功能未连接</h1>
      <p class="auth-intro">
        演示模式只展示原有博客内容，不会连接真实账号服务。切换到 API 模式后可登录、注册或找回密码。
      </p>
      <RouterLink class="soft-button submit-button" to="/">返回首页</RouterLink>
    </div>
  </div>
  <section v-else class="auth-shell">
    <div class="glass-card auth-card">
      <RouterLink to="/" class="back-link"><ArrowLeft :size="15" /> 返回小站</RouterLink>
      <span class="eyebrow">NOVITERRA ACCOUNT</span>
      <h1>{{ mode === 'register' ? '创建一个账号' : mode === 'forgot' ? '找回密码' : '欢迎回来' }}</h1>
      <p class="auth-intro">使用现有账号服务登录。账号校验、角色和权限均由后端负责。</p>
      <div class="auth-tabs" aria-label="账号操作">
        <button :class="{ active: mode === 'id' }" type="button" @click="selectMode('id')">账号密码</button>
        <button :class="{ active: mode === 'email' }" type="button" @click="selectMode('email')">
          邮箱登录
        </button>
        <button :class="{ active: mode === 'register' }" type="button" @click="selectMode('register')">
          注册
        </button>
      </div>
      <form class="auth-form" @submit.prevent="submit">
        <label v-if="mode === 'id' || mode === 'register' || mode === 'forgot'">
          <span>账号（6–10 位）</span>
          <span class="input-wrap"
            ><UserRound :size="17" /><input
              v-model.trim="id"
              autocomplete="username"
              minlength="6"
              maxlength="10"
              required
          /></span>
        </label>
        <label v-if="mode !== 'id'">
          <span>邮箱</span>
          <span class="input-wrap"
            ><AtSign :size="17" /><input
              v-model.trim="email"
              type="email"
              autocomplete="email"
              maxlength="100"
              required
          /></span>
        </label>
        <label v-if="mode === 'id'">
          <span>密码（6–20 位）</span>
          <span class="input-wrap"
            ><KeyRound :size="17" /><input
              v-model="password"
              type="password"
              autocomplete="current-password"
              minlength="6"
              maxlength="20"
              required
          /></span>
        </label>
        <label v-if="mode === 'register' || mode === 'forgot'">
          <span>{{ mode === 'register' ? '设置密码（6–20 位）' : '新密码（6–20 位）' }}</span>
          <span class="input-wrap"
            ><KeyRound :size="17" /><input
              v-model="newPassword"
              type="password"
              :autocomplete="mode === 'register' ? 'new-password' : 'new-password'"
              minlength="6"
              maxlength="20"
              required
          /></span>
        </label>
        <label v-if="mode === 'email' || mode === 'register' || mode === 'forgot'">
          <span>邮箱验证码</span>
          <span class="input-wrap code-wrap"
            ><Mail :size="17" /><input
              v-model.trim="code"
              inputmode="numeric"
              pattern="[0-9]{6}"
              maxlength="6"
              autocomplete="one-time-code"
              required
            /><button type="button" :disabled="sendingCode || cooldown > 0" @click="sendCode">
              {{ sendingCode ? '发送中…' : cooldown ? `${cooldown}s 后重发` : '发送验证码' }}
            </button></span
          >
        </label>
        <p v-if="error" class="form-message error-message" role="alert">{{ error }}</p>
        <p v-if="notice" class="form-message success-message" role="status">{{ notice }}</p>
        <button class="soft-button submit-button" type="submit" :disabled="busy">
          {{
            busy ? '正在提交…' : mode === 'register' ? '创建账号' : mode === 'forgot' ? '重置密码' : '登录'
          }}
        </button>
      </form>
      <button
        v-if="mode === 'id' || mode === 'email'"
        class="text-action"
        type="button"
        @click="selectMode('forgot')"
      >
        忘记密码？
      </button>
      <button v-if="mode === 'forgot'" class="text-action" type="button" @click="selectMode('id')">
        返回账号登录
      </button>
    </div>
  </section>
</template>

<style scoped>
.auth-shell {
  max-width: 720px;
  margin: clamp(18px, 5vh, 50px) auto;
  padding: 0 12px;
}
.auth-card {
  padding: clamp(24px, 5vw, 46px);
}
.back-link {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--muted);
  font-size: 14px;
  margin-bottom: 28px;
}
h1 {
  margin: 9px 0;
  font: 700 clamp(27px, 4vw, 36px)/1.25 var(--font-display);
}
.auth-intro {
  color: var(--muted);
  line-height: 1.8;
  margin: 0 0 23px;
}
.auth-tabs {
  display: flex;
  gap: 7px;
  flex-wrap: wrap;
  padding: 5px;
  border-radius: 12px;
  background: var(--accent-soft);
}
.auth-tabs button {
  flex: 1;
  min-width: 92px;
  padding: 9px 12px;
  border-radius: 9px;
  color: var(--subtle);
  font-size: 14px;
}
.auth-tabs button.active {
  background: var(--surface-solid);
  color: var(--accent);
  box-shadow: 0 3px 9px #273d4c1c;
}
.auth-form {
  display: grid;
  gap: 16px;
  margin-top: 23px;
}
.auth-form label {
  display: grid;
  gap: 7px;
  font-size: 14px;
  font-weight: 600;
}
.input-wrap {
  min-height: 46px;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 0 12px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: var(--surface-solid);
  color: var(--muted);
}
.input-wrap input {
  min-width: 0;
  flex: 1;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--ink);
  font-weight: 400;
}
.input-wrap:focus-within {
  outline: 3px solid #5d98b833;
  border-color: #5d98b8;
}
.code-wrap button {
  flex-shrink: 0;
  color: var(--accent);
  font-size: 13px;
  font-weight: 650;
}
.code-wrap button:disabled {
  opacity: 0.55;
}
.submit-button {
  width: 100%;
  min-height: 46px;
  margin-top: 3px;
}
.text-action {
  display: block;
  margin: 18px auto 0;
  color: var(--accent);
  font-size: 14px;
  text-decoration: underline;
  text-underline-offset: 4px;
}
.form-message {
  margin: 0;
  padding: 10px 12px;
  border-radius: 9px;
  font-size: 14px;
  line-height: 1.65;
}
.error-message {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 9%, transparent);
}
.success-message {
  color: var(--accent);
  background: var(--accent-soft);
}
</style>
