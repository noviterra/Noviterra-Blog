<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { KeyRound, ShieldCheck, UserRound } from '@lucide/vue'
import { articleManagementApi, identityApi, userApi } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import type { Post } from '@/types/blog'
import { useAuthStore } from '@/stores/auth'
import { formatDate } from '@/utils/format'
import { site } from '@/config/site'

const auth = useAuthStore()
type Tab = 'profile' | 'password' | 'published' | 'liked' | 'collected'
const tab = ref<Tab>('profile')
const username = ref('')
const selectedAvatar = ref<File>()
const avatarPreview = ref('')
const avatarBusy = ref(false)
const age = ref(0)
const gender = ref(0)
const introduction = ref('')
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
const notice = ref('')
const roleLabel = computed(() =>
  auth.user?.role === 2 ? '超级管理员' : auth.user?.role === 1 ? '内容管理员' : '普通用户',
)
let cooldownTimer: ReturnType<typeof setInterval> | undefined

function syncProfile() {
  const user = auth.user
  if (!user) return
  username.value = user.username
  age.value = user.age
  gender.value = user.gender
  introduction.value = user.selfIntroduction
}
watch(() => auth.user, syncProfile, { immediate: true })
onMounted(() => {
  if (auth.isAuthenticated && !auth.user) void auth.loadUser().catch(() => undefined)
})
onBeforeUnmount(() => {
  if (avatarPreview.value.startsWith('blob:')) URL.revokeObjectURL(avatarPreview.value)
})
function chooseAvatar(event: Event) {
  error.value = ''
  notice.value = ''
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  if (!['image/jpeg', 'image/png'].includes(file.type)) {
    error.value = '头像仅支持 JPG、JPEG 或 PNG。'
    input.value = ''
    return
  }
  if (file.size > 5 * 1024 * 1024) {
    error.value = '头像文件不能超过 5MB。'
    input.value = ''
    return
  }
  if (avatarPreview.value.startsWith('blob:')) URL.revokeObjectURL(avatarPreview.value)
  selectedAvatar.value = file
  avatarPreview.value = URL.createObjectURL(file)
}
async function uploadAvatar() {
  if (!selectedAvatar.value) {
    error.value = '请选择头像图片。'
    return
  }
  error.value = ''
  notice.value = ''
  avatarBusy.value = true
  try {
    const raw = await userApi.updateAvatar(selectedAvatar.value)
    await auth.loadUser()
    if (avatarPreview.value.startsWith('blob:')) URL.revokeObjectURL(avatarPreview.value)
    avatarPreview.value = ''
    selectedAvatar.value = undefined
    notice.value = backendMessage(raw, '头像已更新。')
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    avatarBusy.value = false
  }
}
async function saveProfile() {
  error.value = ''
  notice.value = ''
  if (username.value.trim().length < 2 || username.value.trim().length > 20) {
    error.value = '昵称长度需要为 2 到 20 位。'
    return
  }
  if (!Number.isInteger(age.value) || age.value < 0 || age.value > 150) {
    error.value = '年龄需要为 0 到 150 的整数。'
    return
  }
  if (introduction.value.length > 200) {
    error.value = '个人介绍最多 200 个字符。'
    return
  }
  profileBusy.value = true
  try {
    const raw = await userApi.updateInfo({
      username: username.value.trim(),
      age: age.value,
      gender: gender.value,
      selfIntroduction: introduction.value.trim(),
    })
    await auth.loadUser()
    notice.value = backendMessage(raw, '个人资料已更新。')
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    profileBusy.value = false
  }
}
async function changePassword() {
  error.value = ''
  notice.value = ''
  if (newPassword.value.length < 6 || newPassword.value.length > 20) {
    error.value = '新密码长度需要为 6 到 20 位。'
    return
  }
  if (passwordMethod.value === 'id' && (oldPassword.value.length < 6 || oldPassword.value.length > 20)) {
    error.value = '当前密码长度需要为 6 到 20 位。'
    return
  }
  if (passwordMethod.value === 'email' && !/^\d{6}$/.test(recoveryCode.value)) {
    error.value = '邮箱验证码为 6 位数字。'
    return
  }
  passwordBusy.value = true
  try {
    const raw =
      passwordMethod.value === 'id'
        ? await userApi.changePasswordById(oldPassword.value, newPassword.value)
        : await userApi.changePasswordByEmail(auth.user?.email ?? '', recoveryCode.value, newPassword.value)
    notice.value = backendMessage(raw, '密码已修改。')
    oldPassword.value = ''
    newPassword.value = ''
    recoveryCode.value = ''
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    passwordBusy.value = false
  }
}
async function sendPasswordCode() {
  error.value = ''
  notice.value = ''
  if (!auth.user?.email) {
    error.value = '当前账号没有可用邮箱。'
    return
  }
  sendingCode.value = true
  try {
    const raw = await identityApi.sendVerificationCode(auth.user.email, 'change_password')
    notice.value = backendMessage(raw, '验证码已发送到账号邮箱。')
    codeCooldown.value = 60
    cooldownTimer = setInterval(() => {
      codeCooldown.value -= 1
      if (!codeCooldown.value && cooldownTimer) {
        clearInterval(cooldownTimer)
        cooldownTimer = undefined
      }
    }, 1000)
  } catch (cause) {
    error.value = errorMessage(cause)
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
    list.value = reset ? records : [...list.value, ...records]
    listHasMore.value = records.length === 9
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
    <p>演示模式保持原有展示内容。切换到 API 数据源后可使用后端账号服务。</p>
  </div>
  <div v-else-if="!auth.isAuthenticated" class="glass-card account-shell">
    <h1>请先登录</h1>
    <p>登录后可以管理个人资料、查看发布文章和互动记录。</p>
    <RouterLink class="soft-button" to="/login">前往登录</RouterLink>
  </div>
  <div v-else class="account-layout">
    <aside class="glass-card account-menu">
      <div class="account-person">
        <img :src="auth.user?.avatar || '/images/avatar.svg'" alt="" width="68" height="68" />
        <strong>{{ auth.user?.username || '正在读取资料…' }}</strong>
        <span>{{ roleLabel }}</span>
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
      <button :class="{ active: tab === 'liked' }" @click="tab = 'liked'">点赞文章</button>
      <button :class="{ active: tab === 'collected' }" @click="tab = 'collected'">收藏文章</button>
      <RouterLink v-if="auth.isPublisher" to="/manage" class="soft-button management-link"
        >打开内容管理</RouterLink
      >
    </aside>
    <main class="glass-card account-content">
      <template v-if="tab === 'profile'">
        <span class="eyebrow">YOUR PROFILE</span>
        <h1>个人资料</h1>
        <p class="section-note">资料字段与后端 UserInfo DTO 对齐；账号、角色与邮箱由后端控制。</p>
        <form class="account-form" @submit.prevent="saveProfile">
          <label>昵称 <input v-model="username" minlength="2" maxlength="20" required /></label>
          <div class="avatar-editor">
            <img :src="avatarPreview || auth.user?.avatar || '/images/avatar.svg'" alt="当前头像" />
            <div>
              <strong>个人头像</strong>
              <p>支持 JPG、JPEG、PNG，文件不超过 5MB，上传后自动规范化为 JPEG。</p>
              <input
                type="file"
                accept=".jpg,.jpeg,.png,image/jpeg,image/png"
                :disabled="avatarBusy"
                @change="chooseAvatar"
              />
              <button
                type="button"
                class="soft-button"
                :disabled="avatarBusy || !selectedAvatar"
                @click="uploadAvatar"
              >
                {{ avatarBusy ? '上传中…' : '上传头像' }}
              </button>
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
          <button class="soft-button" :disabled="profileBusy">
            {{ profileBusy ? '保存中…' : '保存资料' }}
          </button>
        </form>
      </template>
      <template v-else-if="tab === 'password'">
        <span class="eyebrow">ACCOUNT SECURITY</span>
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
        <p class="section-note">修改密码后，其他会话是否失效由后端令牌策略决定。</p>
      </template>
      <template v-else>
        <span class="eyebrow">YOUR READING HISTORY</span>
        <h1>{{ tab === 'published' ? '我的文章' : tab === 'liked' ? '点赞文章' : '收藏文章' }}</h1>
        <p class="section-note">
          记录由后端按用户 ID 查询。当前接口不返回总数，因此只在满页时提供“加载更多”。
        </p>
        <p v-if="error" class="message error" role="alert">{{ error }}</p>
        <div v-if="listBusy && !list.length" class="empty-state">正在读取记录…</div>
        <div v-else-if="!list.length" class="empty-state">暂无记录</div>
        <ul v-else class="post-list">
          <li v-for="post in list" :key="post.id">
            <RouterLink :to="`/posts/${post.id}`"
              ><strong>{{ post.title }}</strong
              ><span>{{ formatDate(post.publishedAt) }} · {{ post.tags.join(' / ') }}</span></RouterLink
            >
          </li>
        </ul>
        <button v-if="listHasMore" class="soft-button" :disabled="listBusy" @click="more">
          {{ listBusy ? '读取中…' : '加载更多' }}
        </button>
      </template>
      <p v-if="error && (tab === 'profile' || tab === 'password')" class="message error" role="alert">
        {{ error }}
      </p>
      <p v-if="notice" class="message success" role="status">{{ notice }}</p>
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
.account-person span,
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
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-solid);
  color: var(--ink);
}
.account-form textarea {
  resize: vertical;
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
.post-list {
  display: grid;
  gap: 8px;
  padding: 0;
  list-style: none;
}
.post-list li {
  padding: 13px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: color-mix(in srgb, var(--surface-solid) 68%, transparent);
}
.post-list a {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}
.post-list span {
  color: var(--muted);
  font-size: 12px;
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
}
@media (max-width: 480px) {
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
