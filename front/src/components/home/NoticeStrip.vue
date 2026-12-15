<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { Megaphone, RotateCw } from '@lucide/vue'
import { repository } from '@/services/repository'
import type { Notice } from '@/types/blog'
import { formatDate } from '@/utils/format'

/** 跑马灯按固定速度（像素/秒）滚动，时长随内容宽度换算，公告才会连绵不断而不是成对闪现 */
const speed = 90
const notices = ref<Notice[]>([])
const loading = ref(true)
const failed = ref(false)
const marqueeWindow = ref<HTMLElement>()
const segmentWidth = ref(0)
const copies = ref(2)
let controller: AbortController | undefined
let observer: ResizeObserver | undefined

const trackStyle = computed(() => ({
  '--segment-width': segmentWidth.value + 'px',
  animationDuration: Math.max(segmentWidth.value / speed, 5) + 's',
}))

function measure() {
  const host = marqueeWindow.value
  if (!host) return
  const segment = host.querySelector<HTMLElement>('.marquee-segment')
  if (!segment) return
  const width = Math.round(segment.getBoundingClientRect().width)
  if (!width) return
  segmentWidth.value = width
  // 轨道每循环一次只前进一段的宽度，因此副本必须铺满窗口再加一段
  const visible = host.getBoundingClientRect().width
  copies.value = Math.min(Math.max(Math.ceil(visible / width) + 1, 2), 12)
  if (observer) {
    observer.observe(host)
    observer.observe(segment)
  }
}

async function load() {
  controller?.abort()
  const request = new AbortController()
  controller = request
  loading.value = true
  failed.value = false
  try {
    const results = await repository.getNotices(request.signal)
    if (!request.signal.aborted) notices.value = results
  } catch {
    if (!request.signal.aborted) failed.value = true
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}

watch([notices, loading], () => void nextTick(measure))

onMounted(() => {
  void load()
  if ('ResizeObserver' in window) observer = new ResizeObserver(() => measure())
  window.addEventListener('resize', measure)
  void nextTick(measure)
})
onUnmounted(() => {
  controller?.abort()
  observer?.disconnect()
  window.removeEventListener('resize', measure)
})
</script>

<template>
  <section class="notice-marquee glass-card" aria-labelledby="notice-marquee-title">
    <div class="notice-heading">
      <Megaphone :size="16" aria-hidden="true" />
      <strong id="notice-marquee-title">小站公告</strong>
    </div>
    <div v-if="loading" class="notice-state">正在接收小站的消息…</div>
    <div v-else-if="failed" class="notice-state">
      公告暂时无法加载
      <button type="button" aria-label="重试加载公告" @click="load"><RotateCw :size="13" /></button>
    </div>
    <div v-else-if="!notices.length" class="notice-state">小站暂无新公告，愿你阅读愉快。</div>
    <div v-else ref="marqueeWindow" class="marquee-window">
      <div class="marquee-track" :style="trackStyle">
        <div v-for="copy in copies" :key="copy" class="marquee-segment" :aria-hidden="copy > 1">
          <span
            v-for="notice in notices"
            :key="copy + '-' + notice.title + '-' + notice.publishedAt"
            class="notice-item"
          >
            <strong>{{ notice.title }}</strong>
            <span>{{ notice.message }}</span>
            <small>{{ notice.publisher || '站点维护者' }} · {{ formatDate(notice.publishedAt) }}</small>
          </span>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.notice-marquee {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: center;
  gap: 13px;
  overflow: hidden;
  position: relative;
  padding: 13px 17px 13px 21px;
  border-color: color-mix(in srgb, var(--accent) 15%, var(--border));
  background:
    linear-gradient(90deg, color-mix(in srgb, var(--accent-soft) 72%, transparent), transparent 36%),
    var(--surface);
}
.notice-marquee::before {
  content: '';
  position: absolute;
  top: 11px;
  bottom: 11px;
  left: 0;
  width: 3px;
  border-radius: 0 3px 3px 0;
  background: var(--accent);
  opacity: 0.45;
}
.notice-heading {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding-right: 13px;
  border-right: 1px solid var(--field-border);
  color: var(--accent);
  white-space: nowrap;
  font-size: 14px;
}
.marquee-window {
  min-width: 0;
  overflow: hidden;
  mask-image: linear-gradient(90deg, transparent, #000 3%, #000 97%, transparent);
}
.marquee-track {
  display: flex;
  width: max-content;
  animation: notice-flow 36s linear infinite;
}
.marquee-segment {
  display: flex;
  flex-shrink: 0;
  gap: 42px;
  padding-right: 42px;
}
.notice-item {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--muted);
  font-size: 14px;
  white-space: nowrap;
}
.notice-item strong {
  color: var(--accent);
  font-weight: 700;
}
.notice-item > span {
  max-width: 520px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.notice-item small {
  color: var(--muted);
  font-size: 12px;
}
.notice-state {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--muted);
  font-size: 13px;
}
.notice-state button {
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  border-radius: 8px;
  color: var(--accent);
  background: var(--accent-soft);
}
@keyframes notice-flow {
  to {
    transform: translateX(calc(-1 * var(--segment-width, 0px)));
  }
}
@media (max-width: 639px) {
  .notice-marquee {
    grid-template-columns: minmax(0, 1fr);
    gap: 8px;
    padding: 13px 13px 13px 17px;
  }
  .notice-heading {
    padding-right: 0;
    border-right: 0;
  }
  .notice-item > span {
    max-width: 240px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .marquee-window {
    overflow: visible;
    mask-image: none;
  }
  .marquee-track {
    display: block;
    width: auto;
    animation: none;
  }
  .marquee-segment {
    display: grid;
    gap: 7px;
    padding: 0;
  }
  .marquee-segment + .marquee-segment {
    display: none;
  }
  .notice-item {
    white-space: normal;
  }
}
</style>
