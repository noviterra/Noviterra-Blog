import type { ObjectDirective } from 'vue'

/** Progressive enhancement: leave content visible if IntersectionObserver is unavailable. */
const observers = new WeakMap<HTMLElement, IntersectionObserver>()
export const vReveal: ObjectDirective<HTMLElement> = {
  mounted(el) {
    if (!('IntersectionObserver' in window) || window.matchMedia('(prefers-reduced-motion: reduce)').matches)
      return
    el.dataset.reveal = 'pending'
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry?.isIntersecting) {
          el.dataset.reveal = 'visible'
          observer.disconnect()
          observers.delete(el)
        }
      },
      { rootMargin: '0px 0px -5% 0px' },
    )
    observers.set(el, observer)
    observer.observe(el)
  },
  unmounted(el) {
    observers.get(el)?.disconnect()
    observers.delete(el)
  },
}
