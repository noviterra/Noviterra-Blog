<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Bookmark, KeyRound, Plus, ShieldCheck, ThumbsUp, Trash2, UserRound } from '@lucide/vue'
import { articleManagementApi, fileApi, identityApi, userApi } from '@/services/api'
import { backendMessage, maxSelfLinks, selfLinkSchema, type SelfLink } from '@/services/backend'
import { errorMessage } from '@/services/http'
import type { Post } from '@/types/blog'
import { useAuthStore } from '@/stores/auth'
import { useOwnerStore } from '@/stores/owner'
import { useToastStore } from '@/stores/toast'
import { site } from '@/config/site'
import PostCard from '@/components/posts/PostCard.vue'
import { userRoleLabel, userRoleTone } from '@/utils/user'
import { replacedImageFilename } from '@/utils/url'

const auth = useAuthStore()
const owner = useOwnerStore()
const toast = useToastStore()
type Tab = 'profile' | 'password' | 'published' | 'liked' | 'collected'
const tab = ref<Tab>('profile')
const username = ref('')
const selectedAvatar = ref<File>()
const uploadedAvatarName = ref('')
const avatarPreview = ref('')
const age = ref(0)
const gender = ref(0)
const introduction = ref('')
const selfLinks = ref<SelfLink[]>([])
const profileBusy = ref(false)
const oldPassword = ref('')
const newPassword = ref('')
const recoveryCode = ref('')
const passwordMethod = ref<'id' | 'email'>('id')
const passwordBusy = ref(false)
const sendingCode = ref(false)
const codeCooldown = ref(0)
const list = ref<Post[]>([])
const listPage = ref(1)
const listHasMore = ref(false)
const listBusy = ref(false)
const error = ref('')
const roleLabel = computed(() => userRoleLabel(auth.user?.role))
const roleTone = computed(() => userRoleTone(auth.user?.role))
let cooldownTimer: ReturnType<typeof setInterval> | undefined

interface ProfileSnapshot {
  username: string
  age: number
  gender: number
  selfIntroduction: string
  selfLinks: SelfLink[]
}
const profileSnapshot = ref<ProfileSnapshot>({
  username: '',
  age: 0,
  gender: 0,
  selfIntroduction: '',
  selfLinks: [],
})
function currentProfileSnapshot(): ProfileSnapshot {
  return {
    username: username.value.trim(),
    age: age.value,
    gender: gender.value,
    selfIntroduction: introduction.value.trim(),
    selfLinks: selfLinks.value.map(({ link_name, link }) => ({
      link_name: link_name.trim(),
      link: link.trim(),
    })),
  }
}
function profileSnapshotsEqual(left: ProfileSnapshot, right: ProfileSnapshot): boolean {
  return (
    left.username === right.username &&
    left.age === right.age &&
    left.gender === right.gender &&
    left.selfIntroduction === right.selfIntroduction &&
    left.selfLinks.length === right.selfLinks.length &&
    left.selfLinks.every(
      (item, index) =>
        item.link_name === right.selfLinks[index]?.link_name && item.link === right.selfLinks[index]?.link,
    )
  )
}
function syncProfile() {
  const user = auth.user
  if (!user) return
  username.value = user.username
  age.value = user.age
  gender.value = user.gender
  introduction.value = user.selfIntroduction
  selfLinks.value = user.selfLinks.map((item) => ({ ...item }))
  profileSnapshot.value = currentProfileSnapshot()
}
watch(() => auth.user, syncProfile, { immediate: true })
onMounted(() => {
  if (auth.isAuthenticated && !auth.user) void auth.loadUser().catch(() => undefined)
})
onBeforeUnmount(() => {
  if (avatarPreview.value.startsWith('blob:')) URL.revokeObjectURL(avatarPreview.value)
})
function chooseAvatar(event: Event) {
  toast.success('')
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  if (!['image/jpeg', 'image/png'].includes(file.type)) {
    toast.fail('头像仅支持 JPG、JPEG 或 PNG。')
    input.value = ''
    return
  }
  if (file.size > 5 * 1024 * 1024) {
    toast.fail('头像文件不能超过 5MB。')
    input.value = ''
    return
  }
  if (avatarPreview.value.startsWith('blob:')) URL.revokeObjectURL(avatarPreview.value)
  selectedAvatar.value = file
  uploadedAvatarName.value = ''
  avatarPreview.value = URL.createObjectURL(file)
}
async function saveProfile() {
  if (username.value.trim().length < 2 || username.value.trim().length > 20) {
    toast.fail('昵称长度需要为 2 到 20 位。')
    return
  }
  if (!Number.isInteger(age.value) || age.value < 0 || age.value > 150) {
    toast.fail('年龄需要为 0 到 150 的整数。')
    return
  }
  if (introduction.value.length > 200) {
    toast.fail('个人介绍最多 200 个字符。')
    return
  }
  const nextProfile = currentProfileSnapshot()
  for (const [index, item] of nextProfile.selfLinks.entries()) {
    const result = selfLinkSchema.safeParse(item)
    if (!result.success) {
      toast.fail(`第 ${index + 1} 条个人链接：${result.error.issues[0]?.message}`)
      return
    }
  }
  const avatarChanged = Boolean(selectedAvatar.value)
  if (!avatarChanged && profileSnapshotsEqual(profileSnapshot.value, nextProfile)) {
    toast.success('保存完成。')
    return
  }
  const user = auth.user
  if (!user) {
    toast.fail('用户信息尚未加载完成，请稍后重试。')
    return
  }

  profileBusy.value = true
  try {
    let avatarName = uploadedAvatarName.value
    if (selectedAvatar.value && !avatarName) {
      avatarName = await fileApi.uploadImage('avatar', user.id, selectedAvatar.value)
      uploadedAvatarName.value = avatarName
    }
    const raw = await userApi.updateInfo({
      ...nextProfile,
      avatar: avatarName || undefined,
    })
    const previousAvatar = replacedImageFilename('avatar', user.avatar, avatarName, user.id)
    if (previousAvatar) {
      void fileApi.deleteImageFile('avatar', previousAvatar).catch(() => undefined)
    }
    await auth.loadUser()
    if (owner.profile?.id === user.id && auth.user) owner.profile.selfLinks = auth.user.selfLinks
    if (avatarPreview.value.startsWith('blob:')) URL.revokeObjectURL(avatarPreview.value)
    avatarPreview.value = ''
    selectedAvatar.value = undefined
    uploadedAvatarName.value = ''
    toast.success(backendMessage(raw, '个人资料已更新。'))
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    profileBusy.value = false
  }
}
async function changePassword() {
  toast.success('')
  if (newPassword.value.length < 6 || newPassword.value.length > 20) {
    toast.fail('新密码长度需要为 6 到 20 位。')
    return
  }
  if (passwordMethod.value === 'id' && (oldPassword.value.length < 6 || oldPassword.value.length > 20)) {
    toast.fail('当前密码长度需要为 6 到 20 位。')
    return
  }
  if (passwordMethod.value === 'email' && !/^\d{6}$/.test(recoveryCode.value)) {
    toast.fail('邮箱验证码为 6 位数字。')
    return
  }
  passwordBusy.value = true
  try {
    const raw =
      passwordMethod.value === 'id'
        ? await userApi.changePasswordById(oldPassword.value, newPassword.value)
        : await userApi.changePasswordByEmail(auth.user?.email ?? '', recoveryCode.value, newPassword.value)
    toast.success(backendMessage(raw, '密码已修改。'))
    oldPassword.value = ''
    newPassword.value = ''
    recoveryCode.value = ''
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    passwordBusy.value = false
  }
}
async function sendPasswordCode() {
  toast.success('')
  if (!auth.user?.email) {
    toast.fail('当前账号没有可用邮箱。')
    return
  }
  sendingCode.value = true
  try {
    const raw = await identityApi.sendVerificationCode(auth.user.email, 'change_password')
    toast.success(backendMessage(raw, '验证码已发送到账号邮箱。'))
    codeCooldown.value = 60
    cooldownTimer = setInterval(() => {
      codeCooldown.value -= 1
      if (!codeCooldown.value && cooldownTimer) {
        clearInterval(cooldownTimer)
        cooldownTimer = undefined
      }
    }, 1000)
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    sendingCode.value = false
  }
}
async function loadList(reset = true) {
  if (!auth.user) return
  if (reset) {
    listPage.value = 1
    list.value = []
  }
  listBusy.value = true
  error.value = ''
  try {
    const current = tab.value
    const records =
      current === 'published'
        ? await articleManagementApi.listByUser(auth.user.id, listPage.value, 9)
        : await articleManagementApi.listEngagement(
            auth.user.id,
            current === 'liked' ? 'like' : 'collect',
            listPage.value,
            9,
          )
    list.value = reset ? records.items : [...list.value, ...records.items]
    listHasMore.value = records.hasMore
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    listBusy.value = false
  }
}
watch(tab, (value) => {
  if (value === 'published' || value === 'liked' || value === 'collected') void loadList()
})
async function more() {
  listPage.value += 1
  await loadList(false)
}
</script>

<template>
  <div v-if="site.dataSource === 'demo'" class="glass-card account-shell">
    <h1>账号中心</h1>
    <p>当前为演示内容，登录后即可管理个人资料。</p>
  </div>
  <div v-else-if="!auth.isAuthenticated" class="glass-card account-shell">
    <h1>请先登录</h1>
    <p>登录后可以管理个人资料、查看发布文章和互动记录。</p>
    <RouterLink class="soft-button" to="/login">前往登录</RouterLink>
  </div>
  <div v-else class="account-layout">
    <aside class="glass-card account-menu">
      <div class="account-person">
        <img :src="auth.user?.avatar || '/media/useravatar/default.jpg'" alt="" width="68" height="68" />
        <strong>{{ auth.user?.username || '正在读取资料…' }}</strong>
        <span class="role-badge" :class="`is-${roleTone}`">{{ roleLabel }}</span>
        <small>账号 {{ auth.user?.id }}</small>
      </div>
      <button :class="{ active: tab === 'profile' }" @click="tab = 'profile'">
        <UserRound :size="16" />个人资料
      </button>
      <button :class="{ active: tab === 'password' }" @click="tab = 'password'">
        <KeyRound :size="16" />密码与安全
      </button>
      <button :class="{ active: tab === 'published' }" @click="tab = 'published'">
        <ShieldCheck :size="16" />我的文章
      </button>
      <button :class="{ active: tab === 'liked' }" @click="tab = 'liked'">
        <ThumbsUp :size="16" />点赞文章
      </button>
      <button :class="{ active: tab === 'collected' }" @click="tab = 'collected'">
        <Bookmark :size="16" />收藏文章
      </button>
      <RouterLink v-if="auth.isPublisher" to="/dashboard" class="soft-button management-link"
        >进入管理后台</RouterLink
      >
    </aside>
    <main class="glass-card account-content">
      <template v-if="tab === 'profile'">
        <h1>个人资料</h1>
        <form class="account-form" @submit.prevent="saveProfile">
          <label>昵称 <input v-model="username" minlength="2" maxlength="20" required /></label>
          <div class="avatar-editor">
            <img
              :src="avatarPreview || auth.user?.avatar || '/media/useravatar/default.jpg'"
              alt="当前头像"
            />
            <div>
              <strong>个人头像</strong>
              <p>支持 JPG、JPEG、PNG，文件不超过 5MB；选择后点击“保存资料”一并提交。</p>
              <input
                type="file"
                accept=".jpg,.jpeg,.png,image/jpeg,image/png"
                :disabled="profileBusy"
                @change="chooseAvatar"
              />
            </div>
          </div>
          <div class="form-row">
            <label>年龄 <input v-model.number="age" type="number" min="0" max="150" /></label>
            <label
              >性别
              <select v-model.number="gender">
                <option :value="0">未填写</option>
                <option :value="1">男</option>
                <option :value="2">女</option>
              </select></label
            >
          </div>
          <label>个人介绍 <textarea v-model="introduction" rows="4" maxlength="200" /></label>
          <fieldset class="link-editor" :disabled="profileBusy">
            <legend>个人链接</legend>
            <p>链接会公开显示在资料卡上，名称限 1～9 个字，最多添加 {{ maxSelfLinks }} 条。</p>
            <div v-for="(item, index) in selfLinks" :key="index" class="link-row">
              <input
                v-model="item.link_name"
                :aria-label="`第 ${index + 1} 条链接名称`"
                placeholder="链接名称"
                required
              />
              <input
                v-model="item.link"
                :aria-label="`第 ${index + 1} 条链接网址`"
                placeholder="https://example.com"
                inputmode="url"
                required
              />
              <button
                type="button"
                :aria-label="`删除第 ${index + 1} 条链接`"
                @click="selfLinks.splice(index, 1)"
              >
                <Trash2 :size="16" />
              </button>
            </div>
            <button
              v-if="selfLinks.length < maxSelfLinks"
              class="add-link"
              type="button"
              @click="selfLinks.push({ link_name: '', link: '' })"
            >
              <Plus :size="15" />添加链接
            </button>
          </fieldset>
          <button class="soft-button" :disabled="profileBusy">
            {{ profileBusy ? '保存中…' : '保存资料' }}
          </button>
        </form>
      </template>
      <template v-else-if="tab === 'password'">
        <h1>修改密码</h1>
        <div class="method-tabs">
          <button :class="{ active: passwordMethod === 'id' }" @click="passwordMethod = 'id'">
            当前密码验证</button
          ><button :class="{ active: passwordMethod === 'email' }" @click="passwordMethod = 'email'">
            邮箱验证码验证
          </button>
        </div>
        <form class="account-form" @submit.prevent="changePassword">
          <label v-if="passwordMethod === 'id'"
            >当前密码
            <input
              v-model="oldPassword"
              type="password"
              minlength="6"
              maxlength="20"
              autocomplete="current-password"
              required
          /></label>
          <template v-else>
            <label>账号邮箱 <input :value="auth.user?.email" type="email" readonly /></label>
            <label
              >验证码
              <span class="code-entry"
                ><input
                  v-model.trim="recoveryCode"
                  inputmode="numeric"
                  maxlength="6"
                  pattern="[0-9]{6}"
                  required
                /><button type="button" :disabled="sendingCode || codeCooldown > 0" @click="sendPasswordCode">
                  {{ sendingCode ? '发送中…' : codeCooldown ? `${codeCooldown}s` : '发送验证码' }}
                </button></span
              ></label
            >
          </template>
          <label
            >新密码
            <input
              v-model="newPassword"
              type="password"
              minlength="6"
              maxlength="20"
              autocomplete="new-password"
              required
          /></label>
          <button class="soft-button" :disabled="passwordBusy">
            {{ passwordBusy ? '提交中…' : '更新密码' }}
          </button>
        </form>
        <p class="section-note">修改密码后需要重新登录。</p>
      </template>
      <template v-else>
        <h1>{{ tab === 'published' ? '我的文章' : tab === 'liked' ? '点赞文章' : '收藏文章' }}</h1>
        <p v-if="error" class="message error" role="alert">{{ error }}</p>
        <div v-if="listBusy && !list.length" class="empty-state">正在读取记录…</div>
        <div v-else-if="!list.length" class="empty-state">暂无记录</div>
        <div v-else class="account-post-grid">
          <PostCard v-for="(post, index) in list" :key="post.id" :post="post" :index="index" compact />
        </div>
        <button v-if="listHasMore" class="soft-button" :disabled="listBusy" @click="more">
          {{ listBusy ? '读取中…' : '加载更多' }}
        </button>
      </template>
    </main>
  </div>
</template>

<style scoped>
.account-shell {
  max-width: 820px;
  margin: 25px auto;
  padding: clamp(24px, 5vw, 42px);
}
.account-layout {
  display: grid;
  grid-template-columns: 235px minmax(0, 1fr);
  gap: 20px;
  align-items: start;
}
.account-menu,
.account-content {
  padding: 22px;
}
.account-person {
  display: grid;
  justify-items: center;
  gap: 7px;
  padding-bottom: 19px;
  margin-bottom: 13px;
  border-bottom: 1px solid var(--border);
  text-align: center;
  overflow-wrap: anywhere;
}
.account-person img {
  border-radius: 50%;
  object-fit: cover;
  background: var(--accent-soft);
}
.account-person small {
  color: var(--muted);
  font-size: 12px;
}
.account-menu > button {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 11px;
  margin: 3px 0;
  border-radius: 9px;
  color: var(--subtle);
  text-align: left;
}
.account-menu > button.active,
.account-menu > button:hover {
  color: var(--accent);
  background: var(--accent-soft);
}
.management-link {
  width: 100%;
  margin-top: 14px;
}
.account-content h1 {
  margin: 6px 0 8px;
  font: 700 clamp(25px, 3vw, 32px)/1.3 var(--font-display);
}
.section-note {
  color: var(--muted);
  font-size: 14px;
  line-height: 1.8;
}
.account-form {
  display: grid;
  gap: 15px;
  max-width: 600px;
  margin-top: 21px;
}
.account-form label {
  display: grid;
  gap: 7px;
  font-size: 14px;
  font-weight: 600;
}
.account-form input,
.account-form select,
.account-form textarea,
.code-entry {
  min-height: 43px;
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--field-border);
  border-radius: 10px;
  background: var(--surface-solid);
  color: var(--ink);
}
.account-form textarea {
  resize: vertical;
}
.link-editor {
  display: grid;
  gap: 9px;
  min-width: 0;
  font-size: 14px;
}
.link-editor legend {
  font-weight: 600;
  margin-bottom: 5px;
}
.link-editor p {
  font-size: 13px;
  color: var(--muted);
}
.link-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 2fr) auto;
  gap: 8px;
}
.link-row input {
  min-width: 0;
}
.link-row button {
  color: var(--danger);
  padding: 10px;
}
.add-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  justify-self: start;
  padding: 5px 0;
  color: var(--accent);
}
.avatar-editor {
  display: grid;
  grid-template-columns: 88px minmax(0, 1fr);
  gap: 16px;
  align-items: start;
  padding: 14px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-solid) 72%, transparent);
}
.avatar-editor > img {
  width: 88px;
  height: 88px;
  border-radius: 50%;
  object-fit: cover;
  background: var(--accent-soft);
}
.avatar-editor > div {
  display: grid;
  gap: 9px;
  justify-items: start;
}
.avatar-editor p {
  margin: 0;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.7;
}
.avatar-editor input[type='file'] {
  padding: 7px;
  font-size: 13px;
}
.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.method-tabs {
  display: flex;
  gap: 8px;
  margin-top: 18px;
}
.method-tabs button {
  padding: 9px 12px;
  border-radius: 9px;
  background: var(--accent-soft);
  color: var(--subtle);
  font-size: 13px;
}
.method-tabs button.active {
  color: var(--accent);
  font-weight: 700;
}
.code-entry {
  display: flex;
  align-items: center;
  padding: 3px 10px;
}
.code-entry input {
  border: 0;
  padding-inline: 0;
  outline: 0;
}
.code-entry button {
  color: var(--accent);
  font-size: 13px;
  white-space: nowrap;
}
.message {
  padding: 10px 12px;
  margin-top: 15px;
  border-radius: 9px;
  line-height: 1.6;
  font-size: 14px;
}
.message.error {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 9%, transparent);
}
.message.success {
  color: var(--accent);
  background: var(--accent-soft);
}
.empty-state {
  padding: 30px 12px;
  color: var(--muted);
  text-align: center;
}
.account-post-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 15px;
  margin-top: 18px;
}
@media (max-width: 749px) {
  .account-layout {
    grid-template-columns: 1fr;
  }
  .account-menu {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 5px;
  }
  .account-person {
    grid-column: 1 / -1;
  }
  .management-link {
    grid-column: 1 / -1;
  }
  .account-post-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 480px) {
  .link-row {
    grid-template-columns: minmax(0, 1fr) auto;
  }
  .link-row button {
    grid-area: 1 / 2;
  }
  .link-row input:nth-child(2) {
    grid-column: 1 / -1;
  }
  .account-menu,
  .account-content {
    padding: 17px;
  }
  .form-row {
    grid-template-columns: 1fr;
  }
  .avatar-editor {
    grid-template-columns: 1fr;
    justify-items: center;
    text-align: center;
  }
  .avatar-editor > div {
    justify-items: center;
  }
}
</style>
