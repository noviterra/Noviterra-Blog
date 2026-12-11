<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Archive, CalendarDays, PenLine, Send } from '@lucide/vue'
import { articleManagementApi, type ArticleArchiveItem } from '@/services/api'
import { errorMessage } from '@/services/http'
import ContentState from '@/components/common/ContentState.vue'
import { formatDate } from '@/utils/format'
import { site } from '@/config/site'

interface ArchiveMonth {
  label: string
  items: ArticleArchiveItem[]
}
interface ArchiveYear {
  year: string
  total: number
  months: ArchiveMonth[]
}

const items = ref<ArticleArchiveItem[]>([])
const loading = ref(false)
const error = ref('')
const actionMeta = {
  publish: { label: '首次发布', icon: Send },
  update: { label: '内容更新', icon: PenLine },
} as const

// 后端已按时间倒序返回事件流 这里只做展示层的年份与月份聚合
const groups = computed<ArchiveYear[]>(() => {
  const years: ArchiveYear[] = []
  for (const item of items.value) {
    const date = new Date(item.actionTime)
    if (!Number.isFinite(item.actionTime) || item.actionTime <= 0) continue
    const year = String(date.getFullYear())
    const month = `${date.getMonth() + 1} 月`
    let yearGroup = years.find((entry) => entry.year === year)
    if (!yearGroup) {
      yearGroup = { year, total: 0, months: [] }
      years.push(yearGroup)
    }
    let monthGroup = yearGroup.months.find((entry) => entry.label === month)
    if (!monthGroup) {
      monthGroup = { label: month, items: [] }
      yearGroup.months.push(monthGroup)
    }
    monthGroup.items.push(item)
    yearGroup.total += 1
  }
  return years
})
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
    <p class="archive-note">
      数据来自 <code>GET /novblog/article/archive</code>：后端把每篇文章的发布时间记为
      <strong>首次发布</strong>、内容与信息变更时间记为 <strong>内容更新</strong>，按时间倒序返回。
    </p>
    <p v-if="!loading && groups.length" class="archive-summary">
      共 <strong>{{ items.length }}</strong> 条动态，跨越 <strong>{{ groups.length }}</strong> 个年份。
    </p>
    <div v-if="loading" class="archive-empty">正在整理时间线…</div>
    <ContentState v-else-if="error" title="归档暂时无法加载" :description="error" retry @retry="load" />
    <div v-else-if="!groups.length" class="archive-empty">暂时没有归档记录。</div>
    <div v-else class="archive-groups">
      <section v-for="year in groups" :key="year.year" class="archive-year">
        <header>
          <h2>{{ year.year }}</h2>
          <span>{{ year.total }} 条</span>
        </header>
        <div v-for="month in year.months" :key="`${year.year}-${month.label}`" class="archive-month">
          <h3>{{ month.label }}</h3>
          <ol class="timeline">
            <li v-for="(item, index) in month.items" :key="`${item.title}-${item.actionTime}-${index}`">
              <span class="timeline-dot" aria-hidden="true"></span>
              <time><CalendarDays :size="14" />{{ formatDate(item.actionTime) }}</time>
              <strong>{{ item.title }}</strong>
              <span class="event-kind" :class="item.action">
                <component :is="actionMeta[item.action].icon" :size="13" />
                {{ actionMeta[item.action].label }}
              </span>
            </li>
          </ol>
        </div>
      </section>
    </div>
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
.archive-note,
.archive-summary {
  font-size: 14px;
}
.archive-note code {
  padding: 2px 6px;
  border-radius: 6px;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 12.5px;
}
.archive-empty {
  padding: 42px 12px;
  color: var(--muted);
  text-align: center;
}
.archive-groups {
  margin-top: 26px;
}
.archive-year + .archive-year {
  margin-top: 34px;
}
.archive-year > header {
  display: flex;
  align-items: baseline;
  gap: 12px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--border);
}
.archive-year h2 {
  margin: 0;
  font: 700 clamp(21px, 3vw, 26px)/1.2 var(--font-display);
}
.archive-year header span {
  color: var(--muted);
  font-size: 13px;
}
.archive-month h3 {
  margin: 20px 0 2px;
  color: var(--accent);
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.04em;
}
.timeline {
  position: relative;
  display: grid;
  gap: 0;
  margin: 12px 0 0 7px;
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
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border-radius: 20px;
  padding: 4px 10px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 12px;
}
.event-kind.update {
  color: var(--muted);
  background: color-mix(in srgb, var(--muted) 14%, transparent);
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
