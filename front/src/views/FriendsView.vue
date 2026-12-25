<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowUpRight, Link2, LogIn, Send, Sparkles, X } from '@lucide/vue'
import FriendMarquee from '@/components/story/FriendMarquee.vue'
import { fileApi, siteApi } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import type { FriendSite } from '@/types/blog'

const auth = useAuthStore()
const toast = useToastStore()
const siteUrl = 'https://noviterra.top'
const siteLogo = `${siteUrl}/static/friendlink/noviterra_default_logo.jpg`

/** 友链不再直连：新标签页直接加载独立静态动画页，不经过 Vue 应用壳。 */
function jumpHref(friend: FriendSite) {
  const params = new URLSearchParams({ to: friend.link, name: friend.name })
  return `${import.meta.env.BASE_URL}jump.html?${params}`
}
const friends = ref<FriendSite[]>([])
const loading = ref(false)
const loadError = ref('')
const applicationDialog = ref<HTMLDialogElement>()
const link = ref('')
const linkName = ref('')
const logoFile = ref<File>()
const logoPreview = ref('')
const logoInput = ref<HTMLInputElement>()
const description = ref('')
const email = ref('')
const busy = ref(false)
const formError = ref('')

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
onBeforeUnmount(clearLogo)

function openApplication() {
  applicationDialog.value?.showModal()
}

function closeApplication() {
  applicationDialog.value?.close()
}

function clearLogo() {
  if (logoPreview.value) URL.revokeObjectURL(logoPreview.value)
  logoFile.value = undefined
  logoPreview.value = ''
}

function chooseLogo(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  clearLogo()
  formError.value = ''
  if (!file) return
  if (!['image/jpeg', 'image/png'].includes(file.type)) {
    formError.value = '网站 Logo 仅支持 JPG、JPEG 或 PNG。'
    input.value = ''
    return
  }
  if (file.size > 5 * 1024 * 1024) {
    formError.value = '网站 Logo 不能超过 5MB。'
    input.value = ''
    return
  }
  logoFile.value = file
  logoPreview.value = URL.createObjectURL(file)
}

async function apply() {
  if (busy.value || !auth.isAuthenticated) return
  formError.value = ''
  const operatorId = auth.user?.id
  if (!operatorId) {
    formError.value = '用户信息尚未加载完成，请稍后重试。'
    return
  }
  if (linkName.value.trim().length > 10) {
    formError.value = '站点名称最多 10 个字符。'
    return
  }
  if (description.value.trim().length > 30) {
    formError.value = '站点简介最多 30 个字符。'
    return
  }
  if (!logoFile.value) {
    formError.value = '请上传网站 Logo 图片。'
    return
  }
  busy.value = true
  try {
    // logo先经file服务上传 申请请求只携带返回的文件名
    const logoName = await fileApi.uploadImage('friendlink', operatorId, logoFile.value)
    const raw = await siteApi.applyFriendLink({
      link: link.value.trim(),
      link_name: linkName.value.trim(),
      self_information: description.value.trim(),
      email: email.value.trim(),
      logo: logoName,
    })
    link.value = ''
    linkName.value = ''
    clearLogo()
    if (logoInput.value) logoInput.value.value = ''
    description.value = ''
    closeApplication()
    toast.success(backendMessage(raw, '友链申请已提交，等待审核。'))
  } catch (cause) {
    formError.value = errorMessage(cause)
    if (!applicationDialog.value?.open) toast.fail(formError.value)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="friends-page stack">
    <FriendMarquee :friends="friends">
      <button class="soft-button" type="button" aria-haspopup="dialog" @click="openApplication">
        <Link2 :size="16" aria-hidden="true" />申请交互友链
      </button>
    </FriendMarquee>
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

    <dialog
      ref="applicationDialog"
      class="application-panel glass-card"
      aria-labelledby="apply-title"
      @click.self="closeApplication"
    >
      <div class="application-content">
        <header>
          <h2 id="apply-title"><Link2 :size="20" aria-hidden="true" />申请交换友链</h2>
          <button
            class="icon-button"
            type="button"
            aria-label="关闭友链申请"
            autofocus
            @click="closeApplication"
          >
            <X :size="18" aria-hidden="true" />
          </button>
        </header>
        <section class="site-info" aria-labelledby="friend-site-info-title">
          <h3 id="friend-site-info-title">本站信息</h3>
          <dl>
            <dt>站点名称</dt>
            <dd>Noviterra</dd>
            <dt>站点地址</dt>
            <dd>
              <a :href="siteUrl" target="_blank" rel="noopener">{{ siteUrl }}</a>
            </dd>
            <dt>站点 Logo</dt>
            <dd>
              <a :href="siteLogo" target="_blank" rel="noopener">{{ siteLogo }}</a>
            </dd>
            <dt>站点描述</dt>
            <dd>go go go</dd>
          </dl>
        </section>
        <div v-if="!auth.isAuthenticated" class="login-prompt">
          <RouterLink class="soft-button" :to="{ path: '/login', query: { redirect: '/explore/friends' } }">
            <LogIn :size="16" aria-hidden="true" />登录后申请
          </RouterLink>
        </div>
        <form v-else @submit.prevent="apply">
          <fieldset :disabled="busy">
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
          </fieldset>
          <p v-if="formError" class="form-message error" role="alert">{{ formError }}</p>
        </form>
      </div>
    </dialog>
  </div>
</template>

<style scoped>
.friends-page {
  max-width: 1050px;
  margin-inline: auto;
}
.friend-directory {
  padding: clamp(20px, 3vw, 30px);
}
.friend-directory header,
.application-content > header {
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
.application-content h2 {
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
:global(body:has(.application-panel[open])) {
  overflow: hidden;
}
.application-panel {
  width: min(660px, calc(100% - 28px));
  max-height: calc(100dvh - 28px);
  margin: auto;
  padding: 0;
  overflow: auto;
  overscroll-behavior: contain;
  color: var(--ink);
  background: var(--surface-solid);
}
.application-panel::backdrop {
  background: rgb(17 31 52 / 48%);
}
.application-content {
  padding: clamp(16px, 3vw, 28px);
}
.application-content h2 {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
}
.application-content h2 svg {
  color: var(--accent);
}
.site-info {
  margin-top: 16px;
  padding: clamp(12px, 2vw, 18px);
  border: 1px solid var(--border);
  border-radius: 14px;
  background: color-mix(in srgb, var(--accent-soft) 45%, var(--surface-solid));
}
.site-info h3 {
  margin: 0 0 9px;
  font-size: 16px;
}
.site-info dl {
  display: grid;
  grid-template-columns: max-content minmax(0, 1fr);
  gap: 6px 13px;
  margin: 0;
  font-size: 14px;
}
.site-info dt {
  color: var(--muted);
}
.site-info dd {
  margin: 0;
  overflow-wrap: anywhere;
}
.site-info a {
  color: var(--accent);
  text-decoration: underline;
  text-underline-offset: 2px;
}
.application-panel fieldset {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  min-inline-size: 0;
  padding: 0;
  margin: 18px 0 0;
  border: 0;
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
  align-self: end;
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
@media (max-width: 680px) {
  .friend-list {
    grid-template-columns: minmax(0, 1fr);
  }
  .friend-logo {
    width: 68px;
    height: 46px;
  }
}
@media (max-width: 500px) {
  .application-panel fieldset {
    grid-template-columns: minmax(0, 1fr);
  }
  .application-panel label:nth-of-type(3),
  .application-panel label:nth-of-type(4) {
    grid-column: auto;
  }
}
</style>
