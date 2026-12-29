import { computed, onScopeDispose, reactive, watch } from 'vue'
import { defineStore } from 'pinia'
import { commentApi, type ArticleListInteraction } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { ApiError, errorMessage } from '@/services/http'
import { useAuthStore } from './auth'
import { useToastStore } from './toast'

export type ArticleInteractionLoadState = 'idle' | 'loading' | 'ready' | 'error'
type Action = 'like' | 'collect'

export const useArticleInteractionsStore = defineStore('articleInteractions', () => {
  const auth = useAuthStore()
  const toast = useToastStore()
  const interactions = reactive(new Map<string, ArticleListInteraction>())
  const states = reactive(new Map<string, ArticleInteractionLoadState>())
  const writing = reactive(new Set<string>())
  const queued = new Map<string, boolean>()
  const latest = new Map<string, symbol>()
  const visible = new Map<string, { total: number; details: number }>()
  const channel =
    typeof window.BroadcastChannel === 'function'
      ? new window.BroadcastChannel('noviterra:article-interactions')
      : undefined

  function ensure(id: string, refresh = false, detail = false) {
    if (!/^[1-9]\d*$/.test(id) || writing.has(id)) return
    if (!refresh && (interactions.has(id) || latest.has(id))) return
    if (!queued.size) queueMicrotask(flush)
    queued.set(id, detail || queued.get(id) === true)
    latest.delete(id)
    if (!interactions.has(id)) states.set(id, 'loading')
  }

  // 同一轮渲染的卡片共用批量请求，正文仍读取单篇接口。
  function flush() {
    const cards: string[] = []
    for (const [id, detail] of queued) {
      if (detail) void load([id], id)
      else cards.push(id)
    }
    queued.clear()
    if (cards.length) void load(cards)
  }

  async function load(ids: string[], detailId?: string) {
    const request = Symbol()
    for (const id of ids) latest.set(id, request)
    let result: Record<string, ArticleListInteraction> = {}
    try {
      if (detailId) {
        const item = await commentApi.interaction(detailId)
        result[detailId] = { ...item, articleId: detailId, err: false }
      } else {
        result = await commentApi.articleListInteractions(ids)
      }
    } catch {
      // 刷新失败保留最近一次确认的状态。首次加载失败允许手动重试。
    }
    for (const id of ids) {
      if (latest.get(id) !== request) continue
      latest.delete(id)
      const item = result[id]
      if (item && !item.err) {
        interactions.set(id, item)
        states.set(id, 'ready')
      } else if (!interactions.has(id)) states.set(id, 'error')
    }
  }

  function refreshVisible(id: string) {
    const views = visible.get(id)
    if (views) ensure(id, true, views.details > 0)
  }

  function observe(id: string, detail: boolean) {
    const views = visible.get(id) ?? { total: 0, details: 0 }
    visible.set(id, views)
    views.total++
    if (detail) views.details++
    refreshVisible(id)
    return () => {
      if (detail) views.details--
      if (--views.total === 0) visible.delete(id)
    }
  }

  function refreshAll() {
    for (const id of visible.keys()) refreshVisible(id)
  }
  watch(
    () => auth.session?.accessToken,
    () => {
      latest.clear()
      queued.clear()
      interactions.clear()
      states.clear()
      writing.clear()
      refreshAll()
    },
    { flush: 'sync' },
  )

  // 首页在新标签页打开正文。只通知文章编号，各标签页用自己的会话重新查询。
  if (channel)
    channel.onmessage = ({ data }) => {
      if (typeof data === 'string') refreshVisible(data)
    }
  function onVisible() {
    if (document.visibilityState === 'visible') refreshAll()
  }
  document.addEventListener('visibilitychange', onVisible)
  onScopeDispose(() => {
    channel?.close()
    document.removeEventListener('visibilitychange', onVisible)
  })

  async function toggle(id: string, kind: Action) {
    const token = auth.session?.accessToken
    if (!token || writing.has(id)) return
    const current = interactions.get(id)
    if (!current) {
      ensure(id, false, true)
      return
    }
    const flag = kind === 'like' ? 'liked' : 'collected'
    const count = kind === 'like' ? 'likeCount' : 'collectCount'
    const active = current[flag]
    const alreadyApplied = kind === 'like' ? (active ? 4017 : 4015) : active ? 4006 : 4004
    writing.add(id)
    queued.delete(id)
    latest.delete(id)
    try {
      let message: string
      let countDelta = active ? -1 : 1
      try {
        const raw =
          kind === 'like'
            ? await commentApi.like(id, active ? 'unlike' : 'like')
            : await commentApi.collect(id, active ? 'uncollect' : 'collect')
        message = backendMessage(raw, active ? '已取消。' : '操作成功！')
      } catch (cause) {
        // 服务端已处于目标状态，纠正图标，不重发写请求。
        if (!(cause instanceof ApiError) || cause.code !== alreadyApplied) {
          if (token === auth.session?.accessToken) toast.fail(errorMessage(cause))
          return
        }
        message = cause.message
        countDelta = 0
      }
      channel?.postMessage(id)
      if (token !== auth.session?.accessToken) return
      interactions.set(id, {
        ...current,
        [flag]: !active,
        [count]: Math.max(0, current[count] + countDelta),
      })
      toast.success(message)
    } finally {
      if (token === auth.session?.accessToken) writing.delete(id)
      refreshVisible(id)
    }
  }

  return {
    ensure,
    observe,
    toggle,
    get: (id: string) => interactions.get(id),
    busy: (id: string) => writing.has(id),
    stateOf: (id: string) => states.get(id) ?? 'idle',
  }
})

export function useArticleInteraction(articleId: () => string, detail = true) {
  const store = useArticleInteractionsStore()
  watch(
    articleId,
    (id, _, cleanup) => {
      if (id) cleanup(store.observe(id, detail))
    },
    { immediate: true },
  )
  const state = computed(() => store.stateOf(articleId()))
  return {
    interaction: computed(() => store.get(articleId())),
    state,
    busy: computed(() => store.busy(articleId()) || state.value === 'loading'),
    toggle: (kind: Action) => store.toggle(articleId(), kind),
  }
}
