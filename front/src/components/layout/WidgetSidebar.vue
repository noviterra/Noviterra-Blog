<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import WeatherWidget from '@/components/widgets/WeatherWidget.vue'
import CalendarWidget from '@/components/widgets/CalendarWidget.vue'
import TagCloud from '@/components/widgets/TagCloud.vue'

const route = useRoute()
/** 灵感标签只在文章相关页面出现，其余页面不再挂这块小板子 */
const showTagCloud = computed(() => route.meta.group === 'articles')
</script>
<template>
  <aside class="right-rail" aria-label="生活小组件">
    <WeatherWidget /><CalendarWidget /><TagCloud v-if="showTagCloud" />
  </aside>
</template>
<style scoped>
.right-rail {
  display: flex;
  flex-direction: column;
  gap: 21px;
  min-width: 0;
}
@media (max-width: 1279px) {
  .right-rail {
    display: none;
  }
}
</style>
