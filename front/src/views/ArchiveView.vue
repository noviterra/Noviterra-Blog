<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Archive, CalendarDays } from '@lucide/vue'
import { articleManagementApi, type ArticleArchiveItem } from '@/services/api'
import { errorMessage } from '@/services/http'
import ContentState from '@/components/common/ContentState.vue'
import { formatDate } from '@/utils/format'
import { site } from '@/config/site'

const items = ref<ArticleArchiveItem[]>([])
const loading = ref(false)
const error = ref('')
async function load() {
  loading.value = true
  error.value = ''
  try {
    items.value = await articleManagementApi.archive()
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    loading.value = false
  }
}
onMounted(() => {
  if (site.dataSource !== 'demo') void load()
})
</script>
<template>
  <section v-if="site.dataSource === 'demo'" class="glass-card archive-card">
    <span class="eyebrow">A QUIET TIMELINE</span>
    <h1>文章归档</h1>
    <p>演示模式保持原来的内容列表。接入 API 数据源后会读取后端时间轴。</p>
  </section>
  <section v-else class="glass-card archive-card" aria-labelledby="archive-title" :aria-busy="loading">
    <span class="eyebrow"><Archive :size="15" /> THE JOURNAL TIMELINE</span>
    <h1 id="archive-title">文章归档</h1>
    <p class="archive-note">按后端归档事件展示；现有接口只返回标题、操作类型和 Unix 时间，不包含文章 ID。</p>
    <div v-if="loading" class="archive-empty">正在整理时间线…</div>
    <ContentState v-else-if="error" title="归档暂时无法加载" :description="error" retry @retry="load" />
    <div v-else-if="!items.length" class="archive-empty">暂时没有归档记录。</div>
    <ol v-else class="timeline">
      <li v-for="(item, index) in items" :key="`${item.title}-${item.actionTime}-${index}`">
        <span class="timeline-dot" aria-hidden="true"></span>
        <time><CalendarDays :size="14" />{{ formatDate(item.actionTime) }}</time>
        <strong>{{ item.title }}</strong>
        <span class="event-kind">{{ item.action === 'create' ? '发布' : '更新' }}</span>
      </li>
    </ol>
  </section>
</template>
<style scoped>
.archive-card {
  max-width: 900px;
  margin-inline: auto;
  padding: clamp(24px, 5vw, 45px);
}
.archive-card h1 {
  margin: 10px 0;
  font: 700 clamp(27px, 4vw, 36px)/1.25 var(--font-display);
}
.archive-card > p {
  color: var(--muted);
  line-height: 1.8;
}
.eyebrow {
  display: flex;
  align-items: center;
  gap: 8px;
}
.archive-note {
  font-size: 14px;
}
.archive-empty {
  padding: 42px 12px;
  color: var(--muted);
  text-align: center;
}
.timeline {
  position: relative;
  display: grid;
  gap: 0;
  margin: 28px 0 0 7px;
  padding: 0 0 0 25px;
  list-style: none;
  border-left: 1px solid var(--border);
}
.timeline li {
  position: relative;
  display: grid;
  grid-template-columns: 150px 1fr auto;
  align-items: center;
  gap: 12px;
  padding: 15px 0;
  border-bottom: 1px dashed var(--border);
}
.timeline-dot {
  position: absolute;
  left: -31px;
  width: 11px;
  height: 11px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 0 5px var(--accent-soft);
}
.timeline time {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--muted);
  font-size: 13px;
}
.event-kind {
  border-radius: 20px;
  padding: 4px 10px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 12px;
}
@media (max-width: 560px) {
  .timeline li {
    grid-template-columns: 1fr auto;
  }
  .timeline time {
    grid-column: 1 / -1;
  }
}
</style>
