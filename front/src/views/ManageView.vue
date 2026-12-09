<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Archive, FilePenLine, Plus, UserRound, Megaphone, Bot } from '@lucide/vue'
import { articleManagementApi, noticeApi, siteApi, userApi } from '@/services/api'
import { backendMessage, type UserInfo } from '@/services/backend'
import { errorMessage } from '@/services/http'
import type { Post } from '@/types/blog'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
type Panel = 'articles' | 'users' | 'notices' | 'assistant'
type AccessState = 'idle' | 'checking' | 'granted' | 'denied'
const panel = ref<Panel>('articles')
const accessState = ref<AccessState>('idle')
const accessError = ref('')
const records = ref<Post[]>([])
const members = ref<UserInfo[]>([])
const page = ref(1)
const hasMore = ref(false)
const busy = ref(false)
const actionBusy = ref('')
const error = ref('')
const notice = ref('')
const editingId = ref('')
const title = ref('')
const information = ref('')
const content = ref('')
const tags = ref('')
const cover = ref<File>()
const articleFile = ref<HTMLInputElement>()
const noticeTitle = ref('')
const noticeMessage = ref('')
const noticeBusy = ref(false)
const memberPage = ref(1)
const memberHasMore = ref(false)
const memberBusy = ref(false)
const roleText = computed(() => (auth.user?.role === 2 ? '超级管理员' : '内容管理员'))
const isDemo = computed(() => import.meta.env.VITE_DATA_SOURCE === 'demo')
let accessCheck: Promise<boolean> | undefined

onMounted(() => {
  if (!isDemo.value) void initialize()
})
async function initialize() {
  accessError.value = ''
  if (!auth.isAuthenticated) {
    accessState.value = 'idle'
    return
  }
  if (!auth.user) {
    try {
      await auth.loadUser()
    } catch (cause) {
      accessError.value = errorMessage(cause)
      return
    }
  }
  if (await ensureDashboardAccess()) await refreshPanel()
}
async function ensureDashboardAccess() {
  if (!auth.isAuthenticated || !auth.isPublisher) {
    accessState.value = 'idle'
    return false
  }
  if (accessState.value === 'granted') return true
  if (accessCheck) return accessCheck
  accessState.value = 'checking'
  accessError.value = ''
  accessCheck = (async () => {
    try {
      await siteApi.accessDashboard()
      accessState.value = 'granted'
      return true
    } catch (cause) {
      accessState.value = 'denied'
      accessError.value = errorMessage(cause)
      return false
    } finally {
      accessCheck = undefined
    }
  })()
  return accessCheck
}
function clearMessages() {
  error.value = ''
  notice.value = ''
}
async function refreshPanel() {
  if (!auth.isPublisher || accessState.value !== 'granted') return
  if (panel.value === 'articles') await loadArticles(true)
  if (panel.value === 'users') await loadMembers(true)
}
async function loadArticles(reset: boolean) {
  if (!auth.user) return
  if (reset) {
    page.value = 1
    records.value = []
  }
  busy.value = true
  error.value = ''
  try {
    const result = await articleManagementApi.listByUser(auth.user.id, page.value, 9)
    records.value = reset ? result : [...records.value, ...result]
    hasMore.value = result.length === 9
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = false
  }
}
async function loadMembers(reset: boolean) {
  if (reset) {
    memberPage.value = 1
    members.value = []
  }
  memberBusy.value = true
  error.value = ''
  try {
    const result = await userApi.getBatch(memberPage.value, 10)
    members.value = reset ? result : [...members.value, ...result]
    memberHasMore.value = result.length === 10
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    memberBusy.value = false
  }
}
function newArticle() {
  editingId.value = ''
  title.value = ''
  information.value = ''
  content.value = ''
  tags.value = ''
  cover.value = undefined
  if (articleFile.value) articleFile.value.value = ''
  clearMessages()
}
async function editArticle(post: Post) {
  clearMessages()
  busy.value = true
  try {
    const detail = await articleManagementApi.getDetail(post.id)
    editingId.value = detail.id
    title.value = detail.title
    information.value = detail.excerpt
    content.value = detail.content
    tags.value = detail.tags.join(', ')
    cover.value = undefined
    if (articleFile.value) articleFile.value.value = ''
    document.getElementById('article-editor')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = false
  }
}
function pickCover(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) {
    cover.value = undefined
    return
  }
  if (!file.type.startsWith('image/')) {
    error.value = '封面文件需要是图片格式。'
    cover.value = undefined
    return
  }
  if (file.size > 10 * 1024 * 1024) {
    error.value = '封面图片不能超过 10 MB。'
    cover.value = undefined
    return
  }
  cover.value = file
  error.value = ''
}
function parseTags() {
  return [
    ...new Set(
      tags.value
        .split(',')
        .map((tag) => tag.trim())
        .filter(Boolean),
    ),
  ]
}
async function saveArticle() {
  clearMessages()
  const cleanTitle = title.value.trim(),
    summary = information.value.trim(),
    labels = parseTags()
  if (!cleanTitle || cleanTitle.length > 100) {
    error.value = '标题需要为 1 到 100 个字符。'
    return
  }
  if (!summary || summary.length > 200) {
    error.value = '文章摘要需要为 1 到 200 个字符。'
    return
  }
  if (!content.value.trim()) {
    error.value = '文章正文不能为空。'
    return
  }
  if (!labels.length || labels.length > 5 || labels.some((tag) => tag.length > 20)) {
    error.value = '标签需要为 1 到 5 个，每项最多 20 个字符。'
    return
  }
  if (!editingId.value && !cover.value) {
    error.value = '发布文章时需要选择封面图片。'
    return
  }
  busy.value = true
  try {
    const raw = editingId.value
      ? await articleManagementApi.update({
          articleId: editingId.value,
          title: cleanTitle,
          information: summary,
          content: content.value,
          tags: labels,
        })
      : await articleManagementApi.publish({
          title: cleanTitle,
          information: summary,
          content: content.value,
          tags: labels,
          cover: cover.value!,
        })
    if (editingId.value && cover.value) await articleManagementApi.updateCover(editingId.value, cover.value)
    notice.value = backendMessage(raw, editingId.value ? '文章更新请求已提交。' : '文章发布请求已提交。')
    newArticle()
    await loadArticles(true)
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = false
  }
}
async function deleteArticle(post: Post) {
  if (!window.confirm(`确定删除《${post.title}》吗？此操作由后端执行。`)) return
  actionBusy.value = post.id
  clearMessages()
  try {
    const raw = await articleManagementApi.remove(post.id)
    notice.value = backendMessage(raw, '删除请求已提交。')
    await loadArticles(true)
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    actionBusy.value = ''
  }
}
async function moderateMember(member: UserInfo, action: 'blacklist' | 'unblacklist') {
  if (member.id === auth.user?.id) {
    error.value = '不能通过此界面封禁或解封当前账号。'
    return
  }
  const label = action === 'blacklist' ? '封禁' : '解封'
  if (!window.confirm(`确认${label}账号 ${member.id}？`)) return
  actionBusy.value = member.id
  clearMessages()
  try {
    const raw =
      action === 'blacklist' ? await userApi.blacklist(member.id) : await userApi.unblacklist(member.id)
    notice.value = backendMessage(raw, `${label}请求已提交。`)
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    actionBusy.value = ''
  }
}
async function publishNotice() {
  clearMessages()
  if (noticeTitle.value.trim().length < 1 || noticeTitle.value.trim().length > 20) {
    error.value = '公告标题最多 20 个字符。'
    return
  }
  if (noticeMessage.value.trim().length < 10 || noticeMessage.value.trim().length > 100) {
    error.value = '公告内容需要为 10 到 100 个字符。'
    return
  }
  noticeBusy.value = true
  try {
    const raw = await noticeApi.publish(noticeTitle.value.trim(), noticeMessage.value.trim())
    notice.value = backendMessage(raw, '公告发布请求已提交。')
    noticeTitle.value = ''
    noticeMessage.value = ''
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    noticeBusy.value = false
  }
}
function changePanel(next: Panel) {
  panel.value = next
  clearMessages()
  void refreshPanel()
}
function genderLabel(value: number) {
  return value === 1 ? '男' : value === 2 ? '女' : '未填写'
}
async function moreArticles() {
  page.value += 1
  await loadArticles(false)
}
async function moreMembers() {
  memberPage.value += 1
  await loadMembers(false)
}
</script>

<template>
  <section v-if="isDemo" class="glass-card manage-state">
    <h1>内容管理</h1>
    <p>演示模式保留既有展示；切换到 API 数据源后显示后端管理功能。</p>
  </section>
  <section v-else-if="!auth.isAuthenticated" class="glass-card manage-state">
    <h1>需要登录</h1>
    <p>请先登录，并使用后端已授权的管理账号。</p>
    <RouterLink class="soft-button" :to="{ path: '/login', query: { redirect: '/manage' } }">登录</RouterLink>
  </section>
  <section v-else-if="!auth.user" class="glass-card manage-state">
    <h1>正在确认账号权限</h1>
    <p>{{ accessError || auth.error || '正在读取后端账户资料…' }}</p>
    <button class="soft-button" @click="initialize">重新读取</button>
  </section>
  <section v-else-if="!auth.isPublisher" class="glass-card manage-state">
    <h1>当前账号没有管理权限</h1>
    <p>文章发布、用户管理和公告操作仍由后端角色校验。当前登录角色：{{ auth.user.role }}。</p>
  </section>
  <section v-else-if="accessState !== 'granted'" class="glass-card manage-state">
    <h1>{{ accessState === 'denied' ? '无法进入内容管理' : '正在校验管理权限' }}</h1>
    <p>
      {{
        accessError ||
        (accessState === 'checking' ? '正在调用后端 dashboard/home 校验管理入口…' : '等待后端鉴权结果…')
      }}
    </p>
    <button v-if="accessState === 'denied'" class="soft-button" @click="initialize">重新校验</button>
  </section>
  <div v-else class="manage-view stack">
    <header class="glass-card manage-header">
      <div>
        <span class="eyebrow">BACKEND CONTROL ROOM</span>
        <h1 class="page-heading">内容管理</h1>
        <p>以 {{ roleText }} 身份调用现有 API。管理入口已通过后端 dashboard/home 校验。</p>
      </div>
      <RouterLink class="soft-button" to="/archive"><Archive :size="15" />查看归档</RouterLink>
    </header>
    <nav class="glass-card manage-tabs" aria-label="管理工具">
      <button :class="{ active: panel === 'articles' }" @click="changePanel('articles')">
        <FilePenLine :size="16" />文章
      </button>
      <button :class="{ active: panel === 'users' }" @click="changePanel('users')">
        <UserRound :size="16" />用户
      </button>
      <button
        v-if="auth.isSuperAdmin"
        :class="{ active: panel === 'notices' }"
        @click="changePanel('notices')"
      >
        <Megaphone :size="16" />公告
      </button>
      <RouterLink :class="{ active: panel === 'assistant' }" to="/explore/assistant"
        ><Bot :size="16" />助手</RouterLink
      >
    </nav>
    <p v-if="error" class="manage-message error" role="alert">{{ error }}</p>
    <p v-if="notice" class="manage-message success" role="status">{{ notice }}</p>
    <template v-if="panel === 'articles'">
      <section id="article-editor" class="glass-card editor-card">
        <div class="editor-heading">
          <div>
            <span class="eyebrow">{{ editingId ? `EDIT / ${editingId}` : 'NEW STORY' }}</span>
            <h2>{{ editingId ? '编辑文章' : '发布文章' }}</h2>
          </div>
          <button type="button" class="plain-action" @click="newArticle">
            {{ editingId ? '取消编辑' : '清空' }}
          </button>
        </div>
        <p class="backend-note">
          字段限制对应后端 DTO。发布接口会校验 article_id，但其逻辑实际由后端 RPC 创建并返回文章
          ID；前端只传兼容值，不生成业务 ID。
        </p>
        <form class="editor-form" @submit.prevent="saveArticle">
          <label>标题 <input v-model="title" maxlength="100" required /></label>
          <label>摘要 <textarea v-model="information" maxlength="200" rows="2" required /></label>
          <label
            >标签（逗号分隔，最多 5 个） <input v-model="tags" placeholder="学习, Vue, TypeScript" required
          /></label>
          <label>正文 <textarea v-model="content" rows="14" required /></label>
          <label
            >封面图片 {{ editingId ? '（选填，选择后更新）' : '（发布必填）' }}
            <input ref="articleFile" type="file" accept="image/*" :required="!editingId" @change="pickCover"
          /></label>
          <small v-if="cover" class="backend-note"
            >已选：{{ cover.name }}（{{ Math.ceil(cover.size / 1024) }} KB）</small
          >
          <button class="soft-button" :disabled="busy">
            {{ busy ? '正在保存…' : editingId ? '保存修改' : '发布文章' }}
          </button>
        </form>
      </section>
      <section class="glass-card records-card">
        <div class="editor-heading">
          <div>
            <span class="eyebrow">YOUR PUBLISHED ARTICLES</span>
            <h2>已发布文章</h2>
          </div>
          <button class="soft-button compact-button" @click="newArticle"><Plus :size="15" />新文章</button>
        </div>
        <p v-if="busy && !records.length" class="empty">正在加载文章…</p>
        <p v-else-if="!records.length" class="empty">当前账号暂无文章，或文章列表接口没有返回记录。</p>
        <ul v-else class="record-list">
          <li v-for="post in records" :key="post.id">
            <div>
              <strong>{{ post.title }}</strong><small>{{ post.id }} · {{ post.tags.join(' / ') }}</small>
            </div>
            <div class="record-actions">
              <button @click="editArticle(post)">编辑</button
              ><button :disabled="actionBusy === post.id" @click="deleteArticle(post)">
                {{ actionBusy === post.id ? '处理中…' : '删除' }}
              </button>
            </div>
          </li>
        </ul>
        <button v-if="hasMore" class="soft-button" :disabled="busy" @click="moreArticles">加载更多</button>
      </section>
    </template>
    <section v-else-if="panel === 'users'" class="glass-card records-card">
      <span class="eyebrow">ACCOUNT MODERATION</span>
      <h2>用户管理</h2>
      <p class="backend-note">
        批量用户 DTO 不包含账号封禁状态，所以这里提供独立的封禁 /
        解封命令，不猜测当前状态。当前账号已从操作目标中排除。
      </p>
      <p v-if="memberBusy && !members.length" class="empty">正在读取用户…</p>
      <p v-else-if="!members.length" class="empty">没有用户记录，或后端未返回可见用户。</p>
      <ul v-else class="record-list">
        <li v-for="member in members" :key="member.id">
          <div class="member-row">
            <img :src="member.avatar || '/images/avatar.svg'" alt="" width="42" height="42" />
            <div>
              <strong>{{ member.username || '未设置昵称' }}</strong><small
                >{{ member.id }} · {{ member.email }} · 角色 {{ member.role }}</small
              ><small v-if="member.age || member.gender || member.selfIntroduction" class="member-details"
                >年龄 {{ member.age || '未填写' }} · 性别 {{ genderLabel(member.gender) }}</small
              ><small v-if="member.selfIntroduction" class="member-details">{{
                member.selfIntroduction
              }}</small>
            </div>
          </div>
          <div class="record-actions">
            <button
              :disabled="actionBusy === member.id || member.id === auth.user.id"
              @click="moderateMember(member, 'blacklist')"
            >
              封禁</button
            ><button
              :disabled="actionBusy === member.id || member.id === auth.user.id"
              @click="moderateMember(member, 'unblacklist')"
            >
              解封
            </button>
          </div>
        </li>
      </ul>
      <button v-if="memberHasMore" class="soft-button" :disabled="memberBusy" @click="moreMembers">
        加载更多用户
      </button>
    </section>
    <section v-else-if="panel === 'notices' && auth.isSuperAdmin" class="glass-card editor-card">
      <span class="eyebrow">SITE ANNOUNCEMENT</span>
      <h2>发布公告</h2>
      <p class="backend-note">后端要求标题 1–20 字，正文 10–100 字，且账号角色至少为 2。</p>
      <form class="editor-form" @submit.prevent="publishNotice">
        <label>公告标题<input v-model="noticeTitle" maxlength="20" required /></label
        ><label
          >公告正文<textarea
            v-model="noticeMessage"
            rows="4"
            minlength="10"
            maxlength="100"
            required
          /></label
        ><button class="soft-button" :disabled="noticeBusy">
          {{ noticeBusy ? '正在发布…' : '发布公告' }}
        </button>
      </form>
    </section>
  </div>
</template>

<style scoped>
.manage-view {
  max-width: 1120px;
  margin-inline: auto;
}
.manage-state {
  max-width: 760px;
  margin: 30px auto;
  padding: clamp(24px, 5vw, 42px);
}
.manage-state h1 {
  font: 700 30px/1.3 var(--font-display);
}
.manage-state p,
.manage-header p,
.backend-note {
  color: var(--muted);
  line-height: 1.8;
  font-size: 14px;
}
.manage-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 15px;
  padding: clamp(20px, 3vw, 31px);
}
.manage-header h1 {
  margin: 8px 0;
}
.manage-tabs {
  position: sticky;
  top: calc(var(--site-header-height) + 8px);
  z-index: 10;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding: 8px;
}
.manage-tabs button,
.manage-tabs a {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 10px 13px;
  border-radius: 9px;
  color: var(--subtle);
  font-size: 14px;
}
.manage-tabs .active,
.manage-tabs button:hover {
  color: var(--accent);
  background: var(--accent-soft);
}
.editor-card,
.records-card {
  padding: clamp(19px, 3vw, 29px);
}
.editor-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.editor-heading h2,
.records-card > h2,
.editor-card > h2 {
  margin: 6px 0 12px;
  font: 700 23px/1.35 var(--font-display);
}
.editor-form {
  display: grid;
  gap: 14px;
  margin-top: 16px;
}
.editor-form label {
  display: grid;
  gap: 7px;
  font-size: 14px;
  font-weight: 650;
}
.editor-form input:not([type='file']),
.editor-form textarea {
  width: 100%;
  padding: 11px 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-solid);
  color: var(--ink);
}
.editor-form textarea {
  resize: vertical;
  line-height: 1.75;
}
.editor-form input[type='file'] {
  max-width: 100%;
  padding: 10px;
  border: 1px dashed var(--border);
  border-radius: 10px;
  background: color-mix(in srgb, var(--surface-solid) 60%, transparent);
}
.editor-form .soft-button {
  justify-self: start;
}
.plain-action {
  color: var(--accent);
  font-size: 14px;
}
.compact-button {
  padding: 7px 11px;
}
.record-list {
  display: grid;
  gap: 8px;
  padding: 0;
  margin: 15px 0;
  list-style: none;
}
.record-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: color-mix(in srgb, var(--surface-solid) 64%, transparent);
}
.record-list li > div:first-child {
  display: grid;
  gap: 5px;
  min-width: 0;
  overflow-wrap: anywhere;
}
.record-list small {
  color: var(--muted);
  font-size: 12px;
}
.record-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}
.record-actions button {
  padding: 7px 10px;
  border-radius: 8px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 12px;
}
.record-actions button:last-child {
  color: var(--danger);
}
.record-actions button:disabled {
  opacity: 0.5;
}
.member-row {
  display: flex;
  align-items: center;
  gap: 10px;
}
.member-row img {
  border-radius: 50%;
  object-fit: cover;
  background: var(--accent-soft);
}
.member-details {
  line-height: 1.6;
  overflow-wrap: anywhere;
}
.empty {
  padding: 25px 8px;
  text-align: center;
  color: var(--muted);
}
.manage-message {
  padding: 10px 13px;
  border-radius: 9px;
  font-size: 14px;
}
.manage-message.error {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 9%, transparent);
}
.manage-message.success {
  color: var(--accent);
  background: var(--accent-soft);
}
@media (max-width: 600px) {
  .manage-header {
    align-items: flex-start;
    flex-direction: column;
  }
  .record-list li {
    align-items: flex-start;
    flex-direction: column;
  }
  .record-actions {
    align-self: flex-end;
  }
  .manage-tabs {
    top: calc(var(--site-header-height) + 2px);
  }
}
</style>
