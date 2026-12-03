import { onScopeDispose, ref, watch, type Ref } from 'vue'
/** Every pending timer is cleaned up when its Vue scope ends. */
export function useDebouncedRef(source: Ref<string>, delay = 350) {
  const debounced = ref(source.value)
  let timer: ReturnType<typeof setTimeout> | undefined
  watch(source, (value) => {
    clearTimeout(timer)
    timer = setTimeout(() => {
      debounced.value = value
    }, delay)
  })
  onScopeDispose(() => clearTimeout(timer))
  return debounced
}
