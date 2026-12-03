import { parse } from 'lossless-json'

export class ApiError extends Error {
  constructor(
    message: string,
    public readonly status?: number,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}
/** Preserve large integer literals BEFORE JS can round them. Do not use response.json() for Go int64 IDs. */
export function parseApiJson(text: string): unknown {
  return parse(text, undefined, (literal: string) => {
    const value = Number(literal)
    return /^-?\d+$/.test(literal) && !Number.isSafeInteger(value) ? literal : value
  }) as unknown
}
export async function requestJson(url: string, options: RequestInit = {}): Promise<unknown> {
  const timeout = AbortSignal.timeout(12_000)
  const signal = options.signal ? AbortSignal.any([options.signal, timeout]) : timeout
  let response: Response
  try {
    response = await fetch(url, {
      ...options,
      signal,
      credentials: 'omit',
      headers: {
        Accept: 'application/json',
        ...(options.body ? { 'Content-Type': 'application/json' } : {}),
        ...options.headers,
      },
    })
  } catch (error) {
    if (options.signal?.aborted) throw error
    if (timeout.aborted) throw new ApiError('请求超时了，请稍后再试。')
    throw new ApiError('暂时连接不上内容服务，请检查服务地址或稍后重试。')
  }
  if (!response.ok)
    throw new ApiError(
      response.status === 404 ? '这篇内容暂时找不到了。' : '内容服务暂不可用，请稍后重试。',
      response.status,
    )
  let body: string
  try {
    body = await response.text()
  } catch (error) {
    if (options.signal?.aborted) throw error
    if (timeout.aborted) throw new ApiError('请求超时了，请稍后再试。')
    throw new ApiError('连接中断，请稍后重试。')
  }
  try {
    return parseApiJson(body)
  } catch {
    throw new ApiError('内容服务返回了无法识别的数据。')
  }
}
export function errorMessage(error: unknown): string {
  return error instanceof ApiError ? error.message : '加载时遇到一点问题，请稍后重试。'
}
