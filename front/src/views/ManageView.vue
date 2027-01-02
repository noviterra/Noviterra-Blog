<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  ArrowUpToLine,
  ArrowDownToLine,
  Bot,
  Check,
  DatabaseZap,
  FilePenLine,
  LayoutDashboard,
  Link2,
  MessageCircle,
  Megaphone,
  Plus,
  Power,
  RefreshCw,
  Settings2,
  UsersRound,
  X,
} from '@lucide/vue'
import {
  agentApi,
  apiRepository,
  articleManagementApi,
  commentApi,
  fileApi,
  noticeApi,
  siteApi,
  userApi,
  type AgentBlogItem,
  type CommentAdminItem,
  type FriendLinkAdminItem,
  type NoticeAdminItem,
} from '@/services/api'
import { backendMessage, type UserInfo } from '@/services/backend'
import { errorMessage } from '@/services/http'
import type { Post, PostCategory } from '@/types/blog'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { useUserProfilesStore } from '@/stores/userProfiles'
import { formatDate } from '@/utils/format'
import {
  contentImageMarkdown,
  replaceContentImageReference as replaceImageReferenceInContent,
  uploadContentImagesSequentially,
  type ContentImagePaste,
} from '@/utils/contentImage'
import { markdownPlainText, removedContentImages } from '@/utils/markdown'
import { replacedImageFilename } from '@/utils/url'
import { paginationItems } from '@/utils/pagination'
import ArticleBody from '@/components/posts/ArticleBody.vue'
import MarkdownEditor from '@/components/posts/MarkdownEditor.vue'
import { userRoleLabel, userRoleTone } from '@/utils/user'

const auth = useAuthStore()
const toast = useToastStore()
const userProfiles = useUserProfilesStore()
type Panel =
  | 'overview'
  | 'articles'
  | 'compose'
  | 'users'
  | 'friendLinks'
  | 'feedback'
  | 'notices'
  | 'noticeCompose'
  | 'agent'
  | 'agentConfig'
  | 'agentKnowledge'
type AccessState = 'idle' | 'checking' | 'granted' | 'denied'
interface PendingContentImage extends ContentImagePaste {
  status: 'pending' | 'uploading' | 'ready' | 'error'
  /** file服务返回的最终文件名 */
  uploadedName?: string
}
interface ArticleSnapshot {
  title: string
  category: PostCategory
  information: string
  content: string
  tags: string[]
}
const panel = ref<Panel>('overview')
const accessState = ref<AccessState>('idle')
const accessError = ref('')
const records = ref<Post[]>([])
const members = ref<UserInfo[]>([])
const page = ref(1)
const busy = ref(false)
const actionBusy = ref('')
const error = ref('')
const editingId = ref('')
const title = ref('')
const articleCategoryOptions: readonly PostCategory[] = ['学习', '生活', '游戏', '阅读', '分享']
const category = ref<PostCategory>('学习')
const information = ref('')
const content = ref('')
const cover = ref<File>()
const pendingContentImages = ref<PendingContentImage[]>([])
const articleFile = ref<HTMLInputElement>()
const summaryField = ref<HTMLTextAreaElement>()
const coverPreview = ref('')
const existingCoverUrl = ref('')
const uploadedCoverName = ref('')
const articleSnapshot = ref<ArticleSnapshot>()
/** 标签选择器状态 选中的标签与可选项都来自已发布文章 */
const selectedTags = ref<string[]>([])
const tagPickerOpen = ref(false)
const tagSearch = ref('')
const tagPool = ref<string[]>([])
const tagPoolLoading = ref(false)
let tagPoolWarmed = false
/** 文章列表改为整站分页 */
const articlePageSize = 15
const articleTotal = ref<number>()
const noticeTitle = ref('')
const noticeMessage = ref('')
const noticeBusy = ref(false)
const notices = ref<NoticeAdminItem[]>([])
const noticeTotal = ref(0)
const noticesBusy = ref(false)
const noticeAction = ref('')
const memberPageSize = 15
const memberPage = ref(1)
const memberKnownPages = ref(1)
const memberHasNext = ref(false)
const memberBusy = ref(false)
const memberTotal = ref<number>()
const friendLinks = ref<FriendLinkAdminItem[]>([])
const friendLinkBusy = ref(false)
const comments = ref<CommentAdminItem[]>([])
const commentBusy = ref(false)
const commentPage = ref(1)
const commentPageSize = ref(20)
const commentPageSizes = [20, 50, 100, 200, 500] as const
const commentTotal = ref(0)
const articleTitles = ref<Record<string, string>>({})
const articleTitleRequests = new Map<string, Promise<string>>()
const commentAuthors = ref<Record<string, string>>({})
const commentAuthorRequests = new Map<string, Promise<string>>()
const siteCommentAddress = '202701010000'
const agentEnabled = ref(false)
const agentConfigured = ref(false)
const agentStatusBusy = ref(false)
const agentConfigBusy = ref(false)
const agentSyncBusy = ref<'incremental' | 'full' | ''>('')
const agentModel = ref('')
const agentModelName = ref('')
const agentModelBaseURL = ref('')
const agentModelAPIKey = ref('')
const agentEmbeddingModel = ref('')
const agentEmbeddingName = ref('')
const agentEmbeddingBaseURL = ref('')
const agentEmbeddingAPIKey = ref('')
const agentBlogs = ref<AgentBlogItem[]>([])
const agentBlogBusy = ref(false)
const agentBlogAction = ref('')
const knowledgeTitle = ref('')
const knowledgeContent = ref('')
const knowledgeBusy = ref(false)
const contentImagePreviews = computed<Record<string, string>>(() =>
  Object.fromEntries(
    pendingContentImages.value.flatMap((image) => {
      const entries: Array<[string, string]> = [[image.filename, image.previewUrl]]
      if (image.uploadedName) entries.push([image.uploadedName, image.previewUrl])
      return entries
    }),
  ),
)
const contentImageStatuses = computed<Record<string, PendingContentImage['status']>>(() =>
  Object.fromEntries(
    pendingContentImages.value.flatMap((image) => {
      const entries: Array<[string, PendingContentImage['status']]> = [[image.filename, image.status]]
      if (image.uploadedName) entries.push([image.uploadedName, image.status])
      return entries
    }),
  ),
)
const maxNoticeMessageLength = 1000
const noticeMessageLength = computed(() => [...markdownPlainText(noticeMessage.value)].length)
const noticeStoredLength = computed(() => [...noticeMessage.value.trim()].length)
const roleText = computed(() => userRoleLabel(auth.user?.role))
const roleTone = computed(() => userRoleTone(auth.user?.role))
const isDemo = computed(() => import.meta.env.VITE_DATA_SOURCE === 'demo')
const pendingFriendLinkCount = computed(() => friendLinks.value.filter((item) => item.status === 0).length)
const pendingFriendLinks = computed(() => friendLinks.value.filter((item) => item.status === 0))
const canManageAgent = computed(() => (auth.user?.role ?? 0) >= 2)
const memberPageItems = computed(() => paginationItems(memberPage.value, memberKnownPages.value))
const commentPages = computed(() => Math.max(1, Math.ceil(commentTotal.value / commentPageSize.value)))
const commentPageItems = computed(() => paginationItems(commentPage.value, commentPages.value))
const panelTitle = computed(
  () =>
    ({
      overview: '后台概览',
      articles: '文章管理',
      compose: '创作文章',
      users: '用户管理',
      friendLinks: '友链管理',
      feedback: '评论管理',
      notices: '公告管理',
      noticeCompose: '发布公告',
      agent: 'AI 助手',
      agentConfig: '模型配置',
      agentKnowledge: '知识载入',
    })[panel.value],
)
let accessCheck: Promise<boolean> | undefined

onMounted(() => {
  if (!isDemo.value) void initialize()
})
onBeforeUnmount(() => {
  clearContentImages()
  releaseCoverPreview()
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
}
async function refreshPanel() {
  if (!auth.isPublisher || accessState.value !== 'granted') return
  if (panel.value === 'overview')
    await Promise.all([
      loadArticles(true),
      loadMembers(true),
      loadFriendLinks(),
      loadComments(),
      loadAgentStatus(),
      ...(auth.isSuperAdmin ? [loadNotices()] : []),
    ])
  if (panel.value === 'articles') await loadArticles(true)
  if (panel.value === 'users') await loadMembers(true)
  if (panel.value === 'friendLinks') await loadFriendLinks()
  if (panel.value === 'feedback') await loadComments(true)
  if (panel.value === 'notices' && auth.isSuperAdmin) await loadNotices()
  if (panel.value === 'agent') {
    await loadAgentStatus()
    if (canManageAgent.value) await loadAgentBlogData()
  }
  if (panel.value === 'agentConfig' && canManageAgent.value) await loadAgentStatus()
}
async function loadArticles(reset: boolean) {
  if (reset) page.value = 1
  busy.value = true
  error.value = ''
  try {
    // 后台需要看到全站作品 因此走公开的整站分页列表 而不是仅当前账号的作品
    const result = await apiRepository.listPosts({ page: page.value, pageSize: articlePageSize, keyword: '' })
    records.value = result.items
    articleTotal.value = result.totalCount
    rememberTags(result.items.flatMap((post) => post.tags))
    if (panel.value === 'articles')
      await userProfiles.resolveMany(result.items.map((post) => post.publisherId))
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = false
  }
}
const articlePages = computed(() => Math.max(1, Math.ceil((articleTotal.value ?? 0) / articlePageSize)))
const articlePageItems = computed(() => paginationItems(page.value, articlePages.value))
function gotoArticlePage(next: number) {
  if (next < 1 || next > articlePages.value || busy.value) return
  page.value = next
  void loadArticles(false)
}
function normalizePostCategory(value: string | undefined): PostCategory {
  return articleCategoryOptions.includes(value as PostCategory) ? (value as PostCategory) : '学习'
}
function articlePublisherLabel(post: Post) {
  const role = userProfiles.roleOf(post.publisherId)
  const suffix = role !== undefined && role >= 2 ? '【站主】' : role === 1 ? '【管理员】' : ''
  return userProfiles.displayName(post.publisherId) + suffix
}
function isArticleOwner(post: Post) {
  return Boolean(auth.user?.id) && post.publisherId === auth.user?.id
}
function canEditArticle(post: Post) {
  return isArticleOwner(post)
}
function canDeleteArticle(post: Post) {
  return auth.isSuperAdmin || isArticleOwner(post)
}
/** 记录已发布文章出现过的标签 作为标签选择器的候选池 */
function rememberTags(list: string[]) {
  const pool = new Set(tagPool.value)
  for (const tag of list) if (tag.trim()) pool.add(tag.trim())
  tagPool.value = [...pool]
}
/** 候选池只认真正发布成功的文章 逐页翻完整站列表 */
async function warmTagPool(force = false) {
  if (tagPoolLoading.value || (tagPoolWarmed && !force)) return
  tagPoolLoading.value = true
  try {
    let nextPage = 1
    while (nextPage <= 20) {
      const result = await apiRepository.listPosts({ page: nextPage, pageSize: 15, keyword: '' })
      rememberTags(result.items.flatMap((post) => post.tags))
      if (!result.hasMore) break
      nextPage += 1
    }
    tagPoolWarmed = true
  } catch {
    /* 候选池拉取失败时仍可手动输入标签 不打断创作 */
  } finally {
    tagPoolLoading.value = false
  }
}
const tagSuggestions = computed(() => {
  const keyword = tagSearch.value.trim().toLocaleLowerCase()
  return tagPool.value
    .filter((tag) => !selectedTags.value.includes(tag))
    .filter((tag) => !keyword || tag.toLocaleLowerCase().includes(keyword))
    .sort((a, b) => a.localeCompare(b, 'zh-Hans-CN'))
})
function toggleTagPicker() {
  tagPickerOpen.value = !tagPickerOpen.value
  if (tagPickerOpen.value) {
    tagSearch.value = ''
    void warmTagPool()
  }
}
function addTag(label: string) {
  const tag = label.trim().slice(0, 20)
  if (!tag || selectedTags.value.includes(tag)) return
  if (selectedTags.value.length >= 5) {
    toast.fail('一篇文章最多 5 个标签。')
    return
  }
  selectedTags.value = [...selectedTags.value, tag]
  tagSearch.value = ''
}
function removeTag(label: string) {
  selectedTags.value = selectedTags.value.filter((tag) => tag !== label)
}
function submitTagSearch() {
  if (tagSearch.value.trim()) addTag(tagSearch.value)
}
/** 摘要支持多行 输入几行就撑高多少 超过上限再出滚动条 */
function autosizeSummary() {
  const field = summaryField.value
  if (!field) return
  field.style.height = 'auto'
  field.style.height = Math.min(field.scrollHeight + 2, 320) + 'px'
}
watch(information, () => void nextTick(autosizeSummary))
const dashboardMain = ref<HTMLElement>()
const composing = computed(
  () =>
    panel.value === 'compose' ||
    (panel.value === 'noticeCompose' && auth.isSuperAdmin) ||
    (panel.value === 'agentKnowledge' && canManageAgent.value),
)
function jumpInComposer(bottom: boolean) {
  const main = dashboardMain.value
  if (!main) return
  const scroller = getComputedStyle(main).overflowY === 'visible' ? document.scrollingElement : main
  if (scroller) scroller.scrollTo({ top: bottom ? scroller.scrollHeight : 0, behavior: 'instant' })
}
watch(panel, () => {
  if (composing.value) void nextTick(() => jumpInComposer(false))
})

function startCreating() {
  newArticle()
  panel.value = 'compose'
  clearMessages()
  void warmTagPool()
}
function closeComposer() {
  newArticle()
  panel.value = 'articles'
  clearMessages()
  void loadArticles(true)
}
async function loadMembers(reset = false) {
  if (reset) {
    memberPage.value = 1
    memberKnownPages.value = 1
    memberHasNext.value = false
    members.value = []
  }
  const requestedPage = memberPage.value
  memberBusy.value = true
  error.value = ''
  try {
    const result = await userApi.getBatch(requestedPage, memberPageSize)
    memberTotal.value = result.totalCount
    const totalPages = Math.max(1, Math.ceil(result.totalCount / memberPageSize))
    if (!result.items.length && requestedPage > 1) {
      memberHasNext.value = false
      memberKnownPages.value = Math.min(Math.max(1, requestedPage - 1), totalPages)
      memberPage.value = memberKnownPages.value
      return
    }
    members.value = result.items
    memberKnownPages.value = totalPages
    memberHasNext.value = requestedPage < totalPages
  } catch (cause) {
    const message = errorMessage(cause)
    if (requestedPage > 1 && message.includes('用户信息为空')) {
      memberHasNext.value = false
      memberKnownPages.value = Math.max(1, requestedPage - 1)
      memberPage.value = Math.max(1, requestedPage - 1)
    } else {
      error.value = message
    }
  } finally {
    memberBusy.value = false
  }
}

async function gotoMemberPage(next: number) {
  if (memberBusy.value || next < 1 || next > memberKnownPages.value) return
  memberPage.value = next
  await loadMembers(false)
}

async function loadFriendLinks() {
  friendLinkBusy.value = true
  error.value = ''
  try {
    friendLinks.value = await siteApi.adminFriendLinks()
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    friendLinkBusy.value = false
  }
}

async function moderateFriendLink(link: FriendLinkAdminItem, approve: boolean) {
  const label = approve ? '通过' : '取消'
  if (!window.confirm(`确认${label}友链「${link.name}」？`)) return
  actionBusy.value = link.id
  clearMessages()
  try {
    const raw = approve ? await siteApi.approveFriendLink(link.id) : await siteApi.deleteFriendLink(link.id)
    toast.success(backendMessage(raw, `友链已${label}。`))
    await loadFriendLinks()
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    actionBusy.value = ''
  }
}

function commentAddressLabel(address: string) {
  if (address === siteCommentAddress) return '站点评论'
  return articleTitles.value[address] || '该文章已被删除'
}

function commentAuthorName(speakerId: string) {
  return commentAuthors.value[speakerId] || '用户信息暂不可用'
}

function commentSourceLabel(address: string) {
  if (address === siteCommentAddress) return '评论来自站点评论'
  const title = articleTitles.value[address]
  return title && title !== '该文章已被删除' ? `评论来自文章中的《${title}》` : '评论文章已被删除'
}

async function hydrateCommentTitles(items: CommentAdminItem[]) {
  const addresses = [...new Set(items.map((item) => item.address))].filter(
    (address) => address !== siteCommentAddress,
  )
  await Promise.all(
    addresses.map(async (address) => {
      if (articleTitles.value[address]) return
      let request = articleTitleRequests.get(address)
      if (!request) {
        request = articleManagementApi
          .getDetail(address)
          .then((post) => post.title.trim() || '该文章已被删除')
          .catch(() => '该文章已被删除')
        articleTitleRequests.set(address, request)
      }
      const title = await request
      articleTitles.value = {
        ...articleTitles.value,
        [address]: title,
      }
    }),
  )
}

async function hydrateCommentAuthors(items: CommentAdminItem[]) {
  const speakerIds = [...new Set(items.map((item) => item.speakerId))].filter(Boolean)
  await Promise.all(
    speakerIds.map(async (speakerId) => {
      if (Object.hasOwn(commentAuthors.value, speakerId)) return
      let request = commentAuthorRequests.get(speakerId)
      if (!request) {
        request = userApi
          .getPublicProfile(speakerId)
          .then((user) => user.username.trim() || '未设置昵称')
          .catch(() => '用户信息暂不可用')
        commentAuthorRequests.set(speakerId, request)
      }
      const username = await request
      commentAuthors.value = {
        ...commentAuthors.value,
        [speakerId]: username,
      }
    }),
  )
}

async function loadComments(includeAuthors = false) {
  commentBusy.value = true
  error.value = ''
  comments.value = []
  try {
    const result = await commentApi.adminList(commentPage.value, commentPageSize.value)
    const metadataRequests: Array<Promise<void>> = [hydrateCommentTitles(result.items)]
    if (includeAuthors) metadataRequests.push(hydrateCommentAuthors(result.items))
    await Promise.all(metadataRequests)
    comments.value = result.items
    commentTotal.value = result.totalCount
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    commentBusy.value = false
  }
}

async function gotoCommentPage(next: number) {
  if (next < 1 || next > commentPages.value || commentBusy.value) return
  commentPage.value = next
  await loadComments(true)
}

async function changeCommentPageSize() {
  if (commentBusy.value) return
  commentPage.value = 1
  await loadComments(true)
}

async function removeComment(item: CommentAdminItem) {
  const preview = item.content.length > 24 ? `${item.content.slice(0, 24)}…` : item.content
  if (!window.confirm(`确认删除评论“${preview}”？该评论及其回复树会一并软删除。`)) return
  actionBusy.value = item.id
  clearMessages()
  try {
    const raw = await commentApi.deleteComment(item.id)
    toast.success(backendMessage(raw, '评论已删除。'))
    if (comments.value.length === 1 && commentPage.value > 1) commentPage.value -= 1
    await loadComments(true)
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    actionBusy.value = ''
  }
}

async function loadAgentStatus() {
  agentStatusBusy.value = true
  error.value = ''
  try {
    const raw = await agentApi.status()
    if (typeof raw === 'object' && raw !== null) {
      const payload = raw as Record<string, unknown>
      agentEnabled.value = payload.enabled === true
      agentConfigured.value = payload.configured === true
      if (panel.value === 'agentConfig') {
        if (typeof payload.model === 'string') agentModel.value = payload.model
        if (typeof payload.model_name === 'string') agentModelName.value = payload.model_name
        if (typeof payload.embedding_model === 'string') agentEmbeddingModel.value = payload.embedding_model
        if (typeof payload.embedding_name === 'string') agentEmbeddingName.value = payload.embedding_name
      }
    }
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    agentStatusBusy.value = false
  }
}

async function loadAgentBlogData() {
  if (!canManageAgent.value) {
    agentBlogs.value = []
    return
  }
  agentBlogBusy.value = true
  error.value = ''
  try {
    agentBlogs.value = await agentApi.listBlogData()
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    agentBlogBusy.value = false
  }
}

async function toggleAgent() {
  if (!canManageAgent.value) {
    toast.fail('当前角色权限不足，只有 role >= 2 的站主可以切换站点助手。')
    return
  }
  clearMessages()
  agentStatusBusy.value = true
  try {
    const raw = await agentApi.setEnabled(!agentEnabled.value)
    await loadAgentStatus()
    toast.success(backendMessage(raw, agentEnabled.value ? '站点助手已开启。' : '站点助手已关闭。'))
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    agentStatusBusy.value = false
  }
}

async function deployAgent() {
  if (!canManageAgent.value) {
    toast.fail('当前角色权限不足，只有 role >= 2 的站主可以修改模型配置。')
    return
  }
  clearMessages()
  if (
    !agentModel.value.trim() ||
    !agentModelName.value.trim() ||
    !agentModelBaseURL.value.trim() ||
    !agentModelAPIKey.value.trim()
  ) {
    toast.fail('请填写问答服务商、问答模型名、问答 API 地址和密钥。')
    return
  }
  agentConfigBusy.value = true
  try {
    const raw = await agentApi.deploy({
      model: agentModel.value.trim(),
      model_name: agentModelName.value.trim(),
      model_base_url: agentModelBaseURL.value.trim(),
      model_api_key: agentModelAPIKey.value.trim(),
      embedding_model: agentEmbeddingModel.value.trim() || undefined,
      embedding_name: agentEmbeddingName.value.trim() || undefined,
      embedding_base_url: agentEmbeddingBaseURL.value.trim() || undefined,
      embedding_api_key: agentEmbeddingAPIKey.value.trim() || undefined,
    })
    await loadAgentStatus()
    agentModelAPIKey.value = ''
    agentEmbeddingAPIKey.value = ''
    toast.success(backendMessage(raw, '模型配置已保存。'))
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    agentConfigBusy.value = false
  }
}
async function syncKnowledge(mode: 'incremental' | 'full') {
  if (!canManageAgent.value) {
    toast.fail('当前角色权限不足，只有 role >= 2 的站主可以同步知识库。')
    return
  }
  if (
    mode === 'full' &&
    !window.confirm('全量重建会重新切片并调用向量模型处理所有文章，可能产生较多模型调用，确认继续？')
  )
    return
  clearMessages()
  agentSyncBusy.value = mode
  try {
    const raw = await agentApi.syncKnowledge(mode === 'full')
    toast.success(backendMessage(raw, mode === 'full' ? '知识库已全量重建。' : '知识库已增量同步。'))
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    agentSyncBusy.value = ''
  }
}
async function removeAgentBlog(item: AgentBlogItem) {
  if (!canManageAgent.value) {
    toast.fail('当前角色权限不足，只有 role >= 2 的站主可以删除知识内容。')
    return
  }
  const title = item.title.trim() || '未命名内容'
  if (!window.confirm(`确定删除「${title}」吗？该知识编号下的全部切片与向量都会永久删除，无法恢复。`)) return
  clearMessages()
  agentBlogAction.value = item.blogId
  try {
    const raw = await agentApi.deleteBlogData(item.blogId)
    toast.success(backendMessage(raw, '知识内容已删除。'))
    await loadAgentBlogData()
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    agentBlogAction.value = ''
  }
}
function clearKnowledgeForm() {
  knowledgeTitle.value = ''
  knowledgeContent.value = ''
}
async function submitKnowledge() {
  if (!canManageAgent.value) {
    toast.fail('当前角色权限不足，只有 role >= 2 的站主可以载入知识内容。')
    return
  }
  const cleanTitle = knowledgeTitle.value.trim()
  if (!cleanTitle || [...cleanTitle].length > 255) {
    toast.fail('知识标题需要为 1 到 255 个字符。')
    return
  }
  if (!knowledgeContent.value.trim()) {
    toast.fail('知识正文不能为空。')
    return
  }
  clearMessages()
  knowledgeBusy.value = true
  try {
    const raw = await agentApi.inputBlogData(cleanTitle, knowledgeContent.value)
    toast.success(backendMessage(raw, '知识内容已载入知识库。'))
    clearKnowledgeForm()
    panel.value = 'agent'
    await Promise.all([loadAgentStatus(), loadAgentBlogData()])
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    knowledgeBusy.value = false
  }
}
function currentArticleSnapshot(): ArticleSnapshot {
  return {
    title: title.value.trim(),
    category: category.value,
    information: information.value.trim(),
    content: content.value,
    tags: [...selectedTags.value],
  }
}
function articleSnapshotsEqual(left: ArticleSnapshot, right: ArticleSnapshot): boolean {
  return (
    left.title === right.title &&
    left.category === right.category &&
    left.information === right.information &&
    left.content === right.content &&
    left.tags.length === right.tags.length &&
    left.tags.every((tag, index) => tag === right.tags[index])
  )
}
function newArticle() {
  clearContentImages()
  editingId.value = ''
  title.value = ''
  category.value = '学习'
  information.value = ''
  content.value = ''
  selectedTags.value = []
  tagPickerOpen.value = false
  tagSearch.value = ''
  cover.value = undefined
  uploadedCoverName.value = ''
  existingCoverUrl.value = ''
  articleSnapshot.value = undefined
  releaseCoverPreview()
  coverPreview.value = ''
  if (articleFile.value) articleFile.value.value = ''
  clearMessages()
}
async function editArticle(post: Post) {
  if (!canEditArticle(post)) {
    toast.fail('仅文章发布者可编辑。')
    return
  }
  clearMessages()
  clearContentImages()
  busy.value = true
  try {
    const detail = await articleManagementApi.getDetail(post.id)
    editingId.value = detail.id
    title.value = detail.title
    category.value = normalizePostCategory(detail.category || post.category)
    information.value = detail.excerpt
    content.value = detail.content
    selectedTags.value = detail.tags.slice(0, 5)
    cover.value = undefined
    uploadedCoverName.value = ''
    existingCoverUrl.value = detail.cover
    releaseCoverPreview()
    coverPreview.value = detail.cover
    articleSnapshot.value = currentArticleSnapshot()
    if (articleFile.value) articleFile.value.value = ''
    panel.value = 'compose'
    clearMessages()
    void warmTagPool()
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    busy.value = false
  }
}
function releaseCoverPreview() {
  if (coverPreview.value.startsWith('blob:')) URL.revokeObjectURL(coverPreview.value)
}
function restoreCoverPreview() {
  releaseCoverPreview()
  coverPreview.value = existingCoverUrl.value
}
function pickCover(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) {
    cover.value = undefined
    uploadedCoverName.value = ''
    restoreCoverPreview()
    return
  }
  if (!file.type.startsWith('image/')) {
    toast.fail('封面文件需要是图片格式。')
    ;(event.target as HTMLInputElement).value = ''
    return
  }
  if (file.size > 10 * 1024 * 1024) {
    toast.fail('封面图片不能超过 10 MB。')
    ;(event.target as HTMLInputElement).value = ''
    return
  }
  releaseCoverPreview()
  cover.value = file
  uploadedCoverName.value = ''
  coverPreview.value = URL.createObjectURL(file)
}
function clearCover() {
  cover.value = undefined
  uploadedCoverName.value = ''
  restoreCoverPreview()
  if (articleFile.value) articleFile.value.value = ''
}
function queueContentImage(image: ContentImagePaste) {
  // 粘贴/选择图片只进入本地队列，发布时再按 image1、image2… 顺序上传。
  pendingContentImages.value = [...pendingContentImages.value, { ...image, status: 'pending' }]
}
async function uploadContentImageFile(image: PendingContentImage) {
  if (image.uploadedName) return
  const operatorId = auth.user?.id
  if (!operatorId) {
    image.status = 'error'
    throw new Error('用户信息尚未加载完成，请稍后重试。')
  }
  image.status = 'uploading'
  try {
    const uploaded = await articleManagementApi.uploadContentImage(image.file, operatorId)
    image.uploadedName = uploaded
    image.status = 'ready'
    replaceContentImageReference(image.filename, uploaded)
  } catch (cause) {
    image.status = 'error'
    throw new Error(`图片 ${image.filename} 上传失败：${errorMessage(cause)}`, { cause })
  }
}
function replaceContentImageReference(from: string, to: string) {
  if (!from || !to || from === to) return
  content.value = replaceImageReferenceInContent(content.value, from, to)
}
function removeContentImage(reference: string) {
  const target = pendingContentImages.value.find(
    (image) => image.filename === reference || image.uploadedName === reference,
  )
  if (target) URL.revokeObjectURL(target.previewUrl)
  pendingContentImages.value = pendingContentImages.value.filter(
    (image) => image.filename !== target?.filename,
  )
}
function clearContentImages() {
  for (const image of pendingContentImages.value) URL.revokeObjectURL(image.previewUrl)
  pendingContentImages.value = []
}
function contentImagesInDraft() {
  return pendingContentImages.value.filter(
    (image) =>
      content.value.includes(contentImageMarkdown(image.filename)) ||
      Boolean(image.uploadedName && content.value.includes(contentImageMarkdown(image.uploadedName))),
  )
}
async function saveArticle() {
  clearMessages()
  const cleanTitle = title.value.trim(),
    summary = information.value.trim(),
    labels = selectedTags.value
  const selectedCategory = category.value
  if (!cleanTitle || cleanTitle.length > 100) {
    toast.fail('标题需要为 1 到 100 个字符。')
    return
  }
  if (!summary || summary.length > 200) {
    toast.fail('文章摘要需要为 1 到 200 个字符。')
    return
  }
  if (!content.value.trim()) {
    toast.fail('文章正文不能为空。')
    return
  }
  if (!labels.length || labels.length > 5 || labels.some((tag) => tag.length > 20)) {
    toast.fail('标签需要为 1 到 5 个，每项最多 20 个字符。')
    return
  }
  if (!articleCategoryOptions.includes(selectedCategory)) {
    toast.fail('请选择学习、生活、游戏、阅读或分享类型。')
    return
  }
  if (!editingId.value && !cover.value) {
    toast.fail('发布文章时需要选择封面图片。')
    return
  }
  const wasEditing = Boolean(editingId.value)
  if (
    wasEditing &&
    articleSnapshot.value &&
    !cover.value &&
    articleSnapshotsEqual(articleSnapshot.value, currentArticleSnapshot())
  ) {
    toast.success('保存完成。')
    return
  }
  const operatorId = auth.user?.id
  if (!operatorId) {
    toast.fail('用户信息尚未加载完成，请稍后重试。')
    return
  }

  busy.value = true
  try {
    const draftImages = contentImagesInDraft()
    let coverName = uploadedCoverName.value
    // 正文图片按 image1、image2… 顺序逐个上传，替换成功后再进入下一张。
    await uploadContentImagesSequentially(draftImages, uploadContentImageFile)
    if (cover.value && !coverName) {
      coverName = await articleManagementApi.uploadCover(cover.value, operatorId)
      uploadedCoverName.value = coverName
    }

    let raw: unknown
    let articleId = editingId.value

    if (!articleId) {
      if (!coverName) throw new Error('文章封面尚未上传完成。')
      const published = await articleManagementApi.publish({
        title: cleanTitle,
        information: summary,
        content: content.value,
        cover: coverName,
        category: selectedCategory,
        tags: labels,
      })
      articleId = published.articleId
      editingId.value = articleId
      raw = published.raw
    } else {
      const submittedContent = content.value
      const previousContent = articleSnapshot.value?.content || ''
      const removedImages = removedContentImages(previousContent, submittedContent)
      const previousCover = replacedImageFilename('cover', existingCoverUrl.value, coverName, operatorId)
      raw = await articleManagementApi.update({
        articleId,
        title: cleanTitle,
        information: summary,
        content: submittedContent,
        cover: coverName || undefined,
        category: selectedCategory,
        tags: labels,
      })
      // 更新成功后再清理旧文件，删除失败不影响已保存的文章。
      if (previousCover) void fileApi.deleteImageFile('cover', previousCover).catch(() => undefined)
      for (const name of removedImages) {
        if (name.startsWith(`article_content_${operatorId}_time_`)) {
          void fileApi.deleteImageFile('content', name).catch(() => undefined)
        }
      }
    }
    toast.success(backendMessage(raw, wasEditing ? '文章更新完成。' : '文章发布完成。'))
    // 只有发布/更新成功后 新标签才进入候选池
    rememberTags(labels)
    newArticle()
    panel.value = 'articles'
    await loadArticles(true)
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    busy.value = false
  }
}
async function deleteArticle(post: Post) {
  if (!canDeleteArticle(post)) {
    toast.fail('仅站主或文章发布者可删除。')
    return
  }
  if (!window.confirm(`确定删除《${post.title}》吗？删除后不可恢复。`)) return
  actionBusy.value = post.id
  clearMessages()
  try {
    const raw = await articleManagementApi.remove(post.id)
    toast.success(backendMessage(raw, '删除请求已提交。'))
    if (!records.value.length && page.value > 1) page.value -= 1
    await loadArticles(false)
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    actionBusy.value = ''
  }
}
async function moderateMember(member: UserInfo, action: 'blacklist' | 'unblacklist') {
  if (member.id === auth.user?.id) {
    toast.fail('不能通过此界面封禁或解封当前账号。')
    return
  }
  const label = action === 'blacklist' ? '封禁' : '解封'
  if (!window.confirm(`确认${label}账号 ${member.id}？`)) return
  actionBusy.value = member.id
  clearMessages()
  try {
    const raw =
      action === 'blacklist' ? await userApi.blacklist(member.id) : await userApi.unblacklist(member.id)
    toast.success(backendMessage(raw, `${label}请求已提交。`))
    await loadMembers(false)
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    actionBusy.value = ''
  }
}
async function loadNotices() {
  noticesBusy.value = true
  error.value = ''
  try {
    const result = await noticeApi.adminList()
    notices.value = result.items
    noticeTotal.value = result.totalCount
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    noticesBusy.value = false
  }
}
async function removeNotice(item: NoticeAdminItem) {
  if (!window.confirm(`确定删除公告《${item.title}》吗？删除后不再展示。`)) return
  noticeAction.value = item.id
  try {
    const raw = await noticeApi.remove(item.id)
    notices.value = notices.value.filter((notice) => notice.id !== item.id)
    noticeTotal.value = Math.max(0, noticeTotal.value - 1)
    toast.success(backendMessage(raw, '公告已删除。'))
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    noticeAction.value = ''
  }
}
async function publishNotice() {
  clearMessages()
  if (noticeTitle.value.trim().length < 1 || noticeTitle.value.trim().length > 20) {
    toast.fail('公告标题最多 20 个字符。')
    return
  }
  if (noticeMessageLength.value < 10) {
    toast.fail('公告正文至少需要 10 个字符。')
    return
  }
  if (noticeStoredLength.value > maxNoticeMessageLength) {
    toast.fail(`公告正文含格式标记最多 ${maxNoticeMessageLength} 个字符，请缩短正文或减少格式。`)
    return
  }
  noticeBusy.value = true
  try {
    const raw = await noticeApi.publish(noticeTitle.value.trim(), noticeMessage.value.trim())
    toast.success(backendMessage(raw, '公告发布请求已提交。'))
    noticeTitle.value = ''
    noticeMessage.value = ''
    panel.value = 'notices'
    await loadNotices()
  } catch (cause) {
    toast.fail(errorMessage(cause))
  } finally {
    noticeBusy.value = false
  }
}
function startPublishingNotice() {
  noticeTitle.value = ''
  noticeMessage.value = ''
  panel.value = 'noticeCompose'
  clearMessages()
}
function closeNoticeComposer() {
  noticeTitle.value = ''
  noticeMessage.value = ''
  panel.value = 'notices'
  clearMessages()
  if (auth.isSuperAdmin) void loadNotices()
}
function changePanel(next: Panel) {
  if ((next === 'agentConfig' || next === 'agentKnowledge') && !canManageAgent.value) {
    panel.value = 'agent'
    clearMessages()
    toast.fail('当前角色权限不足，只有 role >= 2 的站主可以执行该操作。')
    return
  }
  if (next !== 'agentConfig') {
    agentModel.value = ''
    agentModelName.value = ''
    agentEmbeddingModel.value = ''
    agentEmbeddingName.value = ''
  }
  panel.value = next
  clearMessages()
  void refreshPanel()
}
function genderLabel(value: number) {
  return value === 1 ? '男' : value === 2 ? '女' : '未填写'
}
</script>

<template>
  <section v-if="isDemo" class="glass-card manage-state">
    <h1>管理后台</h1>
    <p>当前为演示模式，登录后可使用管理功能。</p>
  </section>
  <section v-else-if="!auth.isAuthenticated" class="glass-card manage-state">
    <h1>需要登录</h1>
    <p>请先登录，且账号需具备管理权限。</p>
    <RouterLink class="soft-button" :to="{ path: '/login', query: { redirect: '/dashboard' } }"
      >登录</RouterLink
    >
  </section>
  <section v-else-if="!auth.user" class="glass-card manage-state">
    <h1>正在确认账号权限</h1>
    <p>{{ accessError || auth.error || '正在读取账户资料…' }}</p>
    <button class="soft-button" @click="initialize">重新读取</button>
  </section>
  <section v-else-if="!auth.isPublisher" class="glass-card manage-state">
    <h1>当前账号没有管理权限</h1>
    <p>你可以在此管理文章、用户、友链、评论与公告。</p>
  </section>
  <section v-else-if="accessState !== 'granted'" class="glass-card manage-state">
    <h1>{{ accessState === 'denied' ? '无法进入管理后台' : '正在校验管理权限' }}</h1>
    <p>
      {{ accessError || (accessState === 'checking' ? '正在校验管理入口…' : '正在确认管理权限…') }}
    </p>
    <button v-if="accessState === 'denied'" class="soft-button" @click="initialize">重新校验</button>
  </section>
  <div v-else class="dashboard-shell">
    <aside class="dashboard-sidebar">
      <div class="dashboard-brand">
        <span><LayoutDashboard :size="20" /></span>
        <strong>后台管理</strong>
      </div>
      <div class="dashboard-profile">
        <img :src="auth.user.avatar || '/media/useravatar/default.jpg'" alt="" width="48" height="48" />
        <div>
          <strong>{{ auth.user.username || auth.user.id }}</strong>
          <span class="role-badge on-dark" :class="`is-${roleTone}`">{{ roleText }}</span>
        </div>
      </div>
      <nav class="dashboard-nav" aria-label="后台管理导航">
        <button :class="{ active: panel === 'overview' }" @click="changePanel('overview')">
          <LayoutDashboard :size="16" />概览
        </button>
        <button
          :class="{ active: panel === 'articles' || panel === 'compose' }"
          @click="changePanel('articles')"
        >
          <FilePenLine :size="16" />文章管理
          <span v-if="articleTotal != null" class="nav-count">{{ articleTotal }}</span>
        </button>
        <button :class="{ active: panel === 'users' }" @click="changePanel('users')">
          <UsersRound :size="16" />用户管理
          <span v-if="memberTotal != null" class="nav-count">{{ memberTotal }}</span>
        </button>
        <button :class="{ active: panel === 'friendLinks' }" @click="changePanel('friendLinks')">
          <Link2 :size="16" />友链管理
          <span v-if="friendLinks.length" class="nav-count">{{ friendLinks.length }}</span>
        </button>
        <button :class="{ active: panel === 'feedback' }" @click="changePanel('feedback')">
          <MessageCircle :size="16" />评论管理
          <span v-if="commentTotal" class="nav-count">{{ commentTotal }}</span>
        </button>
        <button
          v-if="auth.isSuperAdmin"
          :class="{ active: panel === 'notices' || panel === 'noticeCompose' }"
          @click="changePanel('notices')"
        >
          <Megaphone :size="16" />公告管理
          <span v-if="noticeTotal" class="nav-count">{{ noticeTotal }}</span>
        </button>
        <button
          :class="{
            active: panel === 'agent' || panel === 'agentConfig' || panel === 'agentKnowledge',
          }"
          @click="changePanel('agent')"
        >
          <Bot :size="16" />AI 助手
        </button>
      </nav>
      <RouterLink to="/" class="dashboard-back">返回站点首页</RouterLink>
    </aside>

    <main ref="dashboardMain" class="dashboard-main" :class="{ composing }">
      <div v-if="composing" class="article-format-toolbar">
        <div id="article-format-toolbar"></div>
        <div class="composer-jumps">
          <button type="button" title="跳到顶部" aria-label="跳到顶部" @click="jumpInComposer(false)">
            <ArrowUpToLine :size="18" />
          </button>
          <button type="button" title="跳到底部" aria-label="跳到底部" @click="jumpInComposer(true)">
            <ArrowDownToLine :size="18" />
          </button>
        </div>
      </div>
      <header v-else class="dashboard-header">
        <div>
          <h1>{{ panelTitle }}</h1>
          <p>管理入口已通过身份校验。</p>
        </div>
        <button v-if="panel === 'articles'" type="button" class="compose-entry" @click="startCreating">
          <span class="compose-plus"><Plus :size="17" /></span>
          <strong>创作文章</strong>
        </button>
        <div v-else-if="panel === 'agent'" class="dashboard-header-actions">
          <button
            type="button"
            class="compose-entry"
            :disabled="!canManageAgent"
            :title="canManageAgent ? '进入模型配置' : '当前角色小于 role = 2，不能修改模型配置'"
            @click="changePanel('agentConfig')"
          >
            <span class="compose-plus"><Settings2 :size="17" /></span>
            <strong>模型配置</strong>
          </button>
          <button
            type="button"
            class="compose-entry"
            :disabled="!canManageAgent"
            :title="canManageAgent ? '进入知识载入' : '当前角色小于 role = 2，不能载入知识内容'"
            @click="changePanel('agentKnowledge')"
          >
            <span class="compose-plus"><DatabaseZap :size="17" /></span>
            <strong>知识载入</strong>
          </button>
        </div>
        <button
          v-else-if="panel === 'agentConfig' && canManageAgent"
          type="button"
          class="compose-entry"
          @click="changePanel('agent')"
        >
          <span class="compose-plus"><Bot :size="17" /></span>
          <strong>返回 AI 助手</strong>
        </button>
        <button
          v-if="panel === 'notices' && auth.isSuperAdmin"
          type="button"
          class="compose-entry"
          @click="startPublishingNotice"
        >
          <span class="compose-plus"><Plus :size="17" /></span>
          <strong>发布公告</strong>
        </button>
      </header>

      <p v-if="error" class="manage-message error" role="alert">{{ error }}</p>

      <section v-if="panel === 'overview'" class="dashboard-panel overview-panel">
        <div class="metric-grid">
          <article class="metric-card">
            <span>全部用户</span><strong>{{ memberTotal ?? '—' }}</strong
            ><small>第 {{ memberPage }} / {{ memberKnownPages }} 页</small>
          </article>
          <article class="metric-card">
            <span>友链记录</span><strong>{{ friendLinks.length }}</strong
            ><small>{{ pendingFriendLinkCount }} 条等待审核</small>
          </article>
          <article class="metric-card">
            <span>评论记录</span><strong>{{ commentTotal }}</strong
            ><small>全部有效评论</small>
          </article>
          <article class="metric-card">
            <span>AI 助手</span>
            <strong>{{ auth.isSuperAdmin ? (agentEnabled ? '开启' : '关闭') : '受限' }}</strong>
            <small>{{
              auth.isSuperAdmin ? (agentConfigured ? '模型已配置' : '模型未配置') : '仅站主'
            }}</small>
          </article>
        </div>
        <div class="overview-columns">
          <section class="content-card">
            <div class="section-heading">
              <div>
                <h2>最近友链申请</h2>
              </div>
            </div>
            <p v-if="!pendingFriendLinks.length" class="empty">暂无待审核友链。</p>
            <ul v-else class="compact-list">
              <li v-for="link in pendingFriendLinks.slice(0, 4)" :key="link.id">
                <img :src="link.logo || '/images/avatar.svg'" alt="" width="32" height="32" />
                <div>
                  <strong>{{ link.name }}</strong><small
                    >{{ link.applicant }} · {{ formatDate(link.createdAt) }}</small
                  >
                </div>
                <button type="button" @click="changePanel('friendLinks')">处理</button>
              </li>
            </ul>
          </section>
          <section class="content-card">
            <div class="section-heading">
              <div>
                <h2>最近站点评论</h2>
              </div>
            </div>
            <p v-if="!comments.length" class="empty">暂无评论记录。</p>
            <ul v-else class="compact-list">
              <li v-for="item in comments.slice(0, 4)" :key="item.id">
                <div>
                  <strong>{{ item.content }}</strong><small
                    >{{ commentAddressLabel(item.address) }} · {{ formatDate(item.createdAt) }}</small
                  >
                </div>
                <button type="button" @click="changePanel('feedback')">处理</button>
              </li>
            </ul>
          </section>
        </div>
      </section>

      <section v-else-if="panel === 'articles'" class="content-card">
        <div class="section-heading">
          <div>
            <h2>已发布文章</h2>
          </div>
          <span class="section-count"
            >共 {{ articleTotal ?? '—' }} 篇 · 第 {{ page }} / {{ articlePages }} 页</span
          >
        </div>
        <p v-if="busy && !records.length" class="empty">正在加载文章…</p>
        <p v-else-if="!records.length" class="empty">{{ error || '站点还没有已发布的文章。' }}</p>
        <div v-else class="table-list">
          <!-- 后台列表只用于管理 不做跳转 权限由后端在删除与更新时判定 -->
          <article v-for="post in records" :key="post.id" class="table-row">
            <img :src="post.cover || '/images/quiet-lake.svg'" alt="" width="76" height="48" />
            <div>
              <strong>{{ post.title }}</strong>
              <small>{{ post.category || '未分类' }} · {{ post.tags.join(' / ') }}</small>
              <small class="article-row-meta"
                >{{ articlePublisherLabel(post) }} · {{ formatDate(post.publishedAt) }}</small
              >
            </div>
            <div class="row-actions">
              <button
                :disabled="!canEditArticle(post)"
                :title="canEditArticle(post) ? '编辑文章' : '仅文章发布者可编辑'"
                @click="editArticle(post)"
              >
                编辑</button
              ><button
                class="danger"
                :disabled="actionBusy === post.id || !canDeleteArticle(post)"
                :title="canDeleteArticle(post) ? '删除文章' : '仅站主或文章发布者可删除'"
                @click="deleteArticle(post)"
              >
                {{ actionBusy === post.id ? '处理中…' : '删除' }}
              </button>
            </div>
          </article>
        </div>
        <nav v-if="articlePages > 1" class="pager" aria-label="文章管理分页">
          <button
            v-if="page > 1"
            type="button"
            class="pager-step"
            :disabled="busy"
            @click="gotoArticlePage(page - 1)"
          >
            上一页
          </button>
          <template v-for="(item, index) in articlePageItems" :key="`${item}-${index}`">
            <span v-if="item === 'ellipsis'" class="pager-ellipsis" aria-hidden="true">…</span>
            <button
              v-else
              type="button"
              class="pager-page"
              :class="{ active: item === page }"
              :aria-current="item === page ? 'page' : undefined"
              :disabled="busy"
              @click="gotoArticlePage(item)"
            >
              {{ item }}
            </button>
          </template>
          <button
            type="button"
            class="pager-step"
            :disabled="busy || page >= articlePages"
            @click="gotoArticlePage(page + 1)"
          >
            下一页
          </button>
        </nav>
      </section>

      <section v-else-if="panel === 'compose'" class="content-card editor-card">
        <div class="section-heading">
          <div>
            <h2>{{ editingId ? '编辑文章' : '发布文章' }}</h2>
          </div>
          <button type="button" class="plain-action" @click="closeComposer">返回列表</button>
        </div>
        <form class="editor-form article-editor-form" @submit.prevent="saveArticle">
          <div class="article-writing-card">
            <label class="article-title-field"
              >标题<input
                v-model="title"
                class="article-title-input"
                maxlength="100"
                placeholder="请输入文章标题"
                required
            /></label>
            <div class="editor-form-field article-content-field">
              <span>正文</span>
              <MarkdownEditor
                v-model="content"
                toolbar-target="#article-format-toolbar"
                :preview-images="contentImagePreviews"
                :image-statuses="contentImageStatuses"
                @content-image="queueContentImage"
                @remove-content-image="removeContentImage"
                @content-image-error="toast.fail($event)"
              />
            </div>
          </div>
          <div class="article-details-panel">
            <div class="cover-field">
              <span>封面图片 {{ editingId ? '（选填）' : '（必填）' }}</span>
              <div class="cover-picker-row">
                <button type="button" class="cover-picker" @click="articleFile?.click()">
                  <img v-if="coverPreview" :src="coverPreview" alt="封面预览" />
                  <template v-else><Plus :size="20" /><span>从本地上传</span></template>
                </button>
                <div class="cover-side">
                  <p v-if="cover" class="cover-name">
                    {{ cover.name }}（{{ Math.ceil(cover.size / 1024) }} KB）
                  </p>
                  <p v-else-if="existingCoverUrl" class="cover-hint">当前封面；选择本地图片可替换。</p>
                  <p v-else class="cover-hint">选择一张图片作为封面，发布后展示在文章列表与详情页。</p>
                  <button v-if="cover" type="button" class="plain-action" @click="clearCover">
                    {{ existingCoverUrl ? '取消更换' : '移除封面' }}
                  </button>
                </div>
              </div>
              <input ref="articleFile" type="file" accept="image/*" hidden @change="pickCover" />
            </div>
            <label
              >摘要<textarea
                ref="summaryField"
                v-model="information"
                class="auto-grow"
                maxlength="200"
                rows="2"
                required
                @input="autosizeSummary"
              />
            </label>
            <div class="category-field">
              <span>文章类型</span>
              <div class="category-options" role="radiogroup" aria-label="文章类型">
                <button
                  v-for="item in articleCategoryOptions"
                  :key="item"
                  type="button"
                  role="radio"
                  class="category-option"
                  :class="{ active: category === item }"
                  :aria-checked="category === item"
                  @click="category = item"
                >
                  {{ item }}
                </button>
              </div>
            </div>
            <div class="tag-field">
              <span>标签（最多 5 个）</span>
              <div class="tag-chips">
                <span v-for="tag in selectedTags" :key="tag" class="tag-chip">
                  {{ tag }}
                  <button type="button" :aria-label="'移除标签 ' + tag" @click="removeTag(tag)">
                    <X :size="11" />
                  </button>
                </span>
                <button type="button" class="tag-add" @click="toggleTagPicker">
                  <Plus :size="13" /> 添加文字标签
                </button>
              </div>
              <div v-if="tagPickerOpen" class="tag-picker" role="dialog" aria-label="选择标签">
                <div class="tag-picker-head">
                  <strong>标签</strong>
                  <button type="button" aria-label="关闭标签选择" @click="tagPickerOpen = false">
                    <X :size="14" />
                  </button>
                </div>
                <input
                  v-model="tagSearch"
                  class="tag-search"
                  placeholder="请输入文字搜索，Enter 键入可添加自定义标签"
                  @keydown.enter.prevent="submitTagSearch"
                />
                <p v-if="tagPoolLoading" class="tag-empty">正在读取已发布文章的标签…</p>
                <p v-else-if="!tagSuggestions.length" class="tag-empty">
                  没有匹配的已发布标签，可直接输入文字并按回车添加。
                </p>
                <div v-else class="tag-options">
                  <button
                    v-for="tag in tagSuggestions"
                    :key="tag"
                    type="button"
                    class="tag-option"
                    @click="addTag(tag)"
                  >
                    {{ tag }}
                  </button>
                </div>
                <p class="tag-count">已选 {{ selectedTags.length }} / 5 个标签</p>
              </div>
            </div>
          </div>
          <div class="editor-actions">
            <button class="primary-button" :disabled="busy">
              {{ busy ? '正在保存…' : editingId ? '保存修改' : '发布文章' }}
            </button>
            <button type="button" class="secondary-button" :disabled="busy" @click="closeComposer">
              返回列表
            </button>
          </div>
        </form>
      </section>

      <section v-else-if="panel === 'users'" class="content-card">
        <div class="section-heading">
          <div>
            <h2>用户管理</h2>
          </div>
          <span class="section-count"
            >共 {{ memberTotal ?? '—' }} 人 · 第 {{ memberPage }} / {{ memberKnownPages }} 页</span
          >
        </div>
        <p v-if="memberBusy && !members.length" class="empty">正在读取用户…</p>
        <p v-else-if="!members.length" class="empty">没有用户记录。</p>
        <div v-else class="table-list">
          <article v-for="member in members" :key="member.id" class="table-row user-row">
            <img :src="member.avatar || '/media/useravatar/default.jpg'" alt="" width="43" height="43" />
            <div>
              <strong
                >{{ member.username || '未设置昵称' }}
                <span class="role-badge" :class="`is-${userRoleTone(member.role)}`">{{
                  userRoleLabel(member.role)
                }}</span></strong
              >
              <small>{{ member.id }} · {{ member.email }}</small>
              <small
                >{{ member.age || 0 }} 岁 · {{ genderLabel(member.gender) }} ·
                {{ member.isBlacklisted ? '已封禁' : '正常' }}</small
              >
            </div>
            <span class="status-pill" :class="{ danger: member.isBlacklisted }">{{
              member.isBlacklisted ? '已封禁' : '正常'
            }}</span>
            <div class="row-actions">
              <button
                v-if="member.isBlacklisted"
                :disabled="actionBusy === member.id || member.id === auth.user.id"
                @click="moderateMember(member, 'unblacklist')"
              >
                解封
              </button>
              <button
                v-else
                class="danger"
                :disabled="actionBusy === member.id || member.id === auth.user.id"
                @click="moderateMember(member, 'blacklist')"
              >
                封禁
              </button>
            </div>
          </article>
        </div>
        <nav v-if="memberKnownPages > 1" class="pager" aria-label="用户分页">
          <button
            v-if="memberPage > 1"
            type="button"
            class="pager-step"
            :disabled="memberBusy"
            @click="gotoMemberPage(memberPage - 1)"
          >
            上一页
          </button>
          <template v-for="(item, index) in memberPageItems" :key="`${item}-${index}`">
            <span v-if="item === 'ellipsis'" class="pager-ellipsis" aria-hidden="true">…</span>
            <button
              v-else
              type="button"
              class="pager-page"
              :class="{ active: item === memberPage }"
              :aria-current="item === memberPage ? 'page' : undefined"
              :disabled="memberBusy"
              @click="gotoMemberPage(item)"
            >
              {{ item }}
            </button>
          </template>
          <button
            type="button"
            class="pager-step"
            :disabled="memberBusy || !memberHasNext"
            @click="gotoMemberPage(memberPage + 1)"
          >
            下一页
          </button>
        </nav>
      </section>

      <section v-else-if="panel === 'friendLinks'" class="content-card">
        <div class="section-heading">
          <div>
            <h2>友链管理</h2>
          </div>
          <span class="section-count">{{ friendLinks.length }} 条</span>
        </div>
        <p v-if="friendLinkBusy" class="empty">正在读取友链记录…</p>
        <p v-else-if="!friendLinks.length" class="empty">暂无友链记录。</p>
        <div v-else class="table-list">
          <article v-for="link in friendLinks" :key="link.id" class="table-row link-admin-row">
            <strong class="link-admin-name">{{ link.name }}</strong>
            <a class="link-admin-address" :href="link.link" target="_blank" rel="noopener noreferrer">{{
              link.link
            }}</a>
            <span class="link-admin-description">{{ link.description }}</span>
            <span class="status-pill" :class="{ danger: link.status === 2 }">
              {{ link.status === 0 ? '待审核' : link.status === 1 ? '已通过' : '已取消' }}
            </span>
            <div class="row-actions">
              <button
                v-if="link.status === 0"
                class="success"
                :disabled="actionBusy === link.id"
                @click="moderateFriendLink(link, true)"
              >
                <Check :size="14" />通过</button
              ><button
                class="danger"
                :disabled="actionBusy === link.id"
                @click="moderateFriendLink(link, false)"
              >
                <X :size="14" />取消
              </button>
            </div>
          </article>
        </div>
      </section>

      <section v-else-if="panel === 'feedback'" class="content-card">
        <div class="section-heading comment-admin-heading">
          <div>
            <h2>评论管理</h2>
          </div>
          <div class="comment-heading-tools">
            <label class="comment-page-size">
              <span>每页</span>
              <select
                v-model.number="commentPageSize"
                :disabled="commentBusy"
                @change="changeCommentPageSize"
              >
                <option v-for="size in commentPageSizes" :key="size" :value="size">{{ size }}</option>
              </select>
              <span>条</span>
            </label>
            <span class="section-count">
              共 {{ commentTotal }} 条 · 第 {{ commentPage }} / {{ commentPages }} 页
            </span>
          </div>
        </div>
        <p v-if="commentBusy && !comments.length" class="empty">正在读取评论记录…</p>
        <p v-else-if="!comments.length" class="empty">{{ error || '暂无评论记录。' }}</p>
        <div v-else class="table-list">
          <article v-for="item in comments" :key="item.id" class="table-row comment-admin-row">
            <div class="comment-admin-main">
              <p class="comment-admin-content">{{ item.content }}</p>
              <p class="comment-admin-meta">
                {{ commentAuthorName(item.speakerId) }} ·{{ commentSourceLabel(item.address) }} ·<time>{{
                  formatDate(item.createdAt)
                }}</time>
              </p>
            </div>
            <div class="row-actions">
              <button class="danger" :disabled="actionBusy === item.id" @click="removeComment(item)">
                删除
              </button>
            </div>
          </article>
        </div>
        <nav v-if="commentPages > 1" class="pager comment-pager" aria-label="评论分页">
          <button
            v-if="commentPage > 1"
            type="button"
            class="pager-step"
            :disabled="commentBusy"
            @click="gotoCommentPage(commentPage - 1)"
          >
            上一页
          </button>
          <template v-for="(item, index) in commentPageItems" :key="`${item}-${index}`">
            <span v-if="item === 'ellipsis'" class="pager-ellipsis" aria-hidden="true">…</span>
            <button
              v-else
              type="button"
              class="pager-page"
              :class="{ active: item === commentPage }"
              :aria-current="item === commentPage ? 'page' : undefined"
              :disabled="commentBusy"
              @click="gotoCommentPage(item)"
            >
              {{ item }}
            </button>
          </template>
          <button
            type="button"
            class="pager-step"
            :disabled="commentBusy || commentPage >= commentPages"
            @click="gotoCommentPage(commentPage + 1)"
          >
            下一页
          </button>
        </nav>
      </section>

      <section v-else-if="panel === 'notices' && auth.isSuperAdmin" class="content-card">
        <div class="section-heading">
          <div>
            <h2>全部公告</h2>
          </div>
          <span class="section-count">共 {{ noticeTotal }} 条</span>
        </div>
        <p v-if="noticesBusy && !notices.length" class="empty">正在加载公告…</p>
        <p v-else-if="!notices.length" class="empty">还没有发布公告。</p>
        <div v-else class="table-list">
          <article v-for="item in notices" :key="item.id" class="table-row notice-row">
            <div>
              <strong>{{ item.title }}</strong>
              <div class="notice-row-content">
                <ArticleBody :content="item.message" format="markdown" :breaks="true" />
              </div>
              <small>{{ item.publisher || '站点维护者' }} · {{ formatDate(item.createdAt) }}</small>
            </div>
            <div class="row-actions">
              <button class="danger" :disabled="noticeAction === item.id" @click="removeNotice(item)">
                {{ noticeAction === item.id ? '处理中…' : '删除' }}
              </button>
            </div>
          </article>
        </div>
      </section>

      <section v-else-if="panel === 'noticeCompose' && auth.isSuperAdmin" class="content-card editor-card">
        <div class="section-heading">
          <div>
            <h2>发布公告</h2>
          </div>
          <button type="button" class="plain-action" @click="closeNoticeComposer">返回列表</button>
        </div>
        <form class="editor-form" @submit.prevent="publishNotice">
          <label>公告标题<input v-model="noticeTitle" maxlength="20" required /></label>
          <div class="editor-form-field notice-message-field">
            <div class="field-label-row">
              <span>公告正文</span>
              <small :class="{ 'over-limit': noticeStoredLength > maxNoticeMessageLength }">
                正文 {{ noticeMessageLength }} 字 · 含格式 {{ noticeStoredLength }} /
                {{ maxNoticeMessageLength }}
              </small>
            </div>
            <MarkdownEditor
              v-model="noticeMessage"
              variant="notice"
              toolbar-target="#article-format-toolbar"
              @content-image-error="toast.fail($event)"
            />
          </div>
          <div class="editor-actions">
            <button class="primary-button" :disabled="noticeBusy">
              {{ noticeBusy ? '正在发布…' : '发布公告' }}
            </button>
            <button
              type="button"
              class="secondary-button"
              :disabled="noticeBusy"
              @click="closeNoticeComposer"
            >
              返回列表
            </button>
          </div>
        </form>
      </section>

      <section v-else-if="panel === 'agent'" class="content-card agent-overview-card">
        <div class="section-heading">
          <div>
            <h2>助手运行状态</h2>
          </div>
          <span class="status-pill" :class="{ danger: !agentEnabled }">{{
            agentEnabled ? '运行中' : '已关闭'
          }}</span>
        </div>
        <p v-if="!canManageAgent" class="agent-role-notice" role="status">
          当前账号角色为 {{ auth.user.role }}，低于 role =
          2。你可以查看运行状态，但模型配置、助手开关、知识载入、同步和删除按钮均已禁用。
        </p>
        <div class="agent-summary">
          <div>
            <span>模型状态</span><strong>{{ agentConfigured ? '已就绪' : '未配置' }}</strong>
          </div>
        </div>
        <div class="agent-control-row">
          <p class="agent-control-copy">
            {{
              canManageAgent
                ? agentEnabled
                  ? '助手当前正在对外提供服务，关闭后前台将停止对话与检索。'
                  : '助手当前已关闭，开启后前台用户可以使用站内知识助手。'
                : '当前角色只读，角色达到 role = 2 后才可操作。'
            }}
          </p>
          <button
            type="button"
            class="agent-power-button"
            :class="{ danger: agentEnabled }"
            :disabled="!canManageAgent || agentStatusBusy"
            :title="
              canManageAgent
                ? agentEnabled
                  ? '关闭站点助手'
                  : '开启站点助手'
                : '当前角色小于 role = 2，按钮已禁用'
            "
            @click="toggleAgent"
          >
            <Power :size="20" />{{ agentStatusBusy ? '处理中…' : agentEnabled ? '关闭助手' : '开启助手' }}
          </button>
        </div>
        <div class="agent-knowledge">
          <div class="agent-knowledge-actions">
            <button
              class="secondary-button"
              :disabled="!canManageAgent || Boolean(agentSyncBusy)"
              :title="canManageAgent ? '同步新增文章与变更' : '当前角色小于 role = 2，按钮已禁用'"
              @click="syncKnowledge('incremental')"
            >
              <RefreshCw :size="15" />{{ agentSyncBusy === 'incremental' ? '同步中…' : '增量同步知识库' }}
            </button>
            <button
              class="secondary-button"
              :disabled="!canManageAgent || Boolean(agentSyncBusy)"
              :title="canManageAgent ? '重建全部文章索引' : '当前角色小于 role = 2，按钮已禁用'"
              @click="syncKnowledge('full')"
            >
              <DatabaseZap :size="15" />{{ agentSyncBusy === 'full' ? '重建中…' : '全量重建知识库' }}
            </button>
          </div>
        </div>
        <div class="agent-blog-section">
          <div class="section-heading">
            <div>
              <h2>已手动载入的知识内容</h2>
            </div>
            <span v-if="canManageAgent" class="section-count">共 {{ agentBlogs.length }} 条切片</span>
          </div>
          <p v-if="!canManageAgent" class="agent-role-notice" role="status">
            当前角色无权读取和删除手动载入的知识内容。
          </p>
          <p v-else-if="agentBlogBusy && !agentBlogs.length" class="empty">正在读取知识内容…</p>
          <p v-else-if="!agentBlogs.length" class="empty">
            {{ error || '还没有手动载入的知识内容。' }}
          </p>
          <div v-else class="table-list">
            <article
              v-for="item in agentBlogs"
              :key="`${item.blogId}-${item.chunkIndex}`"
              class="table-row agent-blog-row"
            >
              <div class="agent-blog-main">
                <strong>{{ item.title || '未命名知识内容' }}</strong>
                <div class="agent-blog-content">
                  <ArticleBody :content="item.content" :breaks="true" />
                </div>
                <small class="agent-blog-meta">
                  <span>知识编号 {{ item.blogId }}</span>
                  <span class="agent-blog-chunk">片段 {{ item.chunkIndex + 1 }}</span>
                </small>
              </div>
              <div class="row-actions">
                <button
                  class="danger"
                  :disabled="!canManageAgent || agentBlogAction === item.blogId"
                  :title="canManageAgent ? '删除该知识内容' : '当前角色小于 role = 2，按钮已禁用'"
                  @click="removeAgentBlog(item)"
                >
                  {{ agentBlogAction === item.blogId ? '删除中…' : '删除' }}
                </button>
              </div>
            </article>
          </div>
        </div>
      </section>

      <section v-else-if="panel === 'agentConfig' && canManageAgent" class="content-card">
        <div class="section-heading">
          <div>
            <h2>问答与向量模型</h2>
          </div>
        </div>
        <form class="editor-form agent-form" @submit.prevent="deployAgent">
          <div class="form-grid">
            <label>问答服务商<input v-model.trim="agentModel" maxlength="40" required /></label>
            <label>问答模型名<input v-model.trim="agentModelName" maxlength="100" required /></label>
            <label
              >问答 API 地址<input
                v-model.trim="agentModelBaseURL"
                type="url"
                placeholder="https://api.deepseek.com/v1"
                required
            /></label>
            <label class="full"
              >问答 API Key<input v-model="agentModelAPIKey" type="password" autocomplete="off" required
            /></label>
            <label>向量服务商<input v-model.trim="agentEmbeddingModel" maxlength="40" /></label>
            <label>向量模型名<input v-model.trim="agentEmbeddingName" maxlength="100" /></label>
            <label
              >向量 API 地址<input
                v-model.trim="agentEmbeddingBaseURL"
                type="url"
                placeholder="留空沿用问答地址"
            /></label>
            <label class="full"
              >向量 API Key<input
                v-model="agentEmbeddingAPIKey"
                type="password"
                autocomplete="off"
                placeholder="留空沿用问答密钥"
            /></label>
          </div>
          <button class="primary-button" :disabled="agentConfigBusy">
            <Settings2 :size="15" />{{ agentConfigBusy ? '保存中…' : '保存模型配置' }}
          </button>
        </form>
      </section>

      <section v-else-if="panel === 'agentKnowledge' && canManageAgent" class="content-card editor-card">
        <div class="section-heading">
          <div>
            <h2>输入知识内容</h2>
          </div>
          <button type="button" class="plain-action" @click="changePanel('agent')">返回 AI 助手</button>
        </div>
        <form class="editor-form knowledge-form" @submit.prevent="submitKnowledge">
          <label>标题<input v-model="knowledgeTitle" maxlength="255" required /></label>
          <div class="editor-form-field">
            <span>正文</span>
            <MarkdownEditor
              v-model="knowledgeContent"
              variant="knowledge"
              toolbar-target="#article-format-toolbar"
              @content-image-error="toast.fail($event)"
            />
          </div>
          <div class="editor-actions">
            <button class="primary-button" :disabled="knowledgeBusy">
              {{ knowledgeBusy ? '正在载入…' : '载入知识库' }}
            </button>
            <button
              type="button"
              class="secondary-button"
              :disabled="knowledgeBusy"
              @click="changePanel('agent')"
            >
              返回 AI 助手
            </button>
          </div>
        </form>
      </section>
    </main>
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
.article-editor-form {
  gap: 16px;
  margin-top: 8px;
}
.dashboard-main.composing {
  padding-top: 0;
  --composer-inset: clamp(18px, 2.5vw, 30px);
  scroll-padding-top: 68px;
}
.article-format-toolbar {
  position: sticky;
  top: 0;
  z-index: 30;
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 0 calc(-1 * var(--composer-inset)) 18px;
  padding: 0 var(--composer-inset);
  min-height: 52px;
  border-bottom: 1px solid var(--field-border);
  background: color-mix(in srgb, var(--surface-solid) 96%, transparent);
  box-shadow: 0 3px 12px rgb(28 43 68 / 6%);
  backdrop-filter: blur(16px);
}
#article-format-toolbar {
  min-width: 0;
}
.composer-jumps {
  display: flex;
  gap: 2px;
  margin-left: 6px;
  padding-left: 6px;
  border-left: 1px solid var(--border);
}
.composer-jumps button {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  color: var(--subtle);
  border-radius: 6px;
}
.composer-jumps button:hover {
  background: var(--accent-soft);
  color: var(--accent);
}
.article-editor-form,
.article-writing-card,
.article-content-field {
  grid-template-columns: minmax(0, 1fr);
  min-width: 0;
}
@media (max-width: 680px) {
  .dashboard-main.composing {
    --composer-inset: 14px;
  }
  .article-format-toolbar {
    top: var(--site-header-height);
    padding: 0 8px;
  }
  .dashboard-main.composing .editor-card,
  .dashboard-main.composing .article-writing-card {
    padding: 12px;
  }
}
.article-writing-card {
  display: grid;
  gap: 8px;
  padding: clamp(18px, 2.8vw, 30px);
  border: 1px solid var(--field-border);
  border-radius: 17px;
  background: color-mix(in srgb, var(--surface-solid) 88%, transparent);
}
.article-title-field {
  gap: 4px;
}
.article-title-input {
  width: 100%;
  padding: 8px 4px 14px !important;
  border: 0 !important;
  border-bottom: 1px solid var(--border) !important;
  border-radius: 0 !important;
  outline: 0;
  background: transparent !important;
  color: var(--ink) !important;
  font: 700 clamp(24px, 3vw, 34px) / 1.45 var(--font-display) !important;
}
.article-title-input::placeholder {
  color: #a8b1c3;
  font-weight: 600;
}
.article-title-input:focus {
  border-bottom-color: color-mix(in srgb, var(--accent) 55%, var(--border)) !important;
}
.article-content-field {
  gap: 4px;
}
.article-content-field > span {
  color: var(--muted);
  font-size: 12px;
  font-weight: 600;
}
.article-details-panel {
  display: grid;
  gap: 16px;
  padding: clamp(17px, 2.4vw, 24px);
  border: 1px solid var(--field-border);
  border-radius: 17px;
  background: color-mix(in srgb, var(--surface-solid) 82%, transparent);
}
.article-details-panel .category-field,
.article-details-panel .tag-field {
  gap: 9px;
}
.category-field {
  display: grid;
  gap: 8px;
  font-size: 14px;
  font-weight: 650;
}
.category-options {
  display: flex;
  flex-wrap: wrap;
  gap: 9px;
}
.category-option {
  min-width: 88px;
  padding: 9px 18px;
  border: 1px solid rgb(28 35 52 / 11%);
  border-radius: 10px;
  color: #566174;
  background: #fff;
  font-size: 14px;
  font-weight: 600;
  transition:
    color 0.16s ease,
    border-color 0.16s ease,
    background 0.16s ease,
    box-shadow 0.16s ease;
}
.category-option:hover {
  color: #3f68d8;
  border-color: rgb(79 125 243 / 30%);
  background: #f3f7ff;
}
.category-option.active {
  color: #fff;
  border-color: transparent;
  background: linear-gradient(135deg, #4f7df3, #3f68d8);
  box-shadow: 0 8px 20px rgb(63 104 216 / 22%);
}
.editor-form label,
.editor-form-field {
  display: grid;
  gap: 7px;
  font-size: 14px;
  font-weight: 650;
}
.field-label-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
}
.field-label-row small {
  color: var(--muted);
  font-size: 12px;
  font-weight: 400;
}
.field-label-row small.over-limit {
  color: var(--danger);
}
.field-hint {
  color: var(--muted);
  font-size: 12px;
  line-height: 1.7;
  font-weight: 400;
}
.composing .editor-form,
.composing .editor-form-field {
  grid-template-columns: minmax(0, 1fr);
  min-width: 0;
}
.editor-form input:not([type='file']),
.editor-form textarea {
  width: 100%;
  padding: 11px 12px;
  border: 1px solid var(--field-border);
  border-radius: 10px;
  background: var(--surface-solid);
  color: var(--ink);
}
.editor-form textarea {
  resize: vertical;
  line-height: 1.75;
}
/* 摘要改成随内容自动长高 初始高度仍约等于两行 */
.editor-form textarea.auto-grow {
  resize: none;
  min-height: 62px;
  max-height: 320px;
  overflow-y: auto;
}
.editor-form input[type='file'] {
  max-width: 100%;
  padding: 10px;
  border: 1px dashed var(--field-border);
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

.dashboard-shell {
  display: grid;
  grid-template-columns: 224px minmax(0, 1fr);
  height: 100%;
  min-height: 0;
  overflow: hidden;
  /* 后台同样浮在全局封面之上：白板留出大半透明度并磨砂，底图才透得出来 */
  background: rgb(255 255 255 / 34%);
  backdrop-filter: blur(16px) saturate(1.1);
  -webkit-backdrop-filter: blur(16px) saturate(1.1);
}
/* 深色模式下后台仍是浅色面板 只是不再透出偏暗的封面 */
:global(.dark) .dashboard-shell {
  background: rgb(247 250 255 / 88%);
}
.dashboard-sidebar {
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow-y: auto;
  padding: 20px 14px;
  color: #e9edf5;
  background: #1d2534;
}
.dashboard-brand,
.dashboard-profile {
  display: flex;
  align-items: center;
  gap: 10px;
}
.dashboard-brand {
  padding: 3px 7px 20px;
}
.dashboard-brand > span {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 12px;
  background: linear-gradient(135deg, #6f96f2, #62c9b1);
}
.dashboard-brand > div,
.dashboard-profile > div {
  display: grid;
  gap: 2px;
}
.dashboard-brand strong {
  font: 700 16px/1.2 var(--font-display);
}
.dashboard-brand small,
.dashboard-profile span {
  color: #9da8bc;
  font-size: 12px;
}
.dashboard-profile {
  padding: 13px;
  border: 1px solid rgb(255 255 255 / 8%);
  border-radius: 15px;
  background: rgb(255 255 255 / 5%);
}
.dashboard-profile img {
  border-radius: 13px;
  object-fit: cover;
}
.dashboard-profile strong {
  color: #fff;
  font-size: 13px;
}
.dashboard-nav {
  display: grid;
  gap: 4px;
  margin-top: 18px;
}
.dashboard-nav button {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  min-height: 42px;
  padding: 9px 11px;
  border-radius: 11px;
  color: #aeb8ca;
  text-align: left;
  font-size: 13px;
}
.dashboard-nav button:hover,
.dashboard-nav button.active {
  color: #fff;
  background: rgb(255 255 255 / 10%);
}
.dashboard-nav button.active {
  box-shadow: inset 3px 0 #6f96f2;
}
.nav-count {
  min-width: 20px;
  margin-left: auto;
  padding: 2px 6px;
  border-radius: 999px;
  color: #fff;
  background: var(--danger);
  text-align: center;
  font-size: 12px;
}
.dashboard-back {
  margin-top: auto;
  padding: 11px;
  border-top: 1px solid rgb(255 255 255 / 9%);
  color: #9da8bc;
  font-size: 12px;
}
.dashboard-back:hover {
  color: #fff;
}
.dashboard-main {
  height: 100%;
  min-width: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: clamp(18px, 2.5vw, 30px);
}
.dashboard-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 18px;
}
.dashboard-header h1 {
  margin: 4px 0;
  color: #20283a;
  font: 700 clamp(24px, 3vw, 32px)/1.25 var(--font-display);
}
.dashboard-header p {
  margin: 0;
  color: #7a8497;
  font-size: 12px;
}
.dashboard-header-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 10px;
}
.dashboard-panel,
.content-card {
  background: rgb(255 255 255 / 78%);
  border: 1px solid rgb(28 35 52 / 8%);
  border-radius: 17px;
  box-shadow: 0 8px 28px rgb(33 42 61 / 5%);
}
.content-card {
  padding: clamp(18px, 2.5vw, 26px);
  margin-bottom: 16px;
}
.metric-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 13px;
  margin-bottom: 16px;
}
.metric-card {
  display: grid;
  gap: 5px;
  padding: 18px;
  border: 1px solid rgb(28 35 52 / 8%);
  border-radius: 16px;
  background: linear-gradient(145deg, rgb(255 255 255 / 86%), rgb(250 251 254 / 72%));
  box-shadow: 0 8px 24px rgb(33 42 61 / 5%);
}
.metric-card > span {
  color: #7b8597;
  font-size: 12px;
}
.metric-card strong {
  color: #253047;
  font-size: 28px;
  font-weight: 650;
}
.metric-card small {
  color: #9ba3b2;
  font-size: 12px;
}
.overview-columns {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}
.section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin-bottom: 16px;
}
.section-heading h2 {
  margin: 3px 0 0;
  color: #263047;
  font: 700 20px/1.35 var(--font-display);
}
.section-count {
  color: #8b94a7;
  font-size: 12px;
}
.compact-list,
.table-list {
  display: grid;
  gap: 8px;
}
.compact-list {
  padding: 0;
  list-style: none;
}
.compact-list li,
.table-row {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
  padding: 11px;
  border: 1px solid rgb(28 35 52 / 7%);
  border-radius: 12px;
  background: #fafbfc;
}
.compact-list li > div,
.table-row > div:not(.row-actions) {
  display: grid;
  gap: 3px;
  min-width: 0;
}
.compact-list img,
.table-row > img {
  flex: 0 0 auto;
  border-radius: 9px;
  object-fit: cover;
  background: #f1f3f7;
}
.compact-list strong,
.table-row strong {
  color: #2d3546;
  font-size: 13px;
  overflow-wrap: anywhere;
}
.compact-list small,
.table-row small {
  color: #929bab;
  font-size: 12px;
  overflow-wrap: anywhere;
}
.compact-list button {
  margin-left: auto;
  color: #d96e92;
  font-size: 12px;
}
.table-row {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
}
.table-row.user-row {
  grid-template-columns: auto minmax(0, 1fr) auto auto;
}
.table-row.notice-row {
  grid-template-columns: minmax(0, 1fr) auto;
}
.notice-row > div {
  display: grid;
  gap: 5px;
}
.notice-row-content {
  color: var(--subtle);
  line-height: 1.7;
}
.notice-row-content :deep(.article-prose) {
  font-size: 13px;
  line-height: 1.7;
}
.table-row.link-admin-row {
  grid-template-columns:
    minmax(110px, 0.6fr) minmax(190px, 1fr) minmax(220px, 1.25fr)
    auto auto;
}
.link-admin-name,
.link-admin-address,
.link-admin-description {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.link-admin-name {
  color: #2d3546;
  font-size: 13px;
}
.link-admin-address {
  color: #4f7df3;
  font-size: 12px;
}
.link-admin-description {
  color: #7d8798;
  font-size: 12px;
}
.comment-admin-row {
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: start;
}
.comment-admin-main {
  display: grid;
  gap: 8px;
  min-width: 0;
}
.comment-admin-content {
  margin: 0;
  color: #2d374b;
  font-size: 16px;
  font-weight: 650;
  line-height: 1.6;
  overflow-wrap: anywhere;
}
.comment-admin-meta {
  margin: 0;
  color: #171b22;
  font-size: 12px;
  font-weight: 400;
  line-height: 1.7;
  overflow-wrap: anywhere;
}
.comment-admin-heading {
  align-items: flex-start;
}
.comment-heading-tools {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 9px 14px;
}
.comment-page-size {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: #7d8798;
  font-size: 12px;
}
.comment-page-size select {
  height: 32px;
  padding: 0 8px;
  border: 1px solid rgb(28 35 52 / 12%);
  border-radius: 9px;
  color: #46536b;
  background: #fff;
  font-size: 13px;
}
.status-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 58px;
  padding: 5px 8px;
  border-radius: 999px;
  color: #287e68;
  background: #e9f9f4;
  font-size: 12px;
}
.status-pill.danger {
  color: #b34f67;
  background: #fff0f4;
}
.row-actions {
  display: flex;
  align-items: center;
  gap: 7px;
}
.row-actions button,
.primary-button,
.secondary-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  min-height: 34px;
  padding: 7px 11px;
  border: 1px solid rgb(28 35 52 / 8%);
  border-radius: 9px;
  color: #566174;
  background: #fff;
  font-size: 12px;
}
/* 行内操作按钮需要更好点中 编辑/删除/公告删除共用这一组尺寸 */
.row-actions button {
  min-height: 40px;
  padding: 9px 16px;
  border-radius: 10px;
  font-size: 14px;
}
.row-actions button.success {
  color: #287e68;
  background: #ecfaf6;
}
.row-actions button.danger {
  color: #bc536d;
  background: #fff2f5;
}
.row-actions button:disabled {
  cursor: not-allowed;
  filter: grayscale(0.7);
  opacity: 0.42;
}
.primary-button {
  color: #fff;
  border-color: transparent;
  background: linear-gradient(135deg, #4f7df3, #3f68d8);
  font-weight: 650;
}
.secondary-button {
  color: #4f5b70;
  background: #fff;
}
.primary-button:disabled,
.secondary-button:disabled {
  cursor: not-allowed;
  filter: grayscale(0.55);
  opacity: 0.5;
}
.load-more {
  margin-top: 13px;
}
.review-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}
.review-card {
  display: grid;
  gap: 10px;
  padding: 15px;
  border: 1px solid rgb(28 35 52 / 8%);
  border-radius: 14px;
  background: #fafbfc;
}
.review-head {
  display: flex;
  align-items: center;
  gap: 10px;
}
.review-head img {
  border-radius: 11px;
  object-fit: cover;
}
.review-head > div {
  display: grid;
  gap: 2px;
  min-width: 0;
}
.review-head a {
  overflow: hidden;
  color: #8b94a7;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.review-card > p {
  margin: 0;
  color: #606b7f;
  font-size: 12px;
  line-height: 1.7;
}
.review-card > small {
  color: #9aa2b1;
  font-size: 12px;
  overflow-wrap: anywhere;
}
.comment-review {
  grid-template-columns: minmax(0, 1fr) auto;
}
.agent-summary {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-items: center;
  gap: 10px;
  padding: 14px;
  margin-bottom: 18px;
  border-radius: 13px;
  background: #f7f8fb;
}
.agent-role-notice {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 11px 13px;
  margin: 0 0 16px;
  border: 1px solid rgb(188 83 109 / 20%);
  border-radius: 11px;
  color: #a34d64;
  background: #fff5f8;
  font-size: 13px;
  line-height: 1.7;
}
.agent-control-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  margin-bottom: 18px;
}
.agent-control-copy {
  max-width: 620px;
  margin: 0;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.8;
}
.agent-power-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  gap: 10px;
  min-width: 178px;
  min-height: 54px;
  padding: 13px 24px;
  border: 1px solid rgb(79 125 243 / 24%);
  border-radius: 15px;
  color: #fff;
  background: linear-gradient(135deg, #4f7df3, #3f68d8);
  box-shadow: 0 10px 24px rgb(63 104 216 / 20%);
  font-size: 15px;
  font-weight: 700;
  transition:
    transform 0.18s ease,
    box-shadow 0.18s ease;
}
.agent-power-button.danger {
  border-color: rgb(188 83 109 / 24%);
  background: linear-gradient(135deg, #d96e92, #bc536d);
  box-shadow: 0 10px 24px rgb(188 83 109 / 18%);
}
.agent-power-button:not(:disabled):hover {
  transform: translateY(-1px);
  box-shadow: 0 13px 28px rgb(63 104 216 / 25%);
}
.agent-power-button.danger:not(:disabled):hover {
  box-shadow: 0 13px 28px rgb(188 83 109 / 24%);
}
.agent-power-button:disabled {
  cursor: not-allowed;
  filter: grayscale(0.7);
  opacity: 0.48;
  box-shadow: none;
}
.agent-knowledge {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding: 12px 14px;
  margin-bottom: 18px;
  border: 1px dashed var(--border);
  border-radius: 13px;
}
.agent-knowledge p {
  margin: 0;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.8;
}
.agent-knowledge-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-left: auto;
}
.agent-summary > div {
  display: grid;
  gap: 3px;
}
.agent-summary span {
  color: #929baa;
  font-size: 12px;
}
.agent-summary strong {
  color: #334056;
  font-size: 12px;
  overflow-wrap: anywhere;
}
.agent-blog-section {
  padding-top: 18px;
  margin-top: 4px;
  border-top: 1px solid var(--border);
}
.agent-blog-row {
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: start;
}
.agent-blog-main {
  display: grid;
  gap: 6px;
  min-width: 0;
}
.agent-blog-content {
  max-height: 190px;
  overflow: hidden;
  color: #5f6a7d;
  overflow-wrap: anywhere;
}
.agent-blog-content :deep(.article-prose) {
  font-size: 13px;
  line-height: 1.7;
}
.agent-blog-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  color: #929bab;
  font-size: 11px;
  overflow-wrap: anywhere;
}
.agent-blog-chunk {
  padding-left: 8px;
  border-left: 1px solid #d9dee8;
  color: #6f7b90;
  font-weight: 600;
}
.knowledge-form :deep(.editor-surface) {
  min-height: 280px;
}
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 13px;
}
.form-grid label.full {
  grid-column: 1 / -1;
}
.agent-form .primary-button {
  justify-self: start;
}
.dashboard-main .manage-message {
  margin-bottom: 12px;
}
@media (max-width: 900px) {
  .dashboard-shell {
    grid-template-columns: 190px minmax(0, 1fr);
  }
  .metric-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .overview-columns,
  .review-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .agent-summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .table-row.link-admin-row {
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: start;
  }
  .table-row.link-admin-row > :not(.row-actions) {
    grid-column: 1;
  }
  .table-row.link-admin-row > .row-actions {
    grid-column: 2;
    grid-row: 1 / span 4;
  }
}
@media (max-width: 680px) {
  .dashboard-shell {
    display: block;
    height: auto;
    min-height: 0;
    overflow: visible;
  }
  .dashboard-sidebar {
    display: block;
    overflow: visible;
    padding: 13px;
  }
  .dashboard-profile,
  .dashboard-back {
    display: none;
  }
  .dashboard-brand {
    padding-bottom: 12px;
  }
  .dashboard-nav {
    display: flex;
    overflow-x: auto;
    margin-top: 0;
    padding-bottom: 4px;
  }
  .dashboard-nav button {
    width: auto;
    flex: 0 0 auto;
    min-height: 36px;
    padding: 7px 10px;
  }
  .dashboard-nav button.active {
    box-shadow: none;
  }
  .dashboard-main {
    height: auto;
    overflow: visible;
    padding: 14px;
  }
  .dashboard-header {
    align-items: flex-start;
  }
  .dashboard-header-actions {
    justify-content: flex-start;
  }
  .comment-admin-heading {
    flex-direction: column;
  }
  .comment-heading-tools {
    justify-content: flex-start;
  }
  .metric-grid,
  .form-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .form-grid label.full {
    grid-column: auto;
  }
  .table-row,
  .table-row.user-row,
  .comment-review {
    grid-template-columns: auto minmax(0, 1fr);
  }
  .table-row .row-actions,
  .table-row .status-pill {
    grid-column: 1 / -1;
    justify-self: end;
  }
  .agent-summary {
    grid-template-columns: minmax(0, 1fr);
  }
  .agent-control-row {
    align-items: flex-start;
    flex-direction: column;
  }
  .agent-power-button {
    width: 100%;
  }
  .agent-blog-row {
    grid-template-columns: minmax(0, 1fr);
  }
}
/* 创作入口 取代原先的个人主页按钮 */
.compose-entry {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 14px 6px 6px;
  border: 1px solid rgb(79 125 243 / 22%);
  border-radius: 999px;
  color: #3f68d8;
  background: #fff;
  font-size: 13px;
  transition:
    transform 0.18s ease,
    box-shadow 0.18s ease;
}
.compose-entry:not(:disabled):hover {
  transform: translateY(-1px);
  box-shadow: 0 10px 24px rgb(63 104 216 / 18%);
}
.compose-entry:disabled {
  cursor: not-allowed;
  color: #8e98aa;
  border-color: rgb(28 35 52 / 10%);
  background: #f4f6f9;
  filter: grayscale(0.75);
  opacity: 0.58;
}
.compose-entry:disabled .compose-plus {
  background: #b9c0cc;
}
.compose-plus {
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  color: #fff;
  background: linear-gradient(135deg, #4f7df3, #62c9b1);
}
.article-row-meta {
  color: #97a1b3;
  font-size: 11px;
  letter-spacing: 0.02em;
}
.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 15px;
}
.pager-page {
  min-width: 34px;
  height: 34px;
  border: 1px solid rgb(28 35 52 / 9%);
  border-radius: 9px;
  color: #566174;
  background: #fff;
  font-size: 13px;
}
.pager-page.active {
  color: #fff;
  border-color: transparent;
  background: linear-gradient(135deg, #4f7df3, #3f68d8);
  font-weight: 650;
}
.pager-page:disabled,
.pager-step:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}
.comment-pager {
  margin-top: 20px;
}
.pager-step {
  height: 34px;
  padding: 0 12px;
  border: 1px solid rgb(28 35 52 / 9%);
  border-radius: 9px;
  color: #566174;
  background: #fff;
  font-size: 13px;
}
.pager-step:not(:disabled):hover,
.pager-page:not(:disabled):hover {
  color: #3f68d8;
  border-color: rgb(79 125 243 / 28%);
}
.pager-page.active:not(:disabled):hover {
  color: #fff;
  border-color: transparent;
}
.pager-ellipsis {
  display: inline-grid;
  place-items: center;
  width: 28px;
  height: 34px;
  color: #9aa3b3;
  font-size: 14px;
}
/* 封面上传 放在标题之上 采用“从本地上传”方框 */
.cover-field {
  display: grid;
  gap: 7px;
  font-size: 14px;
  font-weight: 650;
}
.cover-picker-row {
  display: flex;
  align-items: stretch;
  gap: 12px;
  flex-wrap: wrap;
}
.cover-picker {
  display: grid;
  place-items: center;
  gap: 6px;
  width: 168px;
  min-height: 112px;
  padding: 10px;
  border: 1px dashed rgb(116 146 181 / 55%);
  border-radius: 12px;
  color: #7c8798;
  background: color-mix(in srgb, var(--surface-solid) 70%, transparent);
  font-size: 13px;
}
.cover-picker:hover {
  border-color: #4f7df3;
  color: #4f7df3;
  background: #f2f6ff;
}
.cover-picker img {
  width: 100%;
  height: 92px;
  object-fit: cover;
  border-radius: 9px;
}
.cover-side {
  flex: 1 1 200px;
  min-width: 0;
  display: grid;
  align-content: center;
  justify-items: start;
  gap: 4px;
}
.cover-name {
  margin: 0;
  color: #2f3b52;
  font-size: 13px;
  font-weight: 650;
  overflow-wrap: anywhere;
}
.cover-hint {
  margin: 0;
  color: #8b94a7;
  font-size: 12px;
  line-height: 1.8;
}
/* 标签选择器 候选项只来自已发布文章 */
.tag-field {
  display: grid;
  gap: 7px;
  font-size: 14px;
  font-weight: 650;
}
.tag-chips {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.tag-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px 6px 11px;
  border: 1px solid rgb(79 125 243 / 28%);
  border-radius: 9px;
  color: #3f68d8;
  background: #edf3ff;
  font-size: 13px;
  font-weight: 600;
}
.tag-chip button {
  display: grid;
  place-items: center;
  width: 17px;
  height: 17px;
  border-radius: 50%;
  color: #7b8fbf;
  background: rgb(255 255 255 / 76%);
}
.tag-chip button:hover {
  color: #fff;
  background: #bc536d;
}
.tag-add {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 7px 12px;
  border: 1px dashed rgb(116 146 181 / 55%);
  border-radius: 9px;
  color: #4f7df3;
  background: none;
  font-size: 13px;
  font-weight: 600;
}
.tag-add:hover {
  border-color: #4f7df3;
  background: #f2f6ff;
}
.tag-picker {
  display: grid;
  gap: 11px;
  padding: 15px;
  border: 1px solid rgb(28 35 52 / 10%);
  border-radius: 13px;
  background: #fff;
  box-shadow: 0 16px 38px rgb(25 32 48 / 12%);
}
.tag-picker-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 15px;
}
.tag-picker-head button {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border-radius: 8px;
  color: #7b8597;
  background: none;
}
.tag-picker-head button:hover {
  color: #bc536d;
  background: #fff2f5;
}
.tag-search {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--field-border);
  border-radius: 10px;
  background: var(--surface-solid);
  color: var(--ink);
  font-weight: 400;
}
.tag-options {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  max-height: 190px;
  overflow-y: auto;
}
.tag-option {
  padding: 6px 11px;
  border: 1px solid rgb(28 35 52 / 8%);
  border-radius: 8px;
  color: #46536b;
  background: #f4f6fa;
  font-size: 13px;
  font-weight: 500;
}
.tag-option:hover {
  color: #3f68d8;
  background: #edf3ff;
}
.tag-empty {
  margin: 0;
  color: #8b94a7;
  font-size: 13px;
  line-height: 1.8;
  font-weight: 400;
}
.tag-count {
  margin: 0;
  color: #97a1b3;
  font-size: 12px;
  text-align: right;
  font-weight: 400;
}
.editor-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
</style>
