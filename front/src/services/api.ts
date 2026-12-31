import { z } from 'zod'
import type { ArticleArchiveItem, BlogRepository, Post, PostCategory, PostDetail } from '@/types/blog'
import { toTimestamp } from '@/utils/format'
import { safeAvatarUrl, safeExternalUrl, safeImageUrl } from '@/utils/url'
import { ApiError, parseApiJson } from './http'
import {
  backendRequest,
  backendStreamRequest,
  int64Id,
  jsonBody,
  recoverOptionalSession,
  selfLinksSchema,
  tokenVault,
  type AuthMode,
  type FriendApplication,
  type SelfLink,
  type UserInfo,
} from './backend'

const id = z.union([z.string(), z.number()]).transform(String)
const articleSummary = z.object({
  article_id: id,
  publisher_id: id.nullish().transform((value) => value ?? ''),
  title: z.string(),
  information: z.string(),
  cover: z.string(),
  category: z
    .string()
    .nullish()
    .transform((value) => value ?? ''),
  /** 兼容旧版 API 把 category 错误序列化到 content 的列表响应。 */
  content: z.string().nullish(),
  tags: z
    .array(z.string())
    .nullish()
    .transform((value) => value ?? []),
  created_at: z.union([z.number(), z.string()]),
})
const articlePage = z.object({
  articles_list: z
    .array(articleSummary)
    .nullish()
    .transform((value) => value ?? []),
  total_count: z.union([z.number(), z.string()]).nullish(),
})
const articleDetail = z.object({
  article: articleSummary.extend({
    content: z.string(),
    updated_at: z.string(),
    status: z.number().nullish(),
  }),
})
const noticeSchema = z.object({
  title: z.string(),
  message: z.string(),
  publisher: z.string(),
  time: z.union([z.number(), z.string()]),
})
const noticeList = z.object({
  total: z.coerce.number().int().nonnegative(),
  notices: z
    .array(noticeSchema)
    .nullish()
    .transform((value) => value ?? []),
})
const userInfoSchema = z.object({
  province: z.string().catch(''),
  city: z.string().catch(''),
  id,
  Role: z.number().optional(),
  role: z.number().optional(),
  is_blacklisted: z.boolean().nullish(),
  self_link: selfLinksSchema,
  username: z
    .string()
    .nullish()
    .transform((value) => value ?? ''),
  email: z
    .string()
    .nullish()
    .transform((value) => value ?? ''),
  avatar: z
    .string()
    .nullish()
    .transform((value) => value ?? ''),
  age: z
    .number()
    .nullish()
    .transform((value) => value ?? 0),
  gender: z
    .number()
    .nullish()
    .transform((value) => value ?? 0),
  self_introduction: z
    .string()
    .nullish()
    .transform((value) => value ?? ''),
})
const usersSchema = z.object({
  users: z
    .array(userInfoSchema)
    .nullish()
    .transform((value) => value ?? []),
  total: z.union([z.number(), z.string()]).nullish(),
  total_count: z.union([z.number(), z.string()]).nullish(),
})
const commentSchema = z.object({
  comment_id: id,
  parent_id: id.nullish(),
  speaker_id: z.string().nullish(),
  speaker_name: z.string(),
  speaker_avatar: z.string(),
  content: z.string(),
  speak_time: z.union([z.number(), z.string()]),
  count: z.union([z.number(), z.string()]).optional(),
})
const replySchema = commentSchema.omit({ count: true })
const interactionSchema = z.object({
  logged_in: z.boolean().nullish(),
  articleInteraction: z
    .object({
      article_id: id,
      liked: z.boolean().nullish(),
      collected: z.boolean().nullish(),
      like_count: z.union([z.number(), z.string()]).nullish(),
      collect_count: z.union([z.number(), z.string()]).nullish(),
      view_count: z.union([z.number(), z.string()]).nullish(),
      err: z.boolean().nullish(),
    })
    .nullish(),
  // 兼容旧版平铺响应。
  liked: z.boolean().nullish(),
  collected: z.boolean().nullish(),
  like_count: z.union([z.number(), z.string()]).nullish(),
  collect_count: z.union([z.number(), z.string()]).nullish(),
  view_count: z.union([z.number(), z.string()]).nullish(),
})
const interactionCount = z
  .union([z.number(), z.string()])
  .nullish()
  .transform((value) => {
    if (value === null || value === undefined || value === '') return 0
    const count = Number(value)
    return Number.isFinite(count) ? count : 0
  })
const articleListInteractionSchema = z.object({
  article_id: id,
  liked: z.boolean().nullish(),
  collected: z.boolean().nullish(),
  like_count: interactionCount,
  collect_count: interactionCount,
  view_count: interactionCount,
  err: z.boolean().nullish(),
})
const articleListInteractionResponse = z.object({
  articleInteractions: z
    .array(articleListInteractionSchema)
    .nullish()
    .transform((value) => value ?? []),
})
const publishArticleResponse = z.object({
  article_id: id,
})
const fileImageUploadResponse = z.object({
  file_name: z.string().min(1),
})

export interface AgentSessionItem {
  id: string
  title: string
  createdAt: number
}
export interface AgentSource {
  articleId: string
  title: string
  snippet: string
  score: number
  chunkIndex: number
}
export interface AgentSessionMessage {
  role: string
  content: string
  at: number
  sources: AgentSource[]
}
export interface AgentSessionDetail {
  id: string
  title: string
  messages: AgentSessionMessage[]
}
export interface AgentStreamHandlers {
  onSession?: (sessionId: string, messageId: string) => void
  onSources?: (sources: AgentSource[]) => void
  onDelta?: (delta: string) => void
  onDone?: (message: string) => void
}
export interface AgentBlogItem {
  blogId: string
  chunkIndex: number
  title: string
  content: string
}
function mapAgentSources(value: unknown): AgentSource[] {
  if (!Array.isArray(value)) return []
  return value.flatMap((item) => {
    if (typeof item !== 'object' || item === null) return []
    const source = item as Record<string, unknown>
    const articleId = source.article_id
    if ((typeof articleId !== 'string' && typeof articleId !== 'number') || typeof source.title !== 'string')
      return []
    const score = Number(source.score)
    const chunkIndex = Number(source.chunk_index)
    return [
      {
        articleId: String(articleId),
        title: source.title,
        snippet: typeof source.snippet === 'string' ? source.snippet : '',
        score: Number.isFinite(score) ? score : 0,
        chunkIndex: Number.isFinite(chunkIndex) ? chunkIndex : 0,
      },
    ]
  })
}
function parseAgentStreamFrame(frame: string): Record<string, unknown> | undefined {
  const data = frame
    .split(/\r?\n/)
    .filter((line) => line.startsWith('data:'))
    .map((line) => line.slice(5).trimStart())
    .join('\n')
  if (!data) return undefined
  try {
    const payload = parseApiJson(data)
    if (typeof payload === 'object' && payload !== null) return payload as Record<string, unknown>
  } catch {
    throw new ApiError('服务返回了无法识别的流式数据。')
  }
  throw new ApiError('服务返回了无法识别的流式数据。')
}
/** 关于一栏：title 与 content 按序号一一对应，缺失的一侧留空 */
export interface AboutSection {
  title: string
  content: string
}
export interface AboutPageData {
  field: string
  information: string
  sections: AboutSection[]
}
export interface NoticeAdminItem {
  id: string
  publisher: string
  title: string
  message: string
  createdAt: number
}
export interface NoticeAdminPage {
  items: NoticeAdminItem[]
  totalCount: number
}
export interface UserPageResult {
  items: UserInfo[]
  totalCount: number
  hasMore: boolean
}
export interface CommentItem {
  id: string
  parentId: string
  speakerId?: string
  name: string
  avatar: string
  content: string
  publishedAt: number
  replyCount?: number
  children?: CommentItem[]
}
export interface ArticleInteraction {
  loggedIn: boolean
  liked: boolean
  collected: boolean
  likeCount: number
  collectCount: number
  viewCount: number
}
export interface ArticleListInteraction {
  articleId: string
  liked: boolean
  collected: boolean
  likeCount: number
  collectCount: number
  viewCount: number
  err: boolean
}
export interface ArticlePageResult {
  items: Post[]
  totalCount: number
  hasMore: boolean
}
export interface FriendLinkAdminItem {
  id: string
  name: string
  link: string
  logo: string
  description: string
  applicant: string
  email: string
  status: number
  createdAt: number
}
export interface CommentAdminItem {
  id: string
  address: string
  parentId: string
  rootId: string
  speakerId: string
  content: string
  status: number
  createdAt: number
}
export interface CommentAdminPage {
  items: CommentAdminItem[]
  totalCount: number
  hasMore: boolean
}

function mappedCategory(...values: Array<string | null | undefined>): PostCategory | '' {
  for (const value of values) {
    if (value === '学习' || value === '生活' || value === '游戏' || value === '阅读' || value === '分享')
      return value
  }
  return ''
}
function mappedPost(dto: z.infer<typeof articleSummary>, legacyCategory?: string | null): Post {
  return {
    id: dto.article_id,
    title: dto.title,
    excerpt: dto.information,
    cover: safeImageUrl(dto.cover),
    category: mappedCategory(dto.category, legacyCategory),
    tags: dto.tags,
    publisherId: dto.publisher_id,
    publishedAt: toTimestamp(dto.created_at),
  }
}
function mappedArticleList(list: Array<z.infer<typeof articleSummary>>): Post[] {
  return list.map((item) => mappedPost(item, item.content))
}
function mappedFriendLogo(value: string): string {
  if (/^https?:\/\//i.test(value)) return safeImageUrl(value)
  const baseName = value.replace(/\.jpg$/i, '')
  return baseName
    ? safeImageUrl(`${baseName}.jpg`, import.meta.env.VITE_FRIENDLINK_LOGO_BASE || '/static/friendlink/')
    : ''
}
function mappedUser(value: z.infer<typeof userInfoSchema>): UserInfo {
  return {
    id: value.id,
    role: value.Role ?? value.role ?? 0,
    username: value.username,
    email: value.email,
    avatar: safeAvatarUrl(value.avatar),
    age: value.age,
    gender: value.gender,
    selfIntroduction: value.self_introduction,
    selfLinks: value.self_link,
    province: value.province,
    city: value.city,
    isBlacklisted: value.is_blacklisted === true,
  }
}
/** 兼容 goctl 当前错误 struct tag 导致的字段名回退。 */
function normalizedArticleListInteractionPayload(raw: unknown): unknown {
  if (typeof raw !== 'object' || raw === null) return raw
  const payload = raw as Record<string, unknown>
  const rawItems =
    payload.articleInteractions ??
    payload.ArticleInteractions ??
    payload['articleInteractions\t'] ??
    payload.article_interactions
  if (!Array.isArray(rawItems)) return { ...payload, articleInteractions: [] }

  return {
    ...payload,
    articleInteractions: rawItems.map((item) => {
      if (typeof item !== 'object' || item === null) return item
      const value = item as Record<string, unknown>
      return {
        ...value,
        view_count: value.view_count ?? value.ViewCount,
      }
    }),
  }
}
function mappedComment(value: z.infer<typeof commentSchema> | z.infer<typeof replySchema>): CommentItem {
  const count = 'count' in value ? Number(value.count) : undefined
  return {
    id: value.comment_id,
    parentId: value.parent_id == null ? '0' : String(value.parent_id),
    speakerId: value.speaker_id?.trim() || undefined,
    name: value.speaker_name,
    avatar: safeAvatarUrl(value.speaker_avatar),
    content: value.content,
    publishedAt: toTimestamp(value.speak_time),
    ...(Number.isFinite(count) ? { replyCount: count } : {}),
  }
}
function validated<T extends z.ZodType>(schema: T, raw: unknown): z.infer<T> {
  const parsed = schema.safeParse(raw)
  if (!parsed.success) throw new ApiError('接口数据格式与当前展示端不一致。')
  return parsed.data
}
function pageParams(page: number, pageSize: number): URLSearchParams {
  if (!Number.isInteger(page) || page < 1) throw new ApiError('页码必须大于零。')
  if (!Number.isInteger(pageSize) || pageSize < 5 || pageSize > 15)
    throw new ApiError('后端分页大小要求为 5 到 15 条。')
  return new URLSearchParams({ page: String(page), page_size: String(pageSize) })
}

export const apiRepository: BlogRepository = {
  async getArchive(signal): Promise<ArticleArchiveItem[]> {
    const raw = await backendRequest('article', '/archive', { signal })
    const records = validated(
      z.object({
        article_list: z.array(
          z.object({
            title: z.string(),
            action: z.enum(['publish', 'update']),
            action_time: z.union([z.number(), z.string()]),
          }),
        ),
      }),
      raw,
    ).article_list
    return records.map((item) => ({
      title: item.title,
      action: item.action,
      actionTime: toTimestamp(item.action_time),
    }))
  },
  async listPosts(query, signal) {
    const keyword = query.keyword.trim().slice(0, 100)
    const filters = {
      ...(query.category ? { category: query.category } : {}),
      ...(query.tag ? { tag: query.tag } : {}),
      ...(query.sort ? { sort: query.sort } : {}),
    }
    const raw = keyword
      ? await backendRequest('article', '/search', {
          ...jsonBody({
            query: keyword,
            page: query.page,
            page_size: query.pageSize,
            ...filters,
          }),
          signal,
        })
      : await backendRequest(
          'article',
          `/list?${new URLSearchParams({
            ...Object.fromEntries(pageParams(query.page, query.pageSize)),
            ...filters,
          })}`,
          { signal },
        )
    const data = validated(articlePage, raw)
    const totalCount = Number(data.total_count ?? 0)
    return {
      items: mappedArticleList(data.articles_list),
      totalCount: Number.isFinite(totalCount) ? totalCount : 0,
      hasMore: query.page * query.pageSize < totalCount,
    }
  },
  async getPost(postId, signal, options: { skipViewCount?: boolean; auth?: AuthMode } = {}) {
    if (!/^[1-9]\d*$/.test(postId)) throw new ApiError('文章地址不正确。', 404)
    const query = options.skipViewCount ? '?t=edit' : ''
    const raw = await backendRequest(
      'article',
      `/${encodeURIComponent(postId)}${query}`,
      { signal },
      options.auth,
    )
    const dto = validated(articleDetail, raw).article
    const post: PostDetail = {
      ...mappedPost(dto),
      content: dto.content,
      updatedAt: toTimestamp(dto.updated_at),
      ...(typeof dto.status === 'number' ? { status: dto.status } : {}),
    }
    return post
  },
  async getNotices(page, pageSize, signal) {
    const params = new URLSearchParams({ page: String(page), page_size: String(pageSize) })
    const raw = await backendRequest('notice', `/message/list?${params}`, { signal })
    const { notices, total } = validated(noticeList, raw)
    const items = notices.map((notice) => ({
      title: notice.title,
      message: notice.message,
      publisher: notice.publisher,
      publishedAt: toTimestamp(notice.time),
    }))
    return { items, totalCount: total }
  },
}

/** Identity routes: login is in the auth store; these methods cover verification, sign-up and recovery. */
export const identityApi = {
  async register(input: { id: string; password: string; email: string; verificationCode: string }) {
    return backendRequest(
      'identity',
      '/register',
      jsonBody({
        id: input.id,
        password: input.password,
        email: input.email,
        verification_code: input.verificationCode,
        verif_password: input.password,
      }),
    )
  },
  async forgotPassword(input: { id: string; email: string; verificationCode: string; newPassword: string }) {
    return backendRequest(
      'identity',
      '/forgetpassword',
      jsonBody({
        id: input.id,
        email: input.email,
        verification_code: input.verificationCode,
        new_password: input.newPassword,
        verif_password: input.newPassword,
      }),
    )
  },
  async sendVerificationCode(
    email: string,
    type: 'register' | 'login' | 'change_password' | 'forget_password',
  ) {
    return backendRequest('notice', '/email/verificationcode', jsonBody({ email, type }))
  },
}

type ImageField = 'avatar' | 'cover' | 'content' | 'comment' | 'friendlink' | 'station'

/** 上传使用当前登录用户 ID，删除由服务端从登录态核对文件归属。 */
export const fileApi = {
  async uploadImage(field: ImageField, operatorId: string, image: File): Promise<string> {
    const form = new FormData()
    form.set('field', field)
    form.set('operator_id', operatorId)
    form.set('image', image)
    const raw = await backendRequest(
      'file',
      '/upload/image',
      { method: 'POST', body: form },
      'required',
      60_000,
    )
    return validated(fileImageUploadResponse, raw).file_name
  },
  async deleteImageFile(field: ImageField, filename: string) {
    return backendRequest(
      'file',
      '/delete/image',
      jsonBody({ field, image_file_name: filename.replace(/\.jpg$/, '') }),
      'required',
    )
  },
}

export const userApi = {
  /** 站主账号 ID 由后端 /user/host 给出 前端不再硬编码 */
  async getServerOwner(): Promise<string> {
    const raw = await backendRequest('user', '/host')
    const hostId = validated(z.object({ host_id: id }), raw).host_id.trim()
    if (!hostId) throw new ApiError('站主账号返回为空。')
    return hostId
  },

  async getPublicProfile(userId: string, signal?: AbortSignal): Promise<UserInfo> {
    if (!userId || userId.length > 36) throw new ApiError('用户 ID 不正确。')
    const raw = await backendRequest('user', `/profile/${encodeURIComponent(userId)}`, {
      cache: 'no-store',
      signal,
    })
    const data = validated(z.object({ info: userInfoSchema }), raw)
    return mappedUser(data.info)
  },
  async getBatch(page = 1, size = 15): Promise<UserPageResult> {
    if (!Number.isInteger(page) || page < 1) throw new ApiError('页码必须大于零。')
    if (!Number.isInteger(size) || size < 5 || size > 15) throw new ApiError('每页用户数必须为 5 到 15。')
    const params = new URLSearchParams({ page: String(page), size: String(size) })
    const raw = await backendRequest('user', `/batchinfo?${params}`, {}, 'required')
    const data = validated(usersSchema, raw)
    const total = data.total ?? data.total_count
    const totalCount = total == null ? Number.NaN : Number(total)
    if (!Number.isSafeInteger(totalCount) || totalCount < 0) throw new ApiError('用户总数返回格式不正确。')
    return {
      items: data.users.map(mappedUser),
      totalCount,
      hasMore: page * size < totalCount,
    }
  },
  async updateInfo(input: {
    username?: string
    avatar?: string
    age?: number
    gender?: number
    selfIntroduction?: string
    selfLinks?: SelfLink[]
  }) {
    const payload: Record<string, unknown> = {
      username: input.username,
      age: input.age,
      gender: input.gender,
      self_introduction: input.selfIntroduction,
      self_link: input.selfLinks,
    }
    if (input.avatar) payload.avatar = input.avatar
    return backendRequest('user', '/updateinfo', jsonBody(payload), 'required')
  },
  async changePasswordById(oldPassword: string, newPassword: string) {
    return backendRequest(
      'user',
      '/changepassword/id',
      jsonBody({ old_password: oldPassword, new_password: newPassword }),
      'required',
    )
  },
  async changePasswordByEmail(email: string, verificationCode: string, newPassword: string) {
    return backendRequest(
      'user',
      '/changepassword/email',
      jsonBody({ email, verification_code: verificationCode, new_password: newPassword }),
      'required',
    )
  },
  async blacklist(userId: string) {
    return backendRequest('user', '/blackusers', jsonBody({ id: userId }), 'required')
  },
  async unblacklist(userId: string) {
    return backendRequest('user', '/unblackusers', jsonBody({ id: userId }), 'required')
  },
}

export const articleManagementApi = {
  async listByUser(userId: string, page = 1, pageSize = 9, signal?: AbortSignal): Promise<ArticlePageResult> {
    const params = pageParams(page, pageSize)
    params.set('user_id', userId)
    const raw = await backendRequest('article', `/list/publish?${params}`, { signal })
    const data = validated(articlePage, raw)
    const totalCount = Number(data.total_count ?? 0)
    return {
      items: mappedArticleList(data.articles_list),
      totalCount: Number.isFinite(totalCount) ? totalCount : data.articles_list.length,
      hasMore: page * pageSize < totalCount,
    }
  },
  async listEngagement(
    userId: string,
    fields: 'like' | 'collect',
    page = 1,
    pageSize = 9,
    signal?: AbortSignal,
  ): Promise<ArticlePageResult> {
    const params = pageParams(page, pageSize)
    params.set('user_id', userId)
    params.set('fields', fields)
    const raw = await backendRequest('article', `/list/like?${params}`, { signal })
    const data = validated(articlePage, raw)
    const totalCount = Number(data.total_count ?? 0)
    return {
      items: mappedArticleList(data.articles_list),
      totalCount: Number.isFinite(totalCount) ? totalCount : data.articles_list.length,
      hasMore: page * pageSize < totalCount,
    }
  },
  async getDetail(articleId: string) {
    const post = await apiRepository.getPost(articleId, undefined, {
      skipViewCount: true,
      auth: 'required',
    })
    return post
  },
  async publish(input: {
    title: string
    content: string
    cover: string
    category: PostCategory
    tags: string[]
    information: string
  }) {
    const form = new FormData()
    form.set('title', input.title.trim())
    form.set('content', input.content)
    form.set('cover', input.cover)
    form.set('category', input.category)
    form.set('information', input.information.trim())
    for (const tag of input.tags) form.append('tags', tag)

    const raw = await backendRequest('article', '/publish', { method: 'POST', body: form }, 'required')
    return {
      articleId: validated(publishArticleResponse, raw).article_id,
      raw,
    }
  },
  async update(input: {
    articleId: string
    title?: string
    content?: string
    cover?: string
    category?: PostCategory
    tags?: string[]
    information?: string
  }) {
    return backendRequest(
      'article',
      '/update/article',
      jsonBody({
        article_id: int64Id(input.articleId),
        title: input.title,
        content: input.content,
        cover: input.cover,
        category: input.category,
        tags: input.tags,
        information: input.information,
      }),
      'required',
    )
  },
  async uploadCover(cover: File, operatorId: string) {
    return fileApi.uploadImage('cover', operatorId, cover)
  },
  async uploadContentImage(image: File, operatorId: string): Promise<string> {
    return fileApi.uploadImage('content', operatorId, image)
  },
  async remove(articleId: string) {
    return backendRequest('article', '/delete', jsonBody({ article_id: int64Id(articleId) }), 'required')
  },
}

// 正文和列表分别用 logged_in、logined 标记身份。游客的 false 不能覆盖个人状态。
async function readInteraction(path: string, init: RequestInit = {}) {
  const accessToken = tokenVault.get()?.accessToken
  const read = () => backendRequest('comment', path, { ...init, cache: 'no-store' }, 'optional')
  const guest = (raw: unknown) =>
    typeof raw === 'object' &&
    raw !== null &&
    (('logged_in' in raw && raw.logged_in === false) || ('logined' in raw && raw.logined === false))
  const raw = await read()
  if (!accessToken || !guest(raw)) return raw
  await recoverOptionalSession(accessToken)
  if (!tokenVault.get()) throw new ApiError('请重新登录。', 401)
  const retry = await read()
  if (guest(retry)) throw new ApiError('暂时无法确认点赞和收藏状态，请稍后重试。')
  return retry
}

export const commentApi = {
  async adminList(page = 1, pageSize = 20): Promise<CommentAdminPage> {
    const params = new URLSearchParams({
      page: String(page),
      page_size: String(pageSize),
    })
    const raw = await backendRequest('comment', `/admin/comments?${params}`, {}, 'required')
    const data = validated(
      z.object({
        comments: z
          .array(
            z.object({
              comment_id: id,
              address: id,
              parent_id: id,
              root_id: id,
              speaker_id: z.string(),
              content: z.string(),
              status: z.number(),
              created_at: z.union([z.number(), z.string()]),
            }),
          )
          .nullish()
          .transform((value) => value ?? []),
        total_count: z.union([z.number(), z.string()]).nullish(),
      }),
      raw,
    )
    const totalCount = Number(data.total_count ?? 0)
    return {
      items: data.comments.map((item) => ({
        id: item.comment_id,
        address: item.address,
        parentId: item.parent_id,
        rootId: item.root_id,
        speakerId: item.speaker_id,
        content: item.content,
        status: item.status,
        createdAt: toTimestamp(item.created_at),
      })),
      totalCount: Number.isFinite(totalCount) ? totalCount : data.comments.length,
      hasMore: page * pageSize < totalCount,
    }
  },
  async deleteComment(commentId: string) {
    return backendRequest(
      'comment',
      `/admin/comments/${encodeURIComponent(commentId)}`,
      { method: 'DELETE' },
      'required',
    )
  },
  async interaction(articleId: string): Promise<ArticleInteraction> {
    const raw = await readInteraction(`/article/${encodeURIComponent(articleId)}/interaction`)
    const data = validated(interactionSchema, raw)
    const detail = data.articleInteraction
    if (detail?.err || (detail && detail.article_id !== articleId))
      throw new ApiError('文章互动数据暂不可用。')
    return {
      loggedIn: data.logged_in === true,
      liked: (detail?.liked ?? data.liked) === true,
      collected: (detail?.collected ?? data.collected) === true,
      likeCount: Number(detail?.like_count ?? data.like_count ?? 0),
      collectCount: Number(detail?.collect_count ?? data.collect_count ?? 0),
      viewCount: Number(detail?.view_count ?? data.view_count ?? 0),
    }
  },
  async articleListInteractions(articleIds: string[]): Promise<Record<string, ArticleListInteraction>> {
    const uniqueIds = [...new Set(articleIds)]
    if (!uniqueIds.length) return {}
    if (uniqueIds.some((articleId) => !/^[1-9]\d*$/.test(articleId)))
      throw new ApiError('文章编号格式不正确。')

    const raw = await readInteraction(
      '/articlelist/intercation',
      jsonBody({ article_ids: uniqueIds.map(int64Id) }),
    )
    const data = validated(articleListInteractionResponse, normalizedArticleListInteractionPayload(raw))

    return Object.fromEntries(
      data.articleInteractions.map((item) => [
        item.article_id,
        {
          articleId: item.article_id,
          liked: item.liked === true,
          collected: item.collected === true,
          likeCount: item.like_count,
          collectCount: item.collect_count,
          viewCount: item.view_count,
          err: item.err === true,
        },
      ]),
    )
  },
  async top(articleId: string) {
    const raw = await backendRequest(
      'comment',
      '/comment/top',
      jsonBody({ address: int64Id(articleId) }),
      'optional',
    )
    return validated(
      z.object({
        comments: z
          .array(commentSchema)
          .nullish()
          .transform((value) => value ?? []),
      }),
      raw,
    ).comments.map(mappedComment)
  },
  async replies(commentId: string) {
    const raw = await backendRequest(
      'comment',
      '/comment/tree',
      jsonBody({ comment_id: int64Id(commentId) }),
      'optional',
    )
    return validated(
      z.object({
        comments: z
          .array(replySchema)
          .nullish()
          .transform((value) => value ?? []),
      }),
      raw,
    ).comments.map(mappedComment)
  },
  async create(articleId: string, parentId: string, speakerId: string, content: string) {
    return backendRequest(
      'comment',
      '/comment/comment',
      jsonBody({
        comment: {
          root: int64Id(articleId),
          parent_id: parentId === '0' ? 0 : int64Id(parentId),
          speaker_id: speakerId,
          comment: content,
        },
      }),
      'required',
    )
  },
  async createSite(address: string, parentId: string, speakerId: string, content: string) {
    return backendRequest(
      'comment',
      '/comment/comment',
      jsonBody({
        comment: {
          root: int64Id(address),
          parent_id: parentId === '0' ? 0 : int64Id(parentId),
          speaker_id: speakerId,
          comment: content,
        },
      }),
      'required',
    )
  },
  async like(articleId: string, action: 'like' | 'unlike') {
    return backendRequest(
      'comment',
      '/article/like',
      jsonBody({ article_id: int64Id(articleId), action }),
      'required',
    )
  },
  async collect(articleId: string, action: 'collect' | 'uncollect') {
    return backendRequest(
      'comment',
      '/article/collect',
      jsonBody({ article_id: int64Id(articleId), action }),
      'required',
    )
  },
}

export const siteApi = {
  async accessDashboard() {
    return backendRequest('site', '/dashboard/home', { method: 'POST' }, 'required')
  },
  /** 关于本站正文数据公开接口；前端不再提供“关于我”请求入口 */
  async aboutStation(): Promise<AboutPageData> {
    const raw = await backendRequest('site', '/about', jsonBody({ field: 'station' }))
    const data = validated(
      z.object({
        field: z.string(),
        information: z.string(),
        title: z
          .array(z.string())
          .nullish()
          .transform((value) => value ?? []),
        content: z
          .array(z.string())
          .nullish()
          .transform((value) => value ?? []),
      }),
      raw,
    )
    const count = Math.max(data.title.length, data.content.length)
    const sections: AboutSection[] = []
    for (let index = 0; index < count; index++) {
      sections.push({ title: data.title[index] ?? '', content: data.content[index] ?? '' })
    }
    return { field: data.field, information: data.information, sections }
  },
  async applyFriendLink(input: FriendApplication) {
    return backendRequest(
      'site',
      '/friendlink/apply',
      jsonBody({
        link: input.link,
        link_name: input.link_name,
        self_information: input.self_information,
        email: input.email,
        link_logo: input.logo,
      }),
      'required',
    )
  },
  async adminFriendLinks(): Promise<FriendLinkAdminItem[]> {
    const raw = await backendRequest('site', '/friendlink/admin/list', {}, 'required')
    const data = validated(
      z.object({
        friend_links: z
          .array(
            z.object({
              id,
              link: z.string(),
              link_name: z.string(),
              link_logo: z.string(),
              self_information: z.string(),
              applicant: z.string(),
              email: z.string(),
              status: z.number(),
              created_at: z.union([z.number(), z.string()]),
            }),
          )
          .nullish()
          .transform((value) => value ?? []),
      }),
      raw,
    )
    return data.friend_links.map((item) => ({
      id: item.id,
      name: item.link_name,
      link: safeExternalUrl(item.link),
      logo: mappedFriendLogo(item.link_logo),
      description: item.self_information,
      applicant: item.applicant,
      email: item.email,
      status: item.status,
      createdAt: toTimestamp(item.created_at),
    }))
  },
  async approveFriendLink(friendLinkId: string) {
    return backendRequest(
      'site',
      `/friendlink/${encodeURIComponent(friendLinkId)}`,
      { method: 'PATCH' },
      'required',
    )
  },
  async deleteFriendLink(friendLinkId: string) {
    return backendRequest(
      'site',
      `/friendlink/${encodeURIComponent(friendLinkId)}`,
      { method: 'DELETE' },
      'required',
    )
  },
  async friendLinks(): Promise<
    Array<{ id: string; name: string; link: string; logo: string; description: string }>
  > {
    const raw = await backendRequest('site', '/friendlink/list')
    const data = validated(
      z.object({
        friend_links: z
          .array(
            z.object({
              link: z.string(),
              link_name: z.string(),
              link_logo: z.string(),
              self_information: z.string().nullish(),
            }),
          )
          .nullish()
          .transform((value) => value ?? []),
      }),
      raw,
    )
    return data.friend_links.map((item) => ({
      id: item.link,
      name: item.link_name,
      link: safeExternalUrl(item.link),
      logo: mappedFriendLogo(item.link_logo),
      description: item.self_information ?? '',
    }))
  },
  async subscribe(email: string, subscribed: boolean) {
    const raw = await backendRequest(
      'site',
      subscribed ? '/subscribe' : '/unsubscribe',
      jsonBody({ email }),
      'required',
    )
    return {
      raw,
      subscribed: z.object({ subscribed: z.boolean() }).parse(raw).subscribed,
      changed: z.object({ changed: z.boolean() }).parse(raw).changed,
      privacyNotice:
        z.object({ privacy_notice: z.string() }).parse(raw).privacy_notice ||
        '仅保存账号已验证的邮箱和订阅时间，用于站点更新通知。',
    }
  },
  async subscriptionStatus() {
    const raw = await backendRequest('site', '/subscribe/status', {}, 'required')
    const data = validated(
      z.object({
        email: z.string(),
        subscribed: z.boolean(),
        privacy_notice: z.string().nullish(),
      }),
      raw,
    )
    return {
      raw,
      email: data.email,
      subscribed: data.subscribed,
      privacyNotice:
        data.privacy_notice ||
        '仅保存账号已验证的邮箱和订阅时间，用于站点更新通知；不会公开邮箱，退订后删除订阅记录。',
    }
  },
}
export const noticeApi = {
  async publish(title: string, message: string) {
    return backendRequest('notice', '/message/publish', jsonBody({ title, message }), 'required')
  },
  /** 后台读取全部公告 不做时间窗过滤 仅站主可用 */
  async adminList(): Promise<NoticeAdminPage> {
    const raw = await backendRequest('notice', '/message/admin/list', {}, 'required')
    const data = validated(
      z.object({
        notices: z
          .array(
            z.object({
              id,
              publisher: z.string(),
              title: z.string(),
              message: z.string(),
              created_at: z.union([z.number(), z.string()]),
            }),
          )
          .nullish()
          .transform((value) => value ?? []),
        total: z.union([z.number(), z.string()]).nullish(),
      }),
      raw,
    )
    const parsedTotal = data.total == null ? Number.NaN : Number(data.total)
    return {
      items: data.notices.map((item) => ({
        id: String(item.id),
        publisher: item.publisher,
        title: item.title,
        message: item.message,
        createdAt: toTimestamp(item.created_at),
      })),
      totalCount: Number.isFinite(parsedTotal) ? parsedTotal : data.notices.length,
    }
  },
  async remove(noticeId: string) {
    return backendRequest(
      'notice',
      `/message/${encodeURIComponent(noticeId)}`,
      { method: 'DELETE' },
      'required',
    )
  },
}
export const agentApi = {
  async status() {
    return backendRequest('agent', '/status')
  },
  async setEnabled(enabled: boolean) {
    return backendRequest('agent', '/enabled', jsonBody({ enabled }), 'required')
  },
  async chat(sessionId: string, query: string, user: string) {
    return backendRequest(
      'agent',
      '/chat',
      jsonBody({
        session_id: sessionId === '0' ? 0 : int64Id(sessionId),
        query,
        user,
      }),
      'required',
      190_000,
    )
  },
  /** 流式回答：按后端 SSE 事件逐段追加正文并接收参考文章 */
  async chatStream(
    sessionId: string,
    query: string,
    user: string,
    handlers: AgentStreamHandlers,
    signal?: AbortSignal,
  ): Promise<void> {
    const request = jsonBody({
      session_id: sessionId === '0' ? 0 : int64Id(sessionId),
      query,
      user,
    })
    if (signal) request.signal = signal

    const response = await backendStreamRequest('agent', '/chat/stream', request, 'required', 190_000)
    if (!response.body) throw new ApiError('服务没有返回流式内容。')

    const reader = response.body.getReader()
    const decoder = new TextDecoder()
    let buffer = ''
    let completed = false
    const handleFrame = (frame: string): boolean => {
      const payload = parseAgentStreamFrame(frame)
      if (!payload) return false

      const type = typeof payload.type === 'string' ? payload.type : ''
      switch (type) {
        case 'session': {
          const returnedSession = payload.session_id
          if (typeof returnedSession === 'string' || typeof returnedSession === 'number') {
            handlers.onSession?.(
              String(returnedSession),
              typeof payload.message_id === 'string' ? payload.message_id : '',
            )
          }
          return false
        }
        case 'sources':
          handlers.onSources?.(mapAgentSources(payload.sources))
          return false
        case 'delta':
          if (typeof payload.delta === 'string' && payload.delta) {
            handlers.onDelta?.(payload.delta)
          }
          return false
        case 'done':
          handlers.onDone?.(typeof payload.message === 'string' ? payload.message : '')
          return true
        case 'error': {
          const message =
            typeof payload.message === 'string' && payload.message.trim()
              ? payload.message
              : '回答生成失败，请稍后重试。'
          const status = typeof payload.status === 'number' ? payload.status : undefined
          throw new ApiError(message, status)
        }
        default:
          return false
      }
    }

    try {
      while (true) {
        const result = await reader.read()
        if (result.done) break
        buffer += decoder.decode(result.value, { stream: true })
        const frames = buffer.split(/\r?\n\r?\n/)
        buffer = frames.pop() ?? ''
        for (const frame of frames) {
          if (handleFrame(frame)) {
            completed = true
            await reader.cancel().catch(() => undefined)
            return
          }
        }
      }
      buffer += decoder.decode()
      if (buffer.trim() && handleFrame(buffer)) completed = true
      if (!completed) throw new ApiError('回答生成中断，请重试。')
    } finally {
      reader.releaseLock()
    }
  },
  /** 当前登录用户的历史会话列表 会话归属由后端按上下文用户校验 */
  async sessions(): Promise<AgentSessionItem[]> {
    const raw = await backendRequest('agent', '/sessions', {}, 'required')
    const records = validated(
      z.object({
        sessions: z
          .array(
            z.object({
              session_id: id,
              title: z.string(),
              created_at: z.union([z.number(), z.string()]),
            }),
          )
          .nullish()
          .transform((value) => value ?? []),
      }),
      raw,
    ).sessions
    return records.map((item) => ({
      id: String(item.session_id),
      title: item.title,
      createdAt: toTimestamp(item.created_at),
    }))
  },
  /** 单个会话的完整对话内容 后端只允许读取本人的会话 */
  async session(sessionId: string): Promise<AgentSessionDetail> {
    const raw = await backendRequest('agent', `/session/${encodeURIComponent(sessionId)}`, {}, 'required')
    const session = validated(
      z.object({
        session: z.object({
          session_id: id,
          title: z.string(),
          messages: z
            .array(
              z.object({
                role: z.string(),
                content: z.string(),
                at: z.union([z.number(), z.string()]),
                sources: z
                  .array(
                    z.object({
                      article_id: id,
                      title: z.string(),
                      snippet: z.string(),
                      score: z.number(),
                      chunk_index: z.number(),
                    }),
                  )
                  .nullish()
                  .transform((value) => value ?? []),
              }),
            )
            .nullish()
            .transform((value) => value ?? []),
        }),
      }),
      raw,
    ).session
    return {
      id: String(session.session_id),
      title: session.title,
      messages: session.messages.map((message) => ({
        role: message.role,
        content: message.content,
        at: toTimestamp(message.at),
        sources: mapAgentSources(message.sources),
      })),
    }
  },
  async deploy(input: {
    model: string
    model_name: string
    model_api_key: string
    model_base_url: string
    embedding_model?: string
    embedding_name?: string
    embedding_api_key?: string
    embedding_base_url?: string
  }) {
    return backendRequest('agent', '/deploy', jsonBody(input), 'required', 60_000)
  },
  /** 手动触发知识库同步 full=true 为全量重建 后端要求站主权限 nginx 读超时 300s */
  async syncKnowledge(full: boolean) {
    return backendRequest('agent', '/knowledge/sync', jsonBody({ full }), 'required', 290_000)
  },
  /** 读取手动输入的知识库切片，后端要求 role >= 2 */
  async listBlogData(): Promise<AgentBlogItem[]> {
    const raw = await backendRequest('agent', '/knowledge/blog', {}, 'required')
    const data = validated(
      z.object({
        blogs: z
          .array(
            z.object({
              blog_id: id,
              chunk_index: z.number(),
              title: z.string(),
              content: z.string(),
            }),
          )
          .nullish()
          .transform((value) => value ?? []),
      }),
      raw,
    )
    return data.blogs.map((item) => ({
      blogId: String(item.blog_id),
      chunkIndex: item.chunk_index,
      title: item.title,
      content: item.content,
    }))
  },
  /** 手动输入知识内容 后端生成 BlogID 并同步写入数据库与 Qdrant */
  async inputBlogData(title: string, content: string) {
    return backendRequest(
      'agent',
      '/knowledge/blog',
      jsonBody({ title: title.trim(), content }),
      'required',
      290_000,
    )
  },
  async deleteBlogData(blogId: string) {
    return backendRequest(
      'agent',
      `/knowledge/blog/${encodeURIComponent(blogId)}`,
      { method: 'DELETE' },
      'required',
    )
  },
}
