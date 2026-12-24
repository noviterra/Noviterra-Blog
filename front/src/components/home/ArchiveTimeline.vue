<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { History } from '@lucide/vue'
import { repository } from '@/services/repository'
import { errorMessage } from '@/services/http'
import type { ArticleArchiveItem } from '@/types/blog'
import { formatDate } from '@/utils/format'

const items = ref<ArticleArchiveItem[]>([])
const loading = ref(true)
const error = ref('')
const controller = new AbortController()
const scrollArea = ref<HTMLElement>()
const scrollLeft = ref(0)
const maxScroll = ref(0)
const thumbWidth = ref('100%')
let observer: ResizeObserver | undefined

function syncScroll() {
  const area = scrollArea.value
  if (!area) return
  maxScroll.value = Math.max(0, area.scrollWidth - area.clientWidth)
  scrollLeft.value = area.scrollLeft
  thumbWidth.value = Math.max(8, (area.clientWidth / area.scrollWidth) * 100) + '%'
}

function dragScrollbar(event: Event) {
  if (scrollArea.value) scrollArea.value.scrollLeft = Number((event.target as HTMLInputElement).value)
}

watch(
  scrollArea,
  (area) => {
    observer?.disconnect()
    if (!area) return
    syncScroll()
    observer = new ResizeObserver(syncScroll)
    observer.observe(area)
    if (area.firstElementChild) observer.observe(area.firstElementChild)
  },
  { flush: 'post' },
)

const clock = new Intl.DateTimeFormat('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })

async function load() {
  loading.value = true
  error.value = ''
  try {
    const events = await repository.getArchive(controller.signal)
    items.value = events
      .filter(({ actionTime }) => actionTime > 0 && Number.isFinite(new Date(actionTime).getTime()))
      .sort((a, b) => a.actionTime - b.actionTime)
  } catch (cause) {
    if (!controller.signal.aborted) error.value = errorMessage(cause)
  } finally {
    loading.value = false
  }
}

function scrollTimeline(event: WheelEvent) {
  if (event.ctrlKey || event.shiftKey || Math.abs(event.deltaX) >= Math.abs(event.deltaY)) return
  const track = event.currentTarget as HTMLElement
  const max = track.scrollWidth - track.clientWidth
  if (event.deltaY > 0 ? track.scrollLeft >= max - 1 : track.scrollLeft <= 0) return
  const unit = event.deltaMode === 1 ? 32 : event.deltaMode === 2 ? track.clientWidth : 1
  event.preventDefault()
  track.scrollLeft += event.deltaY * unit
}

onMounted(load)
onUnmounted(() => {
  controller.abort()
  observer?.disconnect()
})
</script>

<template>
  <section id="archive" class="archive glass-card" aria-labelledby="archive-title" :aria-busy="loading">
    <header>
      <h2 id="archive-title"><History :size="20" aria-hidden="true" />文章归档</h2>
      <span v-if="items.length">共 {{ items.length }} 条动态</span>
    </header>
    <div v-if="loading" class="status" role="status">正在整理时间线…</div>
    <div v-else-if="error" class="status" role="alert">
      <span>归档暂时无法加载，{{ error }}</span>
      <button class="soft-button" type="button" @click="load">重新加载</button>
    </div>
    <div v-else-if="!items.length" class="status">暂时没有归档记录。</div>
    <div v-else class="timeline-area">
      <div
        ref="scrollArea"
        class="archive-scroll"
        role="region"
        aria-label="文章归档时间轴"
        tabindex="0"
        @wheel="scrollTimeline"
        @scroll="syncScroll"
      >
        <ol>
          <li v-for="(item, index) in items" :key="index" :class="item.action">
            <strong :title="item.title" tabindex="0">{{ item.title }}</strong>
            <span class="dot" aria-hidden="true"></span>
            <time :datetime="new Date(item.actionTime).toISOString()">
              {{ formatDate(item.actionTime) }} {{ clock.format(item.actionTime) }}
            </time>
            <span class="action">{{ item.action === 'publish' ? '发布' : '更新' }}</span>
          </li>
        </ol>
      </div>
      <input
        v-if="maxScroll > 0"
        class="archive-scrollbar"
        aria-label="拖动查看归档"
        type="range"
        min="0"
        :max="maxScroll"
        step="1"
        :value="scrollLeft"
        :style="{ '--thumb-width': thumbWidth }"
        @input="dragScrollbar"
      />
    </div>
  </section>
</template>

<style scoped>
.archive {
  min-width: 0;
  scroll-margin-top: calc(var(--site-header-height) + 16px);
  padding: 18px clamp(14px, 2vw, 24px) 14px;
}
header,
h2 {
  display: flex;
  align-items: center;
  gap: 9px;
}
header {
  justify-content: space-between;
  height: 36px;
  font-size: 13px;
  color: var(--muted);
}
h2 {
  margin: 0;
  font: 700 22px/1.4 var(--font-display);
  color: var(--ink);
}
h2 svg {
  color: var(--accent);
}
.status,
.timeline-area {
  height: 224px;
}
.status {
  display: grid;
  justify-items: center;
  align-content: center;
  gap: 12px;
  color: var(--muted);
  font-size: 14px;
  overflow: auto;
}
.timeline-area {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.archive-scroll {
  flex: 1;
  min-height: 0;
  overflow: auto hidden;
  scrollbar-width: none;
}
.archive-scroll::-webkit-scrollbar {
  display: none;
}
.archive-scrollbar {
  appearance: none;
  width: 100%;
  height: 14px;
  margin: 5px 0 0;
  border: 0;
  border-radius: 99px;
  background: var(--accent-soft);
  cursor: grab;
}
.archive-scrollbar:active {
  cursor: grabbing;
}
.archive-scrollbar::-webkit-slider-thumb {
  appearance: none;
  width: var(--thumb-width);
  height: 14px;
  background: color-mix(in srgb, var(--accent) 56%, var(--surface-solid));
  border: 2px solid var(--accent-soft);
  border-radius: 99px;
}
.archive-scrollbar::-moz-range-thumb {
  width: var(--thumb-width);
  height: 10px;
  background: color-mix(in srgb, var(--accent) 56%, var(--surface-solid));
  border: 2px solid var(--accent-soft);
  border-radius: 99px;
}
ol {
  --axis: 124px;
  position: relative;
  display: flex;
  justify-content: flex-start;
  width: max-content;
  min-width: 100%;
  margin: 0;
  padding: 0 90px 0 8px;
  list-style: none;
}
ol::before {
  content: '';
  position: absolute;
  inset: calc(var(--axis) - 1px) 0 auto;
  height: 2px;
  background: linear-gradient(to right, transparent, var(--accent) 6%, var(--secondary) 94%, transparent);
  opacity: 0.6;
}
li {
  --marker: var(--accent);
  position: relative;
  flex: 0 0 156px;
  display: grid;
  justify-items: center;
  gap: 6px;
  padding-top: calc(var(--axis) + 16px);
}
.update {
  --marker: var(--secondary);
}
strong {
  position: absolute;
  left: 50%;
  top: calc(var(--axis) - 24px);
  transform-origin: left center;
  transform: rotate(-32deg);
  max-width: 178px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
  line-height: 22px;
}
.dot {
  position: absolute;
  top: var(--axis);
  transform: translateY(-50%);
  width: 14px;
  height: 14px;
  border: 3px solid var(--surface-solid);
  border-radius: 50%;
  background: var(--marker);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--marker) 22%, transparent);
}
li:hover strong,
li:focus-within strong {
  color: var(--accent);
}
time {
  color: var(--subtle);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.action {
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--accent);
  padding: 3px 12px;
  font-size: 12px;
}
.update .action {
  background: var(--secondary-soft);
  color: color-mix(in srgb, var(--secondary) 48%, var(--ink));
}
</style>
