<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, useId, watch } from 'vue'
import { Search, X } from '@lucide/vue'
import { useRoute, useRouter } from 'vue-router'
import { useDebouncedRef } from '@/composables/useDebouncedRef'
const id = useId()
const route = useRoute()
const router = useRouter()
const input = ref<HTMLInputElement>()
const query = ref(typeof route.query.q === 'string' ? route.query.q : '')
const composing = ref(false)
const safeQuery = computed(() => query.value.trim().slice(0, 20))
const debounced = useDebouncedRef(query, 350)
// IME composition must finish before a Chinese search is submitted.
function search() {
  if (composing.value) return
  const q = safeQuery.value || undefined
  if (route.name !== 'article-category' || (route.query.q || undefined) === q) return
  void router.replace({ name: 'article-category', params: route.params, query: { ...route.query, q } })
}
watch(debounced, (value) => {
  if (value === query.value && value.trim()) search()
  else if (value === query.value && typeof route.query.q === 'string') search()
})
watch(
  () => route.query.q,
  (value) => {
    query.value = typeof value === 'string' ? value : ''
  },
)
function clearAndFocus() {
  query.value = ''
  input.value?.focus()
}
function clearAndBlur(event: KeyboardEvent) {
  if (event.isComposing || composing.value) return
  query.value = ''
  input.value?.blur()
}
function shortcut(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    input.value?.focus()
  }
}
onMounted(() => window.addEventListener('keydown', shortcut))
onUnmounted(() => window.removeEventListener('keydown', shortcut))
</script>
<template>
  <form class="search-box" role="search" @submit.prevent="search">
    <Search :size="16" aria-hidden="true" />
    <label class="sr-only" :for="id">搜索文章</label>
    <input
      :id="id"
      ref="input"
      v-model="query"
      name="q"
      type="search"
      autocomplete="off"
      maxlength="20"
      placeholder="输入关键词，查找文章…"
      @compositionstart="composing = true"
      @compositionend="composing = false"
      @keydown.esc="clearAndBlur"
    />
    <button v-if="query" type="button" aria-label="清空搜索" @click="clearAndFocus">
      <X :size="14" />
    </button>
    <kbd v-else aria-hidden="true">Ctrl / ⌘ K</kbd>
  </form>
</template>
<style scoped>
.search-box {
  display: flex;
  align-items: center;
  gap: 9px;
  min-height: 46px;
  width: 100%;
  padding: 0 12px;
  border: 1px solid var(--field-border);
  border-radius: 11px;
  background: var(--accent-soft);
  color: var(--muted);
}
.search-box:focus-within {
  border-color: var(--accent);
}
.search-box input {
  border: 0;
  outline: 0;
  padding: 0;
  background: transparent;
  min-width: 0;
  width: 100%;
  font-size: 16px;
  color: var(--ink);
}
.search-box input::-webkit-search-cancel-button {
  display: none;
}
.search-box input::placeholder {
  color: var(--muted);
}
.search-box button {
  border: 0;
  background: none;
  padding: 4px;
  color: var(--subtle);
}
.search-box kbd {
  white-space: nowrap;
  border: 1px solid var(--field-border);
  padding: 1px 4px;
  font-size: 12px;
  border-radius: 4px;
}
</style>
