import type { BlogRepository, PostCategory, PostDetail } from '@/types/blog'
import { ApiError } from '@/services/http'

/** Deliberately isolated fixtures. None of these are real site articles or live readings. */
const entries = [
  {
    title: '在自己的时区里，慢慢生长',
    excerpt: '不必追赶别人的花期。给自己一点时间，把普通的每一天，过成值得收藏的小日子。',
    tags: ['生活', '随笔'],
    image: 'cloud-house',
  },
  {
    title: '写给山野，也写给自由',
    excerpt: '把城市的喧嚣留在身后，去听风穿过树林的声音。原来，治愈可以是一件很简单的事。',
    tags: ['旅行', '自然'],
    image: 'quiet-lake',
  },
  {
    title: '把 Vue 3 写得再轻盈一点',
    excerpt: '从一个小小的组合式函数开始，聊聊组件拆分、状态边界，以及那些让开发体验变好的小习惯。',
    tags: ['技术', 'Vue'],
    image: 'desk-notes',
  },
  {
    title: '搭上开往夏天的慢车',
    excerpt: '窗外的绿意一帧帧掠过，不急着到达，也是一种很好的人生节奏。下一站，会遇见什么呢？',
    tags: ['旅行', '生活'],
    image: 'green-train',
  },
  {
    title: '一杯咖啡，一页还没写完的故事',
    excerpt: '周末的午后适合留白。翻开本子，写下脑海里没来得及抓住的小小灵感。',
    tags: ['生活', '随笔'],
    image: 'desk-notes',
  },
  {
    title: '面朝大海，收集一点蓝色',
    excerpt: '海风拂过的时候，烦恼好像也变轻了一点。把这一片蓝留给需要喘口气的自己。',
    tags: ['旅行', '摄影'],
    image: 'blue-coast',
  },
  {
    title: '星空之下，世界安静下来',
    excerpt: '关掉通知，点起一盏灯。今晚不赶路，只和山风、星星一起，认真地发一会儿呆。',
    tags: ['生活', '自然'],
    image: 'night-camp',
  },
  {
    title: '从一个按钮开始，认真对待体验',
    excerpt: '细节不一定惊艳，却能让使用变得自然。记录这次关于主题、可访问性与设计边界的小小实践。',
    tags: ['技术', '设计'],
    image: 'cloud-house',
  },
  {
    title: '风是自由的，你也是',
    excerpt: '沿着不熟悉的小路走一走，也许会遇见一棵特别的树，和一个更轻松的自己。',
    tags: ['随笔', '自然'],
    image: 'quiet-lake',
  },
  {
    title: '让 TypeScript 成为温柔的提醒',
    excerpt: '为不确定的数据划清边界，让类型成为读代码时的一张小地图。',
    tags: ['技术', 'TypeScript'],
    image: 'desk-notes',
  },
  {
    title: '在海边给未来写一封信',
    excerpt: '关于热爱，关于期待，还有那些暂时没有答案的问题。让风替我保管一会儿。',
    tags: ['生活', '旅行'],
    image: 'blue-coast',
  },
  {
    title: '平凡的日子，也值得庆祝',
    excerpt: '好好吃饭、睡个好觉、看一场日落。快乐有时就藏在这些朴素的小事里。',
    tags: ['随笔', '生活'],
    image: 'green-train',
  },
  {
    title: '用一张小卡片解释组合式函数',
    excerpt: '用状态、输入与输出画一张最简图。',
    tags: ['学习', '前端'],
    image: 'cloud-house',
  },
  {
    title: '写一份不着急的代码笔记',
    excerpt: '先写问题，答案可以以后慢慢补。',
    tags: ['学习', '编程'],
    image: 'desk-notes',
  },
]
const content = (title: string) =>
  '# ' +
  title +
  '\n\n> 这是一篇用于验证阅读排版的演示文章，不是来自后端的真实内容。\n\n## 给自己留一点空白\n\n有时候，最好的安排就是暂时没有安排。关掉嘈杂的通知，给自己泡一杯喜欢的茶，看阳光缓缓移动。\n\n我们总是习惯追问结果，却忘记了沿途的风景同样值得被认真对待。**慢慢来，也是一种前进的方式。**\n\n## 一点点灵感\n\n- 记录今天让你微笑的一件小事。\n- 去熟悉的街角散步，看一眼天空。\n- 给喜欢的事情留下一点时间。\n\n## 把灵感写成代码\n\n~~~ts\ninterface LittleJoy {\n  moment: string\n  worthRemembering: boolean\n}\nconst today: LittleJoy = {\n  moment: "阳光刚好，风也温柔",\n  worthRemembering: true,\n}\n~~~\n\n愿你在这里找到一点平静，也带着新的灵感出发。\n\n[回到手记首页](/)'
const demoNow = Date.now()
function demoCategory(tags: string[]): PostCategory {
  return tags.some((tag) => ['学习', '技术', 'Vue', 'TypeScript', '前端', '编程'].includes(tag))
    ? '学习'
    : '生活'
}
export const demoPosts: PostDetail[] = entries.map((entry, index) => ({
  id: String(1001 + index),
  title: entry.title,
  excerpt: entry.excerpt,
  tags: entry.tags,
  cover: '/images/' + entry.image + '.svg',
  category: demoCategory(entry.tags),
  publisherId: 'demo',
  publishedAt: demoNow - index * 86_400_000,
  updatedAt: demoNow - index * 86_400_000,
  content: content(entry.title),
}))
function wait(signal?: AbortSignal): Promise<void> {
  return new Promise((resolve, reject) => {
    if (signal?.aborted) {
      reject(new DOMException('Aborted', 'AbortError'))
      return
    }
    const abort = () => {
      clearTimeout(timer)
      reject(new DOMException('Aborted', 'AbortError'))
    }
    const timer = setTimeout(() => {
      signal?.removeEventListener('abort', abort)
      resolve()
    }, 220)
    signal?.addEventListener('abort', abort, { once: true })
  })
}
export const demoRepository: BlogRepository = {
  async getArchive(signal) {
    await wait(signal)
    return demoPosts.map((post) => ({
      title: post.title,
      action: 'publish' as const,
      actionTime: post.publishedAt,
    }))
  },
  async listPosts(query, signal) {
    await wait(signal)
    const word = query.keyword.toLocaleLowerCase()
    const matches = demoPosts.filter(
      (post) =>
        (!query.category || post.category === query.category) &&
        (!query.tag || post.tags.includes(query.tag)) &&
        [post.title, post.excerpt, ...post.tags].join(' ').toLocaleLowerCase().includes(word),
    )
    const start = (query.page - 1) * query.pageSize
    return {
      items: matches.slice(start, start + query.pageSize),
      totalCount: matches.length,
      hasMore: start + query.pageSize < matches.length,
    }
  },
  async getPost(id, signal) {
    await wait(signal)
    const post = demoPosts.find((item) => item.id === id)
    if (!post) throw new ApiError('这篇演示文章不存在。', 404)
    return post
  },
  async getNotices(page, pageSize, signal) {
    await wait(signal)
    const notices = [
      {
        title: '很高兴遇见你',
        message: '当前为独立演示模式，文章与天气均为示例。\n\n- 慢慢逛，看看文章\n- 愿你有所收获',
        publisher: 'Noviterra',
        publishedAt: Date.UTC(2026, 11, 2),
      },
    ]
    return { items: notices.slice((page - 1) * pageSize, page * pageSize), totalCount: notices.length }
  },
}
