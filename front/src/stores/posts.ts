import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import type { Post } from '@/types/blog'
import { repository } from '@/services/repository'
import { errorMessage } from '@/services/http'
import { site } from '@/config/site'
import { belongsToCategory, defaultArticleCategory, type ArticleCategory } from '@/config/articles'

export const usePostsStore = defineStore('posts', () => {
  const posts = ref<Post[]>([])
  const keyword = ref('')
  const activeTag = ref('')
  const category = ref<ArticleCategory>(defaultArticleCategory)
  const categoryPosts = computed(() => posts.value.filter((post) => belongsToCategory(post, category.value)))
  const loading = ref(false)
  const error = ref('')
  const hasMore = ref(false)
  const page = ref(0)
  let controller: AbortController | undefined
  let version = 0
  const tags = computed(() => {
    const counts = new Map<string, number>()
    for (const post of categoryPosts.value)
      for (const tag of new Set(post.tags)) counts.set(tag, (counts.get(tag) ?? 0) + 1)
    return [...counts.entries()].map(([name, count]) => ({ name, count })).sort((a, b) => b.count - a.count)
  })
  // Display-only filter: never claim this filters the server's entire article collection.
  const visiblePosts = computed(() =>
    activeTag.value
      ? categoryPosts.value.filter((post) => post.tags.includes(activeTag.value))
      : categoryPosts.value,
  )
  function cancel() {
    version++
    controller?.abort()
    loading.value = false
  }
  async function load(nextKeyword = keyword.value, reset = true) {
    if (!reset && (loading.value || !hasMore.value)) return
    controller?.abort()
    controller = new AbortController()
    const current = ++version
    keyword.value = nextKeyword.trim().slice(0, 100)
    const nextPage = reset ? 1 : page.value + 1
    if (reset) {
      posts.value = []
      page.value = 0
      hasMore.value = false
    }
    loading.value = true
    error.value = ''
    try {
      const result = await repository.listPosts(
        { keyword: keyword.value, page: nextPage, pageSize: site.pageSize },
        controller.signal,
      )
      if (current !== version) return
      const seen = new Set(reset ? [] : posts.value.map((post) => post.id))
      const unique = result.items.filter((post) => {
        if (seen.has(post.id)) return false
        seen.add(post.id)
        return true
      })
      posts.value = reset ? unique : [...posts.value, ...unique]
      hasMore.value = result.hasMore
      page.value = nextPage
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
    loading,
    error,
    hasMore,
    page,
    tags,
    visiblePosts,
    load,
    cancel,
  }
})
