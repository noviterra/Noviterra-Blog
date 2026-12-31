/** Display model. The project alone owns publication, authorization and business rules. */
export type PostCategory = '学习' | '生活' | '游戏' | '阅读' | '分享'
export interface Post {
  /** Always a string: Go int64 Snowflake IDs may exceed JavaScript's safe integer range. */
  id: string
  title: string
  excerpt: string
  cover: string
  category: PostCategory | ''
  tags: string[]
  publisherId: string
  /** Milliseconds since epoch, normalized at the API boundary. */
  publishedAt: number
}
export interface PostDetail extends Post {
  content: string
  updatedAt: number
  status?: number
}
export interface PostQuery {
  page: number
  pageSize: number
  keyword: string
  category?: PostCategory
  tag?: string
  sort?: 'latest' | 'oldest'
}
export interface PostPage {
  items: Post[]
  totalCount: number
  hasMore: boolean
}
/** 友链展示模型 由 siteApi.friendLinks 的响应映射而来 */
export interface FriendSite {
  id: string
  name: string
  link: string
  description: string
  logo: string
}
export interface Notice {
  title: string
  message: string
  publisher: string
  publishedAt: number
}
export interface ArticleArchiveItem {
  title: string
  /** 后端归档只产出 publish（发布时间）与 update（更新时间）两类事件 */
  action: 'publish' | 'update'
  actionTime: number
}
export interface BlogRepository {
  getArchive(signal?: AbortSignal): Promise<ArticleArchiveItem[]>
  listPosts(query: PostQuery, signal?: AbortSignal): Promise<PostPage>
  getPost(
    id: string,
    signal?: AbortSignal,
    options?: { skipViewCount?: boolean; auth?: 'none' | 'optional' | 'required' },
  ): Promise<PostDetail>
  getNotices(
    page: number,
    pageSize: number,
    signal?: AbortSignal,
  ): Promise<{ items: Notice[]; totalCount: number }>
}
export type ThemePreference = 'light' | 'dark' | 'system'
export type DataSource = 'api' | 'demo'
