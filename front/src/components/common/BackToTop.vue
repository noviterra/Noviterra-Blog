<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { ArrowUp } from '@lucide/vue'
const shown = ref(false)
function scroll() {
  shown.value = window.scrollY > 500
}
function top() {
  window.scrollTo({
    top: 0,
    behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
  })
}
onMounted(() => {
  window.addEventListener('scroll', scroll, { passive: true })
  scroll()
})
onUnmounted(() => window.removeEventListener('scroll', scroll))
</script>
<template>
  <button v-if="shown" type="button" class="back-top icon-button" aria-label="回到顶部" @click="top">
    <ArrowUp />
  </button>
</template>
<style scoped>
.back-top {
  position: fixed;
  right: 22px;
  bottom: 22px;
  z-index: 30;
  box-shadow: var(--shadow);
  background: var(--surface-solid);
}
</style>
