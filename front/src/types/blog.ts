/** Display model. The project alone owns publication, authorization and business rules. */
export interface Post {
  /** Always a string: Go int64 Snowflake IDs may exceed JavaScript's safe integer range. */
  id: string
  title: string
  excerpt: string
  cover: string
  tags: string[]
  /** Milliseconds since epoch, normalized at the API boundary. */
  publishedAt: number
}
export interface PostDetail extends Post {
  content: string
  updatedAt: number
  publisherId?: string
  status?: number
}
export interface PostQuery {
  page: number
  pageSize: number
  keyword: string
  category?: string
  tag?: string
  sort?: 'latest' | 'oldest'
}
export interface PostPage {
  items: Post[]
  totalCount: number
  hasMore: boolean
}
export interface Notice {
  title: string
  message: string
  publisher: string
  publishedAt: number
}
export interface BlogRepository {
  listPosts(query: PostQuery, signal?: AbortSignal): Promise<PostPage>
  getPost(id: string, signal?: AbortSignal): Promise<PostDetail>
  getNotices(signal?: AbortSignal): Promise<Notice[]>
}
export type ThemePreference = 'light' | 'dark' | 'system'
export type DataSource = 'api' | 'demo'
