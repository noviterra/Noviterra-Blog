import { createRouter, createWebHistory } from 'vue-router'
import { categoryLink, findCategory } from '@/config/articles'
import FriendJumpView from '@/views/FriendJumpView.vue'

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import('@/views/HomeView.vue'),
      meta: { title: '林间来信', group: 'home' },
      beforeEnter: (to) => {
        const q = typeof to.query.q === 'string' ? to.query.q : undefined
        const tag = typeof to.query.tag === 'string' ? to.query.tag : undefined
        if (q || tag) return categoryLink(undefined, { q, tag })
      },
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginView.vue'),
      meta: { title: '账号登录' },
    },
    {
      path: '/account',
      name: 'account',
      component: () => import('@/views/AccountView.vue'),
      meta: { title: '账号中心' },
    },
    {
      path: '/author/:id',
      name: 'author',
      component: () => import('@/views/AuthorView.vue'),
      meta: { title: '站主主页' },
    },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: () => import('@/views/ManageView.vue'),
      meta: { title: '管理后台', dashboard: true },
    },
    { path: '/manage', redirect: '/dashboard' },
    {
      path: '/archive',
      name: 'archive',
      component: () => import('@/views/ArchiveView.vue'),
      meta: { title: '文章归档', group: 'archive' },
    },
    { path: '/articles', redirect: () => categoryLink() },
    {
      path: '/articles/:category',
      name: 'article-category',
      component: () => import('@/views/ArticleCategoryView.vue'),
      meta: { title: '文章', group: 'articles' },
    },
    {
      path: '/posts/:id([1-9]\\d*)',
      name: 'post',
      component: () => import('@/views/PostView.vue'),
      meta: { title: '阅读文章', group: 'articles' },
    },
    {
      // 兼容开发环境或直接访问 /jump；生产点击入口优先使用独立的 /jump.html 静态页
      path: '/jump',
      name: 'friend-jump',
      component: FriendJumpView,
      meta: { title: '出发去小岛', bare: true },
    },
    { path: '/explore', redirect: '/explore/friends' },
    {
      path: '/explore/friends',
      name: 'friends',
      component: () => import('@/views/FriendsView.vue'),
      meta: { title: '友链', group: 'friends' },
    },
    {
      path: '/explore/subscribe',
      name: 'subscribe',
      component: () => import('@/views/SubscribeView.vue'),
      meta: { title: '订阅', group: 'subscribe' },
    },
    {
      path: '/explore/feedback',
      name: 'feedback',
      component: () => import('@/views/FeedbackView.vue'),
      meta: { title: '站点留言', group: 'feedback' },
    },
    {
      path: '/explore/assistant',
      name: 'assistant',
      component: () => import('@/views/AssistantView.vue'),
      meta: { title: '站点助手', group: 'assistant' },
    },
    {
      path: '/about',
      component: () => import('@/views/AboutView.vue'),
      meta: { group: 'about' },
      children: [
        { path: '', redirect: '/about/me' },
        {
          path: 'me',
          name: 'about-me',
          component: () => import('@/views/AboutMeView.vue'),
          meta: { title: '关于我' },
        },
        {
          path: 'site',
          name: 'about-site',
          component: () => import('@/views/AboutSiteView.vue'),
          meta: { title: '关于本站' },
        },
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('@/views/NotFoundView.vue'),
      meta: { title: '走到小路尽头了' },
    },
  ],
  scrollBehavior(to, from, saved) {
    if (saved) return saved
    if (to.hash && /^#[a-z-]+$/i.test(to.hash)) {
      return {
        el: to.hash,
        top: 84,
        behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
      }
    }
    return to.path === from.path ? false : { top: 0 }
  },
})
router.beforeEach((to) => {
  if (to.name === 'article-category' && !findCategory(to.params.category))
    return { name: 'not-found', params: { pathMatch: to.path.slice(1).split('/') }, replace: true }
})
router.afterEach((to, _from, failure) => {
  if (!failure)
    document.title =
      String(findCategory(to.params.category)?.title || to.meta.title || '一隅天地') + ' · Noviterra'
})
