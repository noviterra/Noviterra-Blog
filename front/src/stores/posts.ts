import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import type { Post, PostCategory } from '@/types/blog'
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
  const tags = computed(() => {
    const counts = new Map<string, number>()
    for (const post of posts.value)
      for (const tag of new Set(post.tags)) counts.set(tag, (counts.get(tag) ?? 0) + 1)
    return [...counts.entries()].map(([name, count]) => ({ name, count })).sort((a, b) => b.count - a.count)
  })
  const visiblePosts = computed(() => posts.value)
  function cancel() {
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
    visiblePosts,
    load,
    cancel,
  }
})
