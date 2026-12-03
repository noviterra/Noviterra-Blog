import { z } from 'zod'
import type { BlogRepository, Post, PostDetail } from '@/types/blog'
import { toTimestamp } from '@/utils/format'
import { safeImageUrl } from '@/utils/url'
import { ApiError, requestJson } from './http'

// These DTOs mirror the EXISTING Go articleapi / noticeapi JSON contracts.
const responseSchema = z.object({ errcode: z.number(), message: z.string(), status: z.number().optional() })
const idSchema = z
  .union([z.string().regex(/^[1-9]\d*$/), z.number().int().positive().max(Number.MAX_SAFE_INTEGER)])
  .transform(String)
const summarySchema = z.object({
  article_id: idSchema,
  title: z.string(),
  information: z.string(),
  cover: z.string(),
  tags: z
    .array(z.string())
    .nullable()
    .transform((tags) => tags ?? []),
  created_at: z.number(),
})
const listSchema = z.object({
  response: responseSchema,
  articles_list: z
    .array(summarySchema)
    .nullish()
    .transform((items) => items ?? []),
})
const detailSchema = z.object({
  response: responseSchema,
  article: summarySchema
    .omit({ created_at: true })
    .extend({ content: z.string(), created_at: z.string(), updated_at: z.string() }),
})
const noticesSchema = z.object({
  response: responseSchema,
  notices: z
    .array(z.object({ title: z.string(), message: z.string(), publisher: z.string(), time: z.number() }))
    .nullish()
    .transform((items) => items ?? []),
})
function decode<T extends z.ZodType>(schema: T, raw: unknown): z.infer<T> {
  // Read the envelope first: error payloads may legitimately omit the success data fields.
  const envelope = z.object({ response: responseSchema }).safeParse(raw)
  if (!envelope.success) throw new ApiError('接口数据格式与当前展示端不一致。')
  if (envelope.data.response.errcode !== 0)
    throw new ApiError(envelope.data.response.message || '内容服务未能完成请求。')
  const result = schema.safeParse(raw)
  if (!result.success) throw new ApiError('接口数据格式与当前展示端不一致。')
  return result.data
}
type PostSummaryDto = z.infer<typeof summarySchema>

function mapPost(dto: Omit<PostSummaryDto, 'created_at'> & { created_at: number | string }): Post {
  return {
    id: dto.article_id,
    title: dto.title,
    excerpt: dto.information,
    cover: safeImageUrl(dto.cover),
    tags: dto.tags,
    publishedAt: toTimestamp(dto.created_at),
  }
}
const articleBase = (import.meta.env.VITE_ARTICLE_API_BASE || '/api/article').replace(/\/$/, '')
const noticeBase = (import.meta.env.VITE_NOTICE_API_BASE || '/api/notice').replace(/\/$/, '')
export const apiRepository: BlogRepository = {
  async listPosts(query, signal) {
    const keyword = query.keyword.trim().slice(0, 100)
    const raw = keyword
      ? await requestJson(articleBase + '/search', {
          method: 'POST',
          body: JSON.stringify({ query: keyword, page: query.page, page_size: query.pageSize }),
          signal,
        })
      : await requestJson(
          articleBase +
            '/list?' +
            new URLSearchParams({ page: String(query.page), page_size: String(query.pageSize) }),
          { signal },
        )
    const data = decode(listSchema, raw)
    // The current API has no total/next cursor; a full page means a possible next page, not a fabricated total.
    return { items: data.articles_list.map(mapPost), hasMore: data.articles_list.length === query.pageSize }
  },
  async getPost(id, signal) {
    if (!/^[1-9]\d*$/.test(id)) throw new ApiError('文章地址不正确。', 404)
    const { article: dto } = decode(
      detailSchema,
      await requestJson(articleBase + '/' + encodeURIComponent(id), { signal }),
    )
    const post: PostDetail = {
      ...mapPost(dto),
      content: dto.content,
      updatedAt: toTimestamp(dto.updated_at),
    }
    return post
  },
  async getNotices(signal) {
    const data = decode(noticesSchema, await requestJson(noticeBase + '/message/list', { signal }))
    return data.notices.map((n) => ({
      title: n.title,
      message: n.message,
      publisher: n.publisher,
      publishedAt: toTimestamp(n.time),
    }))
  },
}
