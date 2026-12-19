import { categoryLink } from './articles'
import type { NavigationEntry } from '@/types/navigation'

/** 演示数据下隐藏的入口 顶层链接与分组内条目共用这份清单 */
export const demoHiddenLinks: readonly string[] = ['/archive', '/explore/assistant']

/** 导航顺序 探索分组已拆散 订阅改为首页底部的功能模块 */
export const navigation: readonly NavigationEntry[] = [
  { kind: 'link', label: '首页', to: '/', group: 'home' },
  { kind: 'link', label: '文章', to: categoryLink(), group: 'articles' },
  { kind: 'link', label: '归档', to: '/archive', group: 'archive' },
  { kind: 'link', label: '留言', to: '/explore/feedback', group: 'feedback' },
  { kind: 'link', label: 'AI 助手', to: '/explore/assistant', group: 'assistant' },
  { kind: 'link', label: '关于本站', to: '/about/site', group: 'about' },
  { kind: 'link', label: '友链', to: '/explore/friends', group: 'friends' },
]
