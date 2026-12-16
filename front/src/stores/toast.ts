import { ref } from 'vue'
import { defineStore } from 'pinia'

export type ToastKind = 'success' | 'error'
export interface ToastItem {
  id: number
  kind: ToastKind
  text: string
}

/** 卡片倒计时时长 与进度条动画共用一个常量 */
export const TOAST_DURATION = 3000
/** 最多同时显示几张 超出后最早的先让位 */
const MAX_VISIBLE = 5

/**
 * 全站统一的执行结果提示。
 * 右下角固定弹出 三秒后自动消失 也可以手动叉掉 多条时最早的在上 新的在下 互不覆盖。
 */
export const useToastStore = defineStore('toast', () => {
  const toasts = ref<ToastItem[]>([])
  const timers = new Map<number, ReturnType<typeof setTimeout>>()
  let sequence = 0

  function dismiss(id: number) {
    const timer = timers.get(id)
    if (timer) clearTimeout(timer)
    timers.delete(id)
    toasts.value = toasts.value.filter((item) => item.id !== id)
  }

  function push(kind: ToastKind, text: string) {
    const message = (text || '').trim()
    if (!message) return 0
    const id = ++sequence
    toasts.value = [...toasts.value, { id, kind, text: message }]
    while (toasts.value.length > MAX_VISIBLE) dismiss(toasts.value[0]?.id ?? id)
    timers.set(
      id,
      setTimeout(() => dismiss(id), TOAST_DURATION),
    )
    return id
  }

  function success(text: string) {
    return push('success', text)
  }
  function fail(text: string) {
    return push('error', text)
  }
  function clear() {
    for (const timer of timers.values()) clearTimeout(timer)
    timers.clear()
    toasts.value = []
  }

  return { toasts, push, success, fail, dismiss, clear }
})
