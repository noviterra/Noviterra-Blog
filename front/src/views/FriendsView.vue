<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowUpRight, Link2, LogIn, Send, Sparkles, UsersRound } from '@lucide/vue'
import FriendMarquee from '@/components/story/FriendMarquee.vue'
import { fileApi, siteApi } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'
import type { FriendSite } from '@/data/site-content'

const auth = useAuthStore()
const router = useRouter()

/** 友链不再直连：先在新标签页打开中转页，播完出发动画再由它驶向对方站点 */
function jumpHref(friend: FriendSite) {
  return router.resolve({ name: 'friend-jump', query: { to: friend.link, name: friend.name } }).href
}
const friends = ref<FriendSite[]>([])
const loading = ref(false)
const loadError = ref('')
const link = ref('')
const linkName = ref('')
const logoFile = ref<File>()
const logoPreview = ref('')
const logoInput = ref<HTMLInputElement>()
const description = ref('')
const email = ref('')
const busy = ref(false)
const error = ref('')
const notice = ref('')

async function loadFriends() {
  loading.value = true
  loadError.value = ''
  try {
    friends.value = await siteApi.friendLinks()
  } catch (cause) {
    loadError.value = errorMessage(cause)
  } finally {
    loading.value = false
  }
}

watch(
  () => auth.user,
  (user) => {
    if (user && !email.value) email.value = user.email
  },
  { immediate: true },
)
onMounted(() => {
  void loadFriends()
  if (auth.isAuthenticated && !auth.user) void auth.loadUser().catch(() => undefined)
})
onBeforeUnmount(() => {
  if (logoPreview.value.startsWith('blob:')) URL.revokeObjectURL(logoPreview.value)
})

function chooseLogo(event: Event) {
  error.value = ''
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) {
    logoFile.value = undefined
    return
  }
  if (!['image/jpeg', 'image/png'].includes(file.type)) {
    error.value = '网站 Logo 仅支持 JPG、JPEG 或 PNG。'
    input.value = ''
    return
  }
  if (file.size > 5 * 1024 * 1024) {
    error.value = '网站 Logo 不能超过 5MB。'
    input.value = ''
    return
  }
  if (logoPreview.value.startsWith('blob:')) URL.revokeObjectURL(logoPreview.value)
  logoFile.value = file
  logoPreview.value = URL.createObjectURL(file)
}

async function apply() {
  error.value = ''
  notice.value = ''
  if (!auth.isAuthenticated) {
    error.value = '请先登录，再提交友链申请。'
    return
  }
  if (linkName.value.trim().length > 10) {
    error.value = '站点名称最多 10 个字符。'
    return
  }
  if (description.value.trim().length > 30) {
    error.value = '站点简介最多 30 个字符。'
    return
  }
  if (!logoFile.value) {
    error.value = '请上传网站 Logo 图片。'
    return
  }
  busy.value = true
  try {
    // logo先经file服务上传 申请请求只携带返回的文件名
    const logoName = await fileApi.uploadImage('friendlink', linkName.value.trim(), logoFile.value)
    const raw = await siteApi.applyFriendLink({
      link: link.value.trim(),
      link_name: linkName.value.trim(),
      self_information: description.value.trim(),
      email: email.value.trim(),
      logo: logoName,
    })
    notice.value = backendMessage(raw, '友链申请已提交，等待审核。')
    link.value = ''
    linkName.value = ''
    logoFile.value = undefined
    if (logoPreview.value.startsWith('blob:')) URL.revokeObjectURL(logoPreview.value)
    logoPreview.value = ''
    if (logoInput.value) logoInput.value.value = ''
    description.value = ''
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="friends-page stack">
    <section class="friends-hero glass-card">
      <div>
        <h1>友情链接</h1>
        <p>开往不同的小岛</p>
      </div>
      <div class="hero-badge">
        <UsersRound :size="29" /><strong>{{ friends.length }}</strong
        ><span>位邻居</span>
      </div>
    </section>

    <FriendMarquee v-if="friends.length" :friends="friends" />
    <section class="friend-directory glass-card" aria-labelledby="friend-list-title">
      <header>
        <div>
          <h2 id="friend-list-title">邻居名录</h2>
        </div>
        <span v-if="loading">正在读取…</span>
      </header>
      <p v-if="loadError" class="form-message error" role="alert">{{ loadError }}</p>
      <div v-else-if="!loading && !friends.length" class="empty-friends">
        <Sparkles :size="28" />
        <p>还没有审核通过的友链。</p>
      </div>
      <ul v-else class="friend-list">
        <li v-for="friend in friends" :key="friend.id">
          <img
            :src="friend.logo || '/images/avatar.svg'"
            :alt="`${friend.name} Logo`"
            class="friend-logo"
            width="76"
            height="52"
            loading="lazy"
          />
          <div>
            <a v-if="friend.link" :href="jumpHref(friend)" target="_blank" rel="noopener noreferrer">
              {{ friend.name }} <ArrowUpRight :size="13" />
            </a>
            <strong v-else>{{ friend.name }}</strong>
            <p>{{ friend.description || '一位安静写字的朋友。' }}</p>
          </div>
        </li>
      </ul>
    </section>

    <section class="application-panel glass-card" aria-labelledby="apply-title">
      <header>
        <div>
          <h2 id="apply-title">申请交换友链</h2>
        </div>
        <Link2 :size="24" />
      </header>
      <p>需要登录；申请会保存 Logo、站点简介和联系邮箱，并进入审核状态。</p>
      <div v-if="!auth.isAuthenticated" class="login-prompt">
        <LogIn :size="20" />
        <RouterLink class="soft-button" :to="{ path: '/login', query: { redirect: '/explore/friends' } }">
          登录后申请
        </RouterLink>
      </div>
      <form v-else @submit.prevent="apply">
        <label>站点名称<input v-model.trim="linkName" maxlength="10" required /></label>
        <label>站点地址<input v-model.trim="link" type="url" maxlength="255" required /></label>
        <label>
          网站 Logo
          <span class="logo-upload">
            <img v-if="logoPreview" :src="logoPreview" alt="Logo 预览" />
            <span v-else class="logo-placeholder">LOGO</span>
            <input
              ref="logoInput"
              type="file"
              accept=".jpg,.jpeg,.png,image/jpeg,image/png"
              required
              @change="chooseLogo"
            />
          </span>
          <small>支持 JPG、PNG，最大 5MB。</small>
        </label>
        <label>站点简介<textarea v-model.trim="description" rows="2" maxlength="30" required /></label>
        <label>联系邮箱<input v-model.trim="email" type="email" maxlength="100" required /></label>
        <button class="soft-button" type="submit" :disabled="busy">
          <Send :size="14" />{{ busy ? '提交中…' : '提交友链申请' }}
        </button>
      </form>
      <p v-if="error" class="form-message error" role="alert">{{ error }}</p>
      <p v-if="notice" class="form-message success" role="status">{{ notice }}</p>
    </section>
  </div>
</template>

<style scoped>
.friends-page {
  max-width: 1050px;
  margin-inline: auto;
}
.friends-hero {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 24px;
  padding: clamp(27px, 5vw, 50px);
  background:
    radial-gradient(
      circle at 82% 24%,
      color-mix(in srgb, var(--secondary) 22%, transparent),
      transparent 28%
    ),
    var(--surface);
}
.friends-hero h1 {
  margin: 7px 0 10px;
  font: 760 clamp(31px, 5vw, 48px)/1.14 var(--font-display);
  letter-spacing: -0.035em;
}
.friends-hero p {
  max-width: 640px;
  margin: 0;
  color: var(--muted);
  line-height: 1.85;
}
.hero-badge {
  display: grid;
  justify-items: center;
  flex: 0 0 auto;
  min-width: 122px;
  padding: 19px;
  border-radius: 24px;
  color: var(--accent);
  background: color-mix(in srgb, var(--accent-soft) 70%, transparent);
}
.hero-badge strong {
  margin-top: 5px;
  font-size: 31px;
  font-weight: 350;
}
.hero-badge span {
  color: var(--muted);
  font-size: 12px;
}
.friend-directory,
.application-panel {
  padding: clamp(20px, 3vw, 30px);
}
.friend-directory header,
.application-panel header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}
.friend-directory header > span {
  color: var(--muted);
  font-size: 12px;
}
.friend-directory h2,
.application-panel h2 {
  margin: 5px 0 0;
  font: 700 24px/1.35 var(--font-display);
}
.friend-list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 11px;
  padding: 0;
  margin: 19px 0 0;
  list-style: none;
}
.friend-list li {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 13px;
  border: 1px solid var(--border);
  border-radius: 16px;
  background: color-mix(in srgb, var(--surface-solid) 75%, transparent);
}
.friend-logo {
  flex: 0 0 auto;
  width: 76px;
  height: 52px;
  padding: 5px;
  border: 1px solid var(--border);
  border-radius: 13px;
  object-fit: contain;
  background: color-mix(in srgb, var(--surface-solid) 88%, transparent);
}
.friend-list a {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-weight: 700;
}
.friend-list a:hover {
  color: var(--accent);
}
.friend-list p {
  margin: 4px 0 0;
  color: var(--muted);
  font-size: 12px;
}
.empty-friends {
  display: grid;
  justify-items: center;
  gap: 8px;
  padding: 46px 0 18px;
  color: var(--muted);
}
.application-panel > p {
  color: var(--muted);
  line-height: 1.8;
}
.application-panel form {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  margin-top: 18px;
}
.application-panel label {
  display: grid;
  gap: 7px;
  font-size: 13px;
  font-weight: 650;
}
.application-panel label:nth-of-type(3),
.application-panel label:nth-of-type(4) {
  grid-column: 1 / -1;
}
.application-panel input,
.application-panel textarea {
  width: 100%;
  min-height: 43px;
  padding: 10px 12px;
  border: 1px solid var(--field-border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-solid) 82%, transparent);
  color: var(--ink);
}
.logo-upload {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px;
  border: 1px dashed var(--border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-solid) 72%, transparent);
}
.logo-upload img,
.logo-placeholder {
  flex: 0 0 auto;
  width: 54px;
  height: 54px;
  border-radius: 12px;
  object-fit: cover;
  background: var(--accent-soft);
}
.logo-placeholder {
  display: grid;
  place-items: center;
  color: var(--accent);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.08em;
}
.logo-upload input {
  min-width: 0;
  padding: 0;
  border: 0;
  background: transparent;
}
.application-panel textarea {
  resize: vertical;
}
.application-panel form .soft-button {
  justify-self: start;
}
.login-prompt {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 18px;
}
.form-message {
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
@media (max-width: 680px) {
  .friends-hero {
    align-items: flex-start;
    flex-direction: column;
  }
  .friend-list,
  .application-panel form {
    grid-template-columns: minmax(0, 1fr);
  }
  .friend-logo {
    width: 68px;
    height: 46px;
  }
  .application-panel label:nth-of-type(3),
  .application-panel label:nth-of-type(4) {
    grid-column: auto;
  }
}
</style>
