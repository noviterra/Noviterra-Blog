import { createPinia, disposePinia, getActivePinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const { articleListInteractions, interaction, like, collect } = vi.hoisted(() => ({
  articleListInteractions: vi.fn(),
  interaction: vi.fn(),
  like: vi.fn(),
  collect: vi.fn(),
}))

vi.mock('@/services/api', () => ({
  commentApi: { articleListInteractions, interaction, like, collect },
}))

import { useArticleInteractionsStore } from '@/stores/articleInteractions'

import { tokenVault } from '@/services/backend'
import { ApiError } from '@/services/http'
import { useToastStore } from '@/stores/toast'

const item = {
  articleId: '1001',
  liked: false,
  collected: false,
  likeCount: 3,
  collectCount: 2,
  viewCount: 5,
  err: false,
}

describe('article interactions store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    tokenVault.set({ accessToken: 'one', refreshToken: 'one' })
    vi.resetAllMocks()
  })

  afterEach(() => {
    useToastStore().clear()
    disposePinia(getActivePinia()!)
    tokenVault.clear()
    vi.unstubAllGlobals()
  })

  it('coalesces cards rendered in the same cycle into one request', async () => {
    articleListInteractions.mockResolvedValue({
      '1001': {
        articleId: '1001',
        liked: true,
        collected: false,
        likeCount: 12,
        collectCount: 3,
        viewCount: 345,
        err: false,
      },
      '1002': {
        articleId: '1002',
        liked: false,
        collected: true,
        likeCount: 8,
        collectCount: 5,
        viewCount: 99,
        err: false,
      },
    })
    const store = useArticleInteractionsStore()

    store.ensure('1001', true)
    store.ensure('1002', true)

    await vi.waitFor(() => expect(articleListInteractions).toHaveBeenCalledTimes(1))
    expect(articleListInteractions).toHaveBeenCalledWith(['1001', '1002'])
    await vi.waitFor(() => {
      expect(store.get('1001')).toMatchObject({ liked: true, likeCount: 12, viewCount: 345 })
      expect(store.get('1002')).toMatchObject({ collected: true, collectCount: 5 })
    })
  })

  it('ignores an earlier response after a confirmed write, even when the follow-up read fails', async () => {
    const store = useArticleInteractionsStore()
    interaction.mockResolvedValueOnce(item)
    store.observe('1001', true)
    await vi.waitFor(() => expect(store.get('1001')?.liked).toBe(false))
    let finish!: (data: typeof item) => void
    interaction.mockReturnValueOnce(
      new Promise<typeof item>((resolve) => {
        finish = resolve
      }),
    )
    store.ensure('1001', true, true)
    await vi.waitFor(() => expect(interaction).toHaveBeenCalledTimes(2))
    interaction.mockRejectedValueOnce(new Error('offline'))
    like.mockResolvedValue({ message: 'ok' })
    await store.toggle('1001', 'like')
    finish(item)
    await vi.waitFor(() => expect(interaction).toHaveBeenCalledTimes(3))
    expect(store.get('1001')).toMatchObject({ liked: true, likeCount: 4 })
    expect(like).toHaveBeenCalledExactlyOnceWith('1001', 'like')
  })

  it.each([
    ['like', false, 4015],
    ['collect', false, 4004],
    ['like', true, 4017],
    ['collect', true, 4006],
  ] as const)('repairs %s on conflict (active %s) without a second write', async (kind, active, code) => {
    const store = useArticleInteractionsStore()
    const key = kind === 'like' ? 'liked' : 'collected'
    interaction.mockResolvedValueOnce({ ...item, [key]: active }).mockRejectedValueOnce(new Error('offline'))
    const write = kind === 'like' ? like : collect
    write.mockRejectedValueOnce(new ApiError('already applied', 400, code))
    store.observe('1001', true)
    await vi.waitFor(() => expect(store.get('1001')?.[key]).toBe(active))
    await store.toggle('1001', kind)
    expect(store.get('1001')?.[key]).toBe(!active)
    expect(write).toHaveBeenCalledOnce()
  })

  it('does not reuse the previous account or accept its late response', async () => {
    const store = useArticleInteractionsStore()
    let finish!: (data: typeof item) => void
    interaction.mockReturnValueOnce(
      new Promise<typeof item>((resolve) => {
        finish = resolve
      }),
    )
    store.observe('1001', true)
    await vi.waitFor(() => expect(interaction).toHaveBeenCalledOnce())
    interaction.mockResolvedValueOnce({ ...item, liked: true })
    tokenVault.set({ accessToken: 'other', refreshToken: 'other' })
    await vi.waitFor(() => expect(store.get('1001')?.liked).toBe(true))
    finish(item)
    await Promise.resolve()
    expect(store.get('1001')?.liked).toBe(true)
    tokenVault.clear()
    expect(store.get('1001')).toBeUndefined()
  })

  it('refreshes a card on a change from another tab and on return to the list', async () => {
    const channels: { onmessage?: (event: { data: string }) => void }[] = []
    vi.stubGlobal(
      'BroadcastChannel',
      class {
        constructor() {
          channels.push(this)
        }
        onmessage?: (event: { data: string }) => void
        close() {}
      },
    )
    const store = useArticleInteractionsStore()
    articleListInteractions
      .mockResolvedValueOnce({ '1001': item })
      .mockResolvedValueOnce({ '1001': { ...item, collected: true } })
      .mockResolvedValueOnce({ '1001': { ...item, liked: true } })
    const stop = store.observe('1001', false)
    await vi.waitFor(() => expect(store.get('1001')?.collected).toBe(false))
    channels[0]?.onmessage?.({ data: '1001' })
    await vi.waitFor(() => expect(store.get('1001')?.collected).toBe(true))
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.waitFor(() => expect(store.get('1001')?.liked).toBe(true))
    stop()
    channels[0]?.onmessage?.({ data: '1001' })
    await Promise.resolve()
    expect(articleListInteractions).toHaveBeenCalledTimes(3)
  })

  it('does not write when interaction state is unknown or a toggle is already pending', async () => {
    const store = useArticleInteractionsStore()
    interaction.mockResolvedValue({ ...item, liked: true })
    store.observe('1001', true)
    await store.toggle('1001', 'like')
    expect(like).not.toHaveBeenCalled()
    await vi.waitFor(() => expect(store.get('1001')?.liked).toBe(true))
    interaction.mockResolvedValue(item)
    await Promise.all([store.toggle('1001', 'like'), store.toggle('1001', 'like')])
    expect(like).toHaveBeenCalledExactlyOnceWith('1001', 'unlike')
    expect(store.get('1001')?.liked).toBe(false)
  })
})
