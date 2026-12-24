import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import type { Post, PostCategory, PostPage } from '@/types/blog'
import { repository } from '@/services/repository'
import { errorMessage } from '@/services/http'
import { site } from '@/config/site'
import { defaultArticleCategory, type ArticleCategory } from '@/config/articles'

export const usePostsStore = defineStore('posts', () => {
  const posts = ref<Post[]>([])
  const keyword = ref('')
  const activeTag = ref('')
  const filterCategory = ref<PostCategory | ''>('')
  const sort = ref<'latest' | 'oldest'>('latest')
  const category = ref<ArticleCategory>(defaultArticleCategory)
  const loading = ref(false)
  const error = ref('')
  const totalCount = ref(0)
  const page = ref(1)
  let controller: AbortController | undefined
  let version = 0
  const totalPages = computed(() => Math.max(1, Math.ceil(totalCount.value / site.pageSize)))
  const hasMore = computed(() => page.value < totalPages.value)
  const tags = ref<{ name: string; count: number }[]>([])
  const tagLoadFailed = ref(false)
  let tagController: AbortController | undefined
  let tagsLoaded = false

  // 接口只提供分页文章。标签独立于筛选结果，普通入口可直接复用首屏。
  async function loadTags(firstPage?: PostPage) {
    if (tagController || tagsLoaded) return
    const request = new AbortController()
    tagController = request
    tagLoadFailed.value = false
    const hadTags = tags.value.length > 0
    const counts = new Map<string, number>()
    const seen = new Set<string>()
    try {
      for (let page = 1; ; page++) {
        const result =
          page === 1 && firstPage
            ? firstPage
            : await repository.listPosts({ page, pageSize: site.pageSize, keyword: '' }, request.signal)
        if (request.signal.aborted) return
        for (const post of result.items) {
          if (seen.has(post.id)) continue
          seen.add(post.id)
          for (const tag of new Set(post.tags)) counts.set(tag, (counts.get(tag) ?? 0) + 1)
        }
        const done = !result.hasMore || !result.items.length
        if (done || !hadTags) {
          tags.value = [...counts].map(([name, count]) => ({ name, count })).sort((a, b) => b.count - a.count)
        }
        if (done) {
          tagsLoaded = true
          break
        }
      }
    } catch {
      if (request.signal.aborted) return
      tagLoadFailed.value = true
    } finally {
      if (tagController === request) tagController = undefined
    }
  }
  const visiblePosts = computed(() => posts.value)
  function cancel() {
    tagController?.abort()
    tagController = undefined
    tagsLoaded = false
    version++
    controller?.abort()
    loading.value = false
  }
  async function load(nextKeyword = keyword.value, targetPage = page.value) {
    controller?.abort()
    controller = new AbortController()
    const current = ++version
    keyword.value = nextKeyword.trim().slice(0, 20)
    const nextPage = Math.max(1, Math.floor(targetPage))
    const unfilteredFirstPage =
      nextPage === 1 && sort.value === 'latest' && !keyword.value && !filterCategory.value && !activeTag.value
    if (!unfilteredFirstPage) void loadTags()
    posts.value = []
    page.value = nextPage
    loading.value = true
    error.value = ''
    try {
      const result = await repository.listPosts(
        {
          keyword: keyword.value,
          page: nextPage,
          pageSize: site.pageSize,
          category: filterCategory.value || undefined,
          tag: activeTag.value || undefined,
          sort: sort.value,
        },
        controller.signal,
      )
      if (current !== version) return
      if (unfilteredFirstPage) void loadTags(result)
      const seen = new Set<string>()
      const unique = result.items.filter((post) => {
        if (seen.has(post.id)) return false
        seen.add(post.id)
        return true
      })
      posts.value = unique
      totalCount.value = result.totalCount
    } catch (cause) {
      if (current === version && !controller.signal.aborted) error.value = errorMessage(cause)
    } finally {
      if (current === version) loading.value = false
    }
  }
  return {
    posts,
    category,
    keyword,
    activeTag,
    filterCategory,
    sort,
    loading,
    error,
    hasMore,
    totalPages,
    totalCount,
    page,
    tags,
    tagLoadFailed,
    loadTags,
    visiblePosts,
    load,
    cancel,
  }
})
