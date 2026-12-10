<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { BellRing, CheckCircle2, LogIn, Mail, Rss, ShieldCheck, Sparkles } from '@lucide/vue'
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
  <div class="subscription-page stack">
    <section class="subscribe-hero glass-card">
      <div class="hero-icon"><BellRing :size="34" /></div>
      <span class="eyebrow">STAY IN TOUCH</span>
      <h1>让新故事，轻轻抵达</h1>
      <p>订阅只用于站点更新通知。重复订阅是安全的，退订会删除后端订阅记录。</p>
      <div class="hero-dots" aria-hidden="true"><span /><span /><span /></div>
    </section>

    <div class="subscription-grid">
      <section class="mail-card glass-card" aria-labelledby="mail-title">
        <header>
          <span class="icon-wrap"><Mail :size="19" /></span>
          <div>
            <h2 id="mail-title">邮件订阅</h2>
            <p>使用账号已验证的邮箱</p>
          </div>
        </header>
        <div v-if="!auth.isAuthenticated" class="login-state">
          <LogIn :size="24" />
          <p>登录后可以订阅或退订。</p>
          <RouterLink class="soft-button" :to="{ path: '/login', query: { redirect: '/explore/subscribe' } }">
            前往登录
          </RouterLink>
        </div>
        <form v-else @submit.prevent="submit('subscribe')">
          <label for="subscribe-email">订阅邮箱</label>
          <div class="email-field">
            <Mail :size="15" />
            <input
              id="subscribe-email"
              v-model.trim="email"
              type="email"
              autocomplete="email"
              maxlength="254"
              required
            />
          </div>
          <div class="subscription-actions">
            <button class="soft-button" type="submit" :disabled="Boolean(busy)">
              <BellRing :size="14" />{{ busy === 'subscribe' ? '订阅中…' : '订阅更新' }}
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
          <CheckCircle2 :size="15" />{{ notice }}
        </p>
      </section>

      <aside class="subscription-info">
        <section class="info-card glass-card">
          <Rss :size="21" />
          <div>
            <h2>RSS 阅读</h2>
            <p>当前后端未提供正式 Feed 地址，前端不伪造订阅链接。</p>
          </div>
        </section>
        <section class="info-card glass-card">
          <ShieldCheck :size="21" />
          <div>
            <h2>隐私说明</h2>
            <p>{{ privacy }}</p>
          </div>
        </section>
        <p class="spark-note"><Sparkles :size="13" /> 不频繁打扰，只分享值得记录的时刻。</p>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.subscription-page {
  max-width: 980px;
  margin-inline: auto;
}
.subscribe-hero {
  position: relative;
  overflow: hidden;
  padding: clamp(28px, 5vw, 54px);
  background:
    radial-gradient(
      circle at 85% 20%,
      color-mix(in srgb, var(--secondary) 27%, transparent),
      transparent 30%
    ),
    linear-gradient(
      135deg,
      color-mix(in srgb, var(--surface-solid) 85%, transparent),
      color-mix(in srgb, var(--accent-soft) 62%, transparent)
    );
}
.hero-icon {
  display: grid;
  place-items: center;
  width: 64px;
  height: 64px;
  margin-bottom: 22px;
  border-radius: 22px;
  color: #fff;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
  box-shadow: 0 15px 34px color-mix(in srgb, var(--accent) 25%, transparent);
}
.subscribe-hero h1 {
  margin: 7px 0 10px;
  font: 760 clamp(30px, 5vw, 48px)/1.16 var(--font-display);
  letter-spacing: -0.035em;
}
.subscribe-hero > p {
  max-width: 620px;
  margin: 0;
  color: var(--muted);
  line-height: 1.9;
}
.hero-dots {
  position: absolute;
  right: 40px;
  bottom: 34px;
  display: flex;
  gap: 8px;
}
.hero-dots span {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--accent);
  animation: dot-bounce 1.8s ease-in-out infinite;
}
.hero-dots span:nth-child(2) {
  animation-delay: 0.2s;
  background: var(--secondary);
}
.hero-dots span:nth-child(3) {
  animation-delay: 0.4s;
  opacity: 0.5;
}
.subscription-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(260px, 0.75fr);
  gap: 18px;
}
.mail-card {
  padding: clamp(20px, 3vw, 30px);
}
.mail-card header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 19px;
  border-bottom: 1px solid var(--border);
}
.icon-wrap {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 13px;
  color: var(--accent);
  background: var(--accent-soft);
}
.mail-card h2,
.info-card h2 {
  margin: 0;
  font: 700 18px/1.35 var(--font-display);
}
.mail-card header p,
.info-card p {
  margin: 4px 0 0;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.75;
}
.mail-card form {
  display: grid;
  gap: 10px;
  margin-top: 20px;
}
.mail-card label {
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
  border: 1px solid var(--border);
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
.subscription-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 4px;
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
  display: grid;
  justify-items: center;
  gap: 10px;
  padding: 36px 0 12px;
  color: var(--muted);
  text-align: center;
}
.subscription-info {
  display: grid;
  align-content: start;
  gap: 14px;
}
.info-card {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 20px;
}
.info-card > svg {
  color: var(--secondary);
}
.spark-note {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--muted);
  font-size: 11px;
}
.form-message {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 12px;
  margin: 13px 0 0;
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
@keyframes dot-bounce {
  50% {
    transform: translateY(-6px);
  }
}
@media (max-width: 720px) {
  .subscription-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .hero-dots {
    display: none;
  }
}
</style>
