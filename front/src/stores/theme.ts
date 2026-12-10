import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import type { ThemePreference } from '@/types/blog'

export const useThemeStore = defineStore('theme', () => {
  const media = window.matchMedia('(prefers-color-scheme: dark)')
  const systemDark = ref(media.matches)
  const preference = ref<ThemePreference>('system')
  try {
    const saved = localStorage.getItem('noviterra:theme')
    if (saved === 'light' || saved === 'dark' || saved === 'system') preference.value = saved
  } catch {
    /* A blocked storage must not break navigation. */
  }
  const isDark = computed(
    () => preference.value === 'dark' || (preference.value === 'system' && systemDark.value),
  )
  function apply() {
    document.documentElement.classList.toggle('dark', isDark.value)
    document.documentElement.style.colorScheme = isDark.value ? 'dark' : 'light'
    document
      .querySelector('meta[name="theme-color"]')
      ?.setAttribute('content', isDark.value ? '#0f1724' : '#f4f7fb')
  }
  function setPreference(value: ThemePreference) {
    preference.value = value
    try {
      localStorage.setItem('noviterra:theme', value)
    } catch {
      /* Keep in-memory preference. */
    }
    apply()
  }
  function syncStorage(event: StorageEvent) {
    if (event.key !== 'noviterra:theme' && event.key !== null) return
    const next = event.newValue
    preference.value = next === 'dark' || next === 'light' ? next : 'system'
    apply()
  }
  function syncMedia(event: MediaQueryListEvent) {
    systemDark.value = event.matches
    apply()
  }
  /** The application shell owns these global listeners and removes them when unmounted. */
  function initialize() {
    apply()
    media.addEventListener('change', syncMedia)
    window.addEventListener('storage', syncStorage)
    return () => {
      media.removeEventListener('change', syncMedia)
      window.removeEventListener('storage', syncStorage)
    }
  }
  function toggle() {
    setPreference(isDark.value ? 'light' : 'dark')
  }
  return { preference, isDark, setPreference, toggle, initialize }
})
