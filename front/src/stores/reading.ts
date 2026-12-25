import { ref } from 'vue'
import { defineStore } from 'pinia'
import { extractMarkdownHeadings, type MarkdownHeading } from '@/utils/markdown'
import { userApi } from '@/services/api'
import type { UserInfo } from '@/services/backend'

/** 文章目录、推荐列表和作者卡片共用当前文章的阅读状态。 */
export const useReadingStore = defineStore('reading', () => {
  const title = ref('')
  const tags = ref<string[]>([])
  const headings = ref<MarkdownHeading[]>([])
  const publisherId = ref('')
  const author = ref<UserInfo>()
  const authorLoading = ref(false)
  const authorFailed = ref(false)
  /** 评论总数 = 顶层评论 + 其下回复 后端分开返回 前端合并展示 */
  const commentCount = ref(0)
  let version = 0

  async function loadAuthor(id: string) {
    const current = ++version
    publisherId.value = id
    author.value = undefined
    authorFailed.value = false
    if (!id) {
      authorLoading.value = false
      return
    }
    authorLoading.value = true
    try {
      const info = await userApi.getPublicProfile(id)
      if (current !== version) return
      author.value = info
    } catch {
      if (current !== version) return
      authorFailed.value = true
    } finally {
      if (current === version) authorLoading.value = false
    }
  }

  function setArticle(nextTitle: string, content: string, nextPublisherId = '', nextTags: string[] = []) {
    title.value = nextTitle
    tags.value = nextTags
    headings.value = extractMarkdownHeadings(content)
    void loadAuthor(nextPublisherId)
  }

  function setCommentCount(value: number) {
    commentCount.value = Number.isFinite(value) && value > 0 ? Math.floor(value) : 0
  }

  function clearArticle() {
    version++
    title.value = ''
    tags.value = []
    headings.value = []
    publisherId.value = ''
    author.value = undefined
    authorLoading.value = false
    authorFailed.value = false
    commentCount.value = 0
  }

  return {
    title,
    tags,
    headings,
    publisherId,
    author,
    authorLoading,
    authorFailed,
    commentCount,
    setCommentCount,
    setArticle,
    clearArticle,
  }
})
