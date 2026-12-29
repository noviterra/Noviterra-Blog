import { LosslessNumber, stringify as stringifyJson } from 'lossless-json'
import { z } from 'zod'
import { ApiError, requestJson, requestStream } from './http'
import { safeAvatarUrl, safeExternalUrl } from '@/utils/url'

export type BackendService =
  'identity' | 'article' | 'notice' | 'user' | 'comment' | 'site' | 'agent' | 'file'
export type AuthMode = 'none' | 'optional' | 'required'

export interface TokenPair {
  accessToken: string
  refreshToken: string
}
export const maxSelfLinks = 10
export const selfLinkSchema = z.object({
  link_name: z
    .string()
    .trim()
    .refine(
      (name) => name.length > 0 && [...name].length < 10 && !/[\p{Cc}\p{Cf}]/u.test(name),
      '链接名称须为 1 到 9 个可见字符。',
    ),
  link: z
    .string()
    .trim()
    .refine((link) => {
      if ([...link].length > 2048 || /[\s\\<>"\p{Cc}]/u.test(link) || !safeExternalUrl(link)) return false
      const url = new URL(link)
      return !url.username && !url.password && /^https?:\/\/[^/?#@]+(?:[/?#]|$)/i.test(link)
    }, '请填写有效的 HTTP 或 HTTPS 网址，最多 2048 个字符。'),
})
export type SelfLink = z.infer<typeof selfLinkSchema>
export const selfLinksSchema = z
  .array(selfLinkSchema.catch({ link_name: '', link: '' }))
  .catch([])
  .transform((items) => items.filter((item) => item.link))

const forecastSchema = z.object({
  date: z.string(),
  week: z.string(),
  dayweather: z.string(),
  daytemp: z.string(),
  daywind: z.string(),
  daypower: z.string(),
  nightweather: z.string(),
  nighttemp: z.string(),
  nightwind: z.string(),
  nightpower: z.string(),
})
export type WeatherForecast = z.infer<typeof forecastSchema>

export interface UserInfo {
  province?: string
  city?: string
  weathers?: WeatherForecast[]
  id: string
  role: number
  isBlacklisted: boolean
  username: string
  email: string
  avatar: string
  age: number
  gender: number
  selfIntroduction: string
  selfLinks: SelfLink[]
}
export interface FriendApplication {
  link: string
  link_name: string
  self_information: string
  email: string
  logo: string
}

const bases: Record<BackendService, string> = {
  identity: import.meta.env.VITE_IDENTITY_API_BASE || '/api/identity',
  article: import.meta.env.VITE_ARTICLE_API_BASE || '/api/article',
  notice: import.meta.env.VITE_NOTICE_API_BASE || '/api/notice',
  user: import.meta.env.VITE_USER_API_BASE || '/api/user',
  comment: import.meta.env.VITE_COMMENT_API_BASE || '/api/comment',
  site: import.meta.env.VITE_SITE_API_BASE || '/api/site',
  agent: import.meta.env.VITE_AGENT_API_BASE || '/api/agent',
  file: import.meta.env.VITE_FILE_API_BASE || '/api/file',
}
for (const service of Object.keys(bases) as BackendService[])
  bases[service] = bases[service].replace(/\/$/, '')

const SESSION_STORAGE_KEY = 'noviterra:session'

function getStorageArea(kind: 'local' | 'session'): Storage | undefined {
  if (typeof window === 'undefined') return
  try {
    return kind === 'local' ? window.localStorage : window.sessionStorage
  } catch {
    return
  }
}

function parseStoredTokens(raw: string | null): TokenPair | undefined {
  if (!raw) return
  try {
    const value: unknown = JSON.parse(raw)
    if (
      typeof value === 'object' &&
      value !== null &&
      'accessToken' in value &&
      typeof value.accessToken === 'string' &&
      value.accessToken.length > 0 &&
      'refreshToken' in value &&
      typeof value.refreshToken === 'string' &&
      value.refreshToken.length > 0
    )
      return value as TokenPair
  } catch {
    // Ignore malformed or externally modified storage values.
  }
  return
}

function readTokens(storage: Storage | undefined): TokenPair | undefined {
  if (!storage) return
  try {
    return parseStoredTokens(storage.getItem(SESSION_STORAGE_KEY))
  } catch {
    return
  }
}

function readLocalTokens(): TokenPair | undefined {
  return readTokens(getStorageArea('local'))
}

/** Tokens persist across browser restarts and tabs; legacy sessionStorage sessions are migrated once. */
function storedTokens(): TokenPair | undefined {
  const local = readLocalTokens()
  if (local) return local
  const legacy = readTokens(getStorageArea('session'))
  if (!legacy) return
  writePersistedTokens(legacy)
  return legacy
}

function writePersistedTokens(value: TokenPair) {
  try {
    getStorageArea('local')?.setItem(SESSION_STORAGE_KEY, JSON.stringify(value))
    getStorageArea('session')?.removeItem(SESSION_STORAGE_KEY)
  } catch {
    // Disabled storage only limits persistence; in-memory auth still works.
  }
}

function clearPersistedTokens() {
  try {
    getStorageArea('local')?.removeItem(SESSION_STORAGE_KEY)
    getStorageArea('session')?.removeItem(SESSION_STORAGE_KEY)
  } catch {
    // Disabled storage only limits persistence; in-memory auth still works.
  }
}

let tokens = storedTokens()
let clearedListener: (() => void) | undefined
let setListener: ((value: TokenPair) => void) | undefined
let syncListener: ((value: TokenPair | undefined) => void) | undefined
export const tokenVault = {
  get: () => tokens,
  onClear(listener: () => void) {
    clearedListener = listener
  },
  onSet(listener: (value: TokenPair) => void) {
    setListener = listener
  },
  onSync(listener: (value: TokenPair | undefined) => void) {
    syncListener = listener
  },
  set(value: TokenPair) {
    tokens = value
    writePersistedTokens(value)
    setListener?.(value)
  },
  clear() {
    tokens = undefined
    clearPersistedTokens()
    clearedListener?.()
  },
}

if (typeof window !== 'undefined') {
  window.addEventListener('storage', (event) => {
    const local = getStorageArea('local')
    if (!local || (event.storageArea && event.storageArea !== local)) return
    if (event.key !== null && event.key !== SESSION_STORAGE_KEY) return
    const next = readLocalTokens()
    tokens = next
    if (next) setListener?.(next)
    else clearedListener?.()
    syncListener?.(next)
  })
}

type Envelope = { errcode?: number; code?: number; status?: number; message?: string }
function asEnvelope(value: unknown): Envelope | undefined {
  if (typeof value !== 'object' || value === null) return
  const item = value as Record<string, unknown>
  if (typeof item.errcode === 'number' || typeof item.code === 'number') return item as Envelope
}
function envelopeOf(raw: unknown): Envelope | undefined {
  if (typeof raw !== 'object' || raw === null) return
  const value = raw as Record<string, unknown>
  return asEnvelope(value.response) ?? asEnvelope(value.resp) ?? asEnvelope(value)
}
function assertBackendSuccess(raw: unknown): void {
  const envelope = envelopeOf(raw)
  if (!envelope) return
  const code = envelope.errcode ?? envelope.code
  if (typeof code === 'number' && code !== 0)
    throw new ApiError(envelope.message || '服务未能完成请求。', envelope.status, code)
}
function objectData(raw: unknown, field?: string): Record<string, unknown> {
  if (typeof raw !== 'object' || raw === null) throw new ApiError('接口返回的数据结构不正确。')
  const value = raw as Record<string, unknown>
  const selected = field ? value[field] : value
  if (typeof selected !== 'object' || selected === null) throw new ApiError('接口返回的数据结构不正确。')
  return selected as Record<string, unknown>
}

function adoptTokens(value: TokenPair) {
  tokens = value
  setListener?.(value)
}

async function withRefreshLock<T>(task: () => Promise<T>): Promise<T> {
  if (typeof navigator === 'undefined' || !('locks' in navigator)) return task()
  return navigator.locks.request('noviterra:token-refresh', { mode: 'exclusive' }, () => task())
}

async function rotateTokens(refreshToken: string, optional: boolean): Promise<TokenPair> {
  try {
    const raw = await requestJson(bases.identity + '/server/refreshaccesstoken', {
      method: 'POST',
      body: JSON.stringify({ refreshToken }),
    })
    assertBackendSuccess(raw)
    const token = objectData(raw, 'token')
    if (typeof token.accessToken !== 'string' || typeof token.refreshToken !== 'string')
      throw new ApiError('登录服务返回的凭证格式不正确。')
    // 后台查询等待换证期间可能已退出或换号，不能恢复旧会话。
    if (tokens?.refreshToken !== refreshToken) throw new ApiError('登录状态已更新。')
    const next = { accessToken: token.accessToken, refreshToken: token.refreshToken }
    tokenVault.set(next)
    return next
  } catch (error) {
    if (tokens?.refreshToken !== refreshToken) throw error
    // Another tab may have rotated the single-use refresh token first.
    const updated = readLocalTokens()
    if (updated && updated.refreshToken !== refreshToken) {
      adoptTokens(updated)
      return updated
    }
    // 可选鉴权的游客结果也可能源于服务暂时不可用，刷新请求失败时保留原会话。
    if (!optional || (error instanceof ApiError && error.status === 401)) tokenVault.clear()
    throw error
  }
}

let refreshRequest: Promise<TokenPair> | undefined
const refreshedAt = new WeakMap<TokenPair, number>()
async function refreshTokens(optional = false): Promise<TokenPair> {
  if (refreshRequest) return refreshRequest
  const refreshToken = tokenVault.get()?.refreshToken
  if (!refreshToken) {
    tokenVault.clear()
    throw new ApiError('登录状态已失效，请重新登录。', 401)
  }
  refreshRequest = withRefreshLock(async () => {
    const updated = readLocalTokens()
    if (updated && updated.refreshToken !== refreshToken) {
      adoptTokens(updated)
      return updated
    }
    return rotateTokens(refreshToken, optional)
  })
    .then((pair) => {
      refreshedAt.set(pair, Date.now())
      return pair
    })
    .finally(() => {
      refreshRequest = undefined
    })
  return refreshRequest
}

// 可选鉴权接口在凭证失效时也会返回 200。复用并发刷新，避免连续游客响应反复换证。
export async function recoverOptionalSession(accessToken: string) {
  if (!tokens || tokens.accessToken !== accessToken || Date.now() - (refreshedAt.get(tokens) ?? 0) < 30_000)
    return
  await refreshTokens(true)
}

/** Centralizes API base selection, bearer tokens, refresh and Go business-envelope errors. */
export async function backendRequest(
  service: BackendService,
  path: string,
  init: RequestInit = {},
  auth: AuthMode = 'none',
  timeoutMs = 12_000,
): Promise<unknown> {
  const url = bases[service] + path
  const execute = (accessToken?: string) =>
    requestJson(
      url,
      {
        ...init,
        headers: {
          ...init.headers,
          ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        },
      },
      timeoutMs,
    )
  let accessToken = tokenVault.get()?.accessToken
  if (auth === 'required' && !accessToken) throw new ApiError('请先登录账号。', 401)
  try {
    const raw = await execute(auth === 'none' ? undefined : accessToken)
    assertBackendSuccess(raw)
    return raw
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401 || auth === 'none') throw error
    const next = await refreshTokens()
    accessToken = next.accessToken
    const raw = await execute(accessToken)
    assertBackendSuccess(raw)
    return raw
  }
}
export async function backendStreamRequest(
  service: BackendService,
  path: string,
  init: RequestInit = {},
  auth: AuthMode = 'required',
  timeoutMs = 190_000,
): Promise<Response> {
  const url = bases[service] + path
  const execute = (accessToken?: string) =>
    requestStream(
      url,
      {
        ...init,
        headers: {
          ...init.headers,
          ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        },
      },
      timeoutMs,
    )
  let accessToken = tokenVault.get()?.accessToken
  if (auth === 'required' && !accessToken) throw new ApiError('请先登录账号。', 401)
  try {
    return await execute(auth === 'none' ? undefined : accessToken)
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401 || auth === 'none') throw error
    const next = await refreshTokens()
    accessToken = next.accessToken
    return execute(accessToken)
  }
}

export function int64Id(value: string): LosslessNumber {
  if (!/^[1-9]\d*$/.test(value)) throw new ApiError('编号格式不正确。')
  return new LosslessNumber(value)
}

export function jsonBody(value: unknown): RequestInit {
  const body = stringifyJson(value)
  if (!body) throw new ApiError('请求数据无法序列化。')
  return { method: 'POST', body }
}

export function parseTokenPair(raw: unknown): TokenPair {
  const token = objectData(raw, 'token')
  if (typeof token.accessToken !== 'string' || typeof token.refreshToken !== 'string')
    throw new ApiError('登录服务返回的凭证格式不正确。')
  return { accessToken: token.accessToken, refreshToken: token.refreshToken }
}

export function parseUserInfo(raw: unknown): UserInfo {
  const info = objectData(raw, 'info')
  const id = info.id
  const role = info.Role ?? info.role
  if (typeof id !== 'string' || typeof role !== 'number') throw new ApiError('用户资料返回格式不正确。')
  return {
    id,
    role,
    username: typeof info.username === 'string' ? info.username : '',
    email: typeof info.email === 'string' ? info.email : '',
    avatar: typeof info.avatar === 'string' ? safeAvatarUrl(info.avatar) : '',
    age: typeof info.age === 'number' ? info.age : 0,
    gender: typeof info.gender === 'number' ? info.gender : 0,
    selfIntroduction: typeof info.self_introduction === 'string' ? info.self_introduction : '',
    selfLinks: selfLinksSchema.parse(info.self_link),
    province: typeof info.province === 'string' ? info.province : '',
    city: typeof info.city === 'string' ? info.city : '',
    weathers: z.array(forecastSchema).catch([]).parse(info.weathers),
    isBlacklisted: info.is_blacklisted === true,
  }
}

export function backendMessage(raw: unknown, fallback: string): string {
  if (typeof raw !== 'object' || raw === null) return fallback
  const root = raw as Record<string, unknown>
  for (const candidate of [root.response, root.resp, root]) {
    if (typeof candidate === 'object' && candidate !== null) {
      const message = (candidate as Record<string, unknown>).message
      if (typeof message === 'string' && message.trim()) return message
    }
  }
  return fallback
}
