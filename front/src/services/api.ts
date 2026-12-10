import { z } from 'zod'
import type { BlogRepository, Post, PostDetail } from '@/types/blog'
import { toTimestamp } from '@/utils/format'
import { safeAvatarUrl, safeImageUrl } from '@/utils/url'
import { ApiError } from './http'
import { backendRequest, int64Id, jsonBody, type FriendApplication, type UserInfo } from './backend'

const id = z.union([z.string(), z.number()]).transform(String)
const articleSummary = z.object({
  article_id: id,
  title: z.string(),
  information: z.string(),
  cover: z.string(),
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
})
const articleDetail = z.object({
  article: articleSummary.extend({
    content: z.string(),
    updated_at: z.string(),
    publisher_id: z
      .string()
      .nullish()
      .transform((value) => value ?? ''),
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
  notices: z
    .array(noticeSchema)
    .nullish()
    .transform((value) => value ?? []),
})
const userInfoSchema = z.object({
  id,
  Role: z.number().optional(),
  role: z.number().optional(),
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
})
const commentSchema = z.object({
  comment_id: id,
  speaker_name: z.string(),
  speaker_avatar: z.string(),
  content: z.string(),
  speak_time: z.union([z.number(), z.string()]),
  count: z.union([z.number(), z.string()]).optional(),
})
const replySchema = commentSchema.omit({ count: true })

export interface ArticleArchiveItem {
  title: string
  action: 'create' | 'update'
  actionTime: number
}
export interface CommentItem {
  id: string
  name: string
  avatar: string
  content: string
  publishedAt: number
  replyCount?: number
}

function mappedPost(dto: z.infer<typeof articleSummary>): Post {
  return {
    id: dto.article_id,
    title: dto.title,
    excerpt: dto.information,
    cover: safeImageUrl(dto.cover),
    tags: dto.tags,
    publishedAt: toTimestamp(dto.created_at),
  }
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
  }
}
function mappedComment(value: z.infer<typeof commentSchema> | z.infer<typeof replySchema>): CommentItem {
  const count = 'count' in value ? Number(value.count) : undefined
  return {
    id: value.comment_id,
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
  async listPosts(query, signal) {
    const keyword = query.keyword.trim().slice(0, 100)
    const raw = keyword
      ? await backendRequest('article', '/search', {
          ...jsonBody({ query: keyword, page: query.page, page_size: query.pageSize }),
          signal,
        })
      : await backendRequest('article', `/list?${pageParams(query.page, query.pageSize)}`, { signal })
    const data = validated(articlePage, raw)
    // The Go response has no total or cursor; a full page only suggests that another page may exist.
    return {
      items: data.articles_list.map(mappedPost),
      hasMore: data.articles_list.length === query.pageSize,
    }
  },
  async getPost(postId, signal) {
    if (!/^[1-9]\d*$/.test(postId)) throw new ApiError('文章地址不正确。', 404)
    const raw = await backendRequest('article', `/${encodeURIComponent(postId)}`, { signal })
    const dto = validated(articleDetail, raw).article
    const post: PostDetail = {
      ...mappedPost(dto),
      content: dto.content,
      updatedAt: toTimestamp(dto.updated_at),
      ...(dto.publisher_id ? { publisherId: dto.publisher_id } : {}),
      ...(typeof dto.status === 'number' ? { status: dto.status } : {}),
    }
    return post
  },
  async getNotices(signal) {
    const raw = await backendRequest('notice', '/message/list', { signal })
    return validated(noticeList, raw).notices.map((notice) => ({
      title: notice.title,
      message: notice.message,
      publisher: notice.publisher,
      publishedAt: toTimestamp(notice.time),
    }))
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

export const userApi = {
  async getBatch(page = 1, size = 10) {
    if (!Number.isInteger(size) || size < 5 || size > 15) throw new ApiError('每页用户数必须为 5 到 15。')
    const params = new URLSearchParams({ page: String(page), size: String(size) })
    const raw = await backendRequest('user', `/batchinfo?${params}`, {}, 'required')
    return validated(usersSchema, raw).users.map(mappedUser)
  },
  async updateInfo(input: Partial<Omit<UserInfo, 'id' | 'role' | 'email' | 'avatar'>>) {
    return backendRequest(
      'user',
      '/updateinfo',
      jsonBody({
        username: input.username,
        age: input.age,
        gender: input.gender,
        self_introduction: input.selfIntroduction,
      }),
      'required',
    )
  },
  async updateAvatar(file: File) {
    const form = new FormData()
    form.set('avatar', file)
    return backendRequest('user', '/avatar', { method: 'POST', body: form }, 'required')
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
  async archive(): Promise<ArticleArchiveItem[]> {
    const raw = await backendRequest('article', '/archive')
    const records = validated(
      z.object({
        article_list: z.array(
          z.object({
            title: z.string(),
            action: z.enum(['create', 'update']),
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
  async listByUser(userId: string, page = 1, pageSize = 9) {
    const params = pageParams(page, pageSize)
    params.set('user_id', userId)
    const raw = await backendRequest('article', `/list/publish?${params}`)
    return validated(articlePage, raw).articles_list.map(mappedPost)
  },
  async listEngagement(userId: string, fields: 'like' | 'collect', page = 1, pageSize = 9) {
    const params = pageParams(page, pageSize)
    params.set('user_id', userId)
    params.set('fields', fields)
    const raw = await backendRequest('article', `/list/like?${params}`)
    return validated(articlePage, raw).articles_list.map(mappedPost)
  },
  async getDetail(articleId: string) {
    const post = await apiRepository.getPost(articleId)
    return post
  },
  async publish(input: { title: string; content: string; tags: string[]; information: string; cover: File }) {
    const form = new FormData()
    form.set('title', input.title.trim())
    form.set('content', input.content)
    // The current handler validates article_id but ignores it; the RPC creates and returns the real ID.
    form.set('article_id', '1')
    form.set('information', input.information.trim())
    for (const tag of input.tags) form.append('tags', tag.trim())
    form.set('cover', input.cover)
    return backendRequest('article', '/publish', { method: 'POST', body: form }, 'required')
  },
  async update(input: {
    articleId: string
    title?: string
    content?: string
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
        tags: input.tags,
        information: input.information,
      }),
      'required',
    )
  },
  async updateCover(articleId: string, cover: File) {
    const form = new FormData()
    form.set('article_id', articleId)
    form.set('cover', cover)
    return backendRequest('article', '/update/cover', { method: 'POST', body: form }, 'required')
  },
  async remove(articleId: string) {
    return backendRequest('article', '/delete', jsonBody({ article_id: int64Id(articleId) }), 'required')
  },
}

export const commentApi = {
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
  async applyFriendLink(input: FriendApplication) {
    return backendRequest('site', '/friendlink/apply', jsonBody(input), 'required')
  },
}
export const noticeApi = {
  async publish(title: string, message: string) {
    return backendRequest('notice', '/message/publish', jsonBody({ title, message }), 'required')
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
  async deploy(input: {
    api_key: string
    base_url: string
    model: string
    provider: string
    embedding_model?: string
  }) {
    return backendRequest('agent', '/deploy', jsonBody(input), 'required', 60_000)
  },
}
