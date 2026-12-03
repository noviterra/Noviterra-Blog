<script setup lang="ts">
import { Moon, Sun } from '@lucide/vue'
import { useThemeStore } from '@/stores/theme'
const theme = useThemeStore()
</script>
<template>
  <button
    class="icon-button"
    type="button"
    :aria-label="theme.isDark ? '切换浅色模式' : '切换深色模式'"
    :title="theme.isDark ? '切换浅色模式' : '切换深色模式'"
    @click="theme.toggle"
  >
    <Sun v-if="theme.isDark" :size="18" /><Moon v-else :size="18" />
  </button>
</template>
