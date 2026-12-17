import { ref } from 'vue'
import { defineStore } from 'pinia'
import { commentApi, type ArticleListInteraction } from '@/services/api'

export type ArticleInteractionLoadState = 'idle' | 'loading' | 'ready' | 'error'

/** 同一渲染周期内聚合卡片请求，避免每张文章卡片单独发送一次互动数据请求。 */
export const useArticleInteractionsStore = defineStore('articleInteractions', () => {
  const interactions = ref<Record<string, ArticleListInteraction>>({})
  const states = ref<Record<string, ArticleInteractionLoadState>>({})
  const pending = new Set<string>()
  const queued = new Set<string>()
  const dirty = new Set<string>()
  let scheduled = false

  function schedule() {
    if (scheduled) return
    scheduled = true
    queueMicrotask(() => {
      scheduled = false
      void flush()
    })
  }

  function ensure(articleId: string, refresh = false) {
    if (!/^[1-9]\d*$/.test(articleId)) return
    if (pending.has(articleId)) {
      if (refresh) dirty.add(articleId)
      return
    }
    if (!refresh && interactions.value[articleId]) return

    pending.add(articleId)
    if (!interactions.value[articleId]) {
      states.value = {
        ...states.value,
        [articleId]: 'loading',
      }
    }
    queued.add(articleId)
    schedule()
  }

  async function flush() {
    if (!queued.size) return
    const articleIds = [...queued]
    queued.clear()

    try {
      const result = await commentApi.articleListInteractions(articleIds)
      const nextInteractions = { ...interactions.value }
      const nextStates = { ...states.value }
      for (const articleId of articleIds) {
        const item = result[articleId]
        if (item) {
          nextInteractions[articleId] = item
          nextStates[articleId] = 'ready'
        } else if (!nextInteractions[articleId]) {
          nextStates[articleId] = 'error'
        }
      }
      interactions.value = nextInteractions
      states.value = nextStates
    } catch {
      const nextStates = { ...states.value }
      for (const articleId of articleIds) {
        if (!interactions.value[articleId]) nextStates[articleId] = 'error'
      }
      states.value = nextStates
    } finally {
      for (const articleId of articleIds) pending.delete(articleId)
      if (dirty.size) {
        const refreshIds = [...dirty]
        dirty.clear()
        for (const articleId of refreshIds) ensure(articleId, true)
      }
    }
  }

  function get(articleId: string): ArticleListInteraction | undefined {
    return interactions.value[articleId]
  }

  function stateOf(articleId: string): ArticleInteractionLoadState {
    if (interactions.value[articleId]) return 'ready'
    return states.value[articleId] ?? 'idle'
  }

  return {
    ensure,
    get,
    stateOf,
  }
})
