<script setup lang="ts">
import { Heart } from '@lucide/vue'
import WeatherWidget from '@/components/widgets/WeatherWidget.vue'
import CalendarWidget from '@/components/widgets/CalendarWidget.vue'
import TagCloud from '@/components/widgets/TagCloud.vue'
</script>
<template>
  <aside class="right-rail" aria-label="生活小组件">
    <WeatherWidget /><CalendarWidget /><TagCloud />
    <p class="rail-caption"><Heart :size="11" :stroke-width="1.5" /> 认真生活，温柔记录。</p>
  </aside>
</template>
<style scoped>
.right-rail {
  display: flex;
  flex-direction: column;
  gap: 21px;
  min-width: 0;
}
.rail-caption {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #fffaf1;
  text-shadow:
    0 1px 6px #101920,
    0 1px 15px #101920;
  margin: 0;
  letter-spacing: 0.05em;
}
@media (max-width: 1279px) {
  .right-rail {
    display: none;
  }
}
</style>
