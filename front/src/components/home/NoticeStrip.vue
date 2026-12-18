<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { ArrowUpRight, Megaphone, RotateCw, X } from '@lucide/vue'
import ArticleBody from '@/components/posts/ArticleBody.vue'
import { repository } from '@/services/repository'
import type { Notice } from '@/types/blog'
import { formatDate } from '@/utils/format'
import { plainNoticeText } from '@/utils/notice'

/** 每条公告按固定速度单独走完整个窗口 下一条在动画结束后才入场 */
const speed = 90
const minStepDuration = 5
const notices = ref<Notice[]>([])
const loading = ref(true)
const failed = ref(false)
const activeIndex = ref(0)
const cycle = ref(0)
const marqueeWindow = ref<HTMLElement>()
const activeItem = ref<HTMLElement>()
const windowWidth = ref(0)
const itemWidth = ref(0)
const detailOpen = ref(false)
const detailLoading = ref(false)
const detailFailed = ref(false)
const detailNotices = ref<Notice[]>([])
const detailsTrigger = ref<HTMLButtonElement>()
const detailsClose = ref<HTMLButtonElement>()
let controller: AbortController | undefined
let detailController: AbortController | undefined
let observer: ResizeObserver | undefined
let observedHost: HTMLElement | null = null
let observedItem: HTMLElement | null = null
let previousBodyOverflow = ''
let bodyLocked = false

const activeNotice = computed(() => notices.value[activeIndex.value] ?? notices.value[0] ?? null)
const activeMessage = computed(() => (activeNotice.value ? plainNoticeText(activeNotice.value.message) : ''))
const flowKey = computed(() => `${activeIndex.value}-${cycle.value}`)
const marqueeReady = computed(() => windowWidth.value > 0 && itemWidth.value > 0)
const trackStyle = computed(() => ({
  '--notice-window-width': `${windowWidth.value}px`,
  '--notice-duration': `${Math.max((windowWidth.value + itemWidth.value) / speed, minStepDuration)}s`,
}))

function observeMarquee() {
  const host = marqueeWindow.value
  const item = activeItem.value ?? null
  if (!observer || !host || (observedHost === host && observedItem === item)) return
  observer.disconnect()
  observer.observe(host)
  if (item) observer.observe(item)
  observedHost = host
  observedItem = item
}

function measure() {
  const host = marqueeWindow.value
  if (!host) return
  const nextWindowWidth = Math.round(host.getBoundingClientRect().width)
  if (nextWindowWidth) windowWidth.value = nextWindowWidth
  const item = activeItem.value
  if (item) {
    const nextItemWidth = Math.round(item.getBoundingClientRect().width)
    if (nextItemWidth) itemWidth.value = nextItemWidth
  }
  observeMarquee()
}

async function load() {
  controller?.abort()
  const request = new AbortController()
  controller = request
  loading.value = true
  failed.value = false
  try {
    const results = await repository.getNotices(request.signal)
    if (!request.signal.aborted) {
      notices.value = results
      activeIndex.value = 0
      cycle.value = 0
      itemWidth.value = 0
    }
  } catch {
    if (!request.signal.aborted) failed.value = true
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}

function advanceNotice(event: AnimationEvent) {
  if (event.target !== event.currentTarget || !notices.value.length) return
  activeIndex.value = (activeIndex.value + 1) % notices.value.length
  cycle.value += 1
  itemWidth.value = 0
}

async function loadDetails() {
  detailController?.abort()
  const request = new AbortController()
  detailController = request
  detailLoading.value = true
  detailFailed.value = false
  try {
    const results = await repository.getNotices(request.signal)
    if (!request.signal.aborted) detailNotices.value = results
  } catch {
    if (!request.signal.aborted) detailFailed.value = true
  } finally {
    if (detailController === request) detailLoading.value = false
  }
}

async function openDetails() {
  if (detailOpen.value) return
  if (!bodyLocked) {
    previousBodyOverflow = document.body.style.overflow
    bodyLocked = true
    document.body.style.overflow = 'hidden'
  }
  detailOpen.value = true
  // 每次打开都重新调用 GetNotice，展示接口当前返回的近七天公告
  void loadDetails()
  await nextTick()
  detailsClose.value?.focus()
}

function closeDetails() {
  if (!detailOpen.value) return
  detailController?.abort()
  detailController = undefined
  detailLoading.value = false
  detailOpen.value = false
  document.body.style.overflow = previousBodyOverflow
  bodyLocked = false
  void nextTick(() => detailsTrigger.value?.focus())
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && detailOpen.value) closeDetails()
}

watch([notices, activeIndex, cycle, loading], async () => {
  await nextTick()
  measure()
})

onMounted(() => {
  void load()
  if ('ResizeObserver' in window) observer = new ResizeObserver(() => measure())
  window.addEventListener('resize', measure)
  window.addEventListener('keydown', onKeydown)
  void nextTick(measure)
})

onUnmounted(() => {
  controller?.abort()
  detailController?.abort()
  if (bodyLocked) document.body.style.overflow = previousBodyOverflow
  observer?.disconnect()
  window.removeEventListener('resize', measure)
  window.removeEventListener('keydown', onKeydown)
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
      <div
        :key="flowKey"
        class="notice-flow-track"
        :class="{ ready: marqueeReady }"
        :style="trackStyle"
        @animationend="advanceNotice"
      >
        <span v-if="activeNotice" ref="activeItem" class="notice-item">
          <strong>{{ activeNotice.title }}</strong>
          <span>{{ activeMessage }}</span>
          <small>
            {{ activeNotice.publisher || '站点维护者' }} · {{ formatDate(activeNotice.publishedAt) }}
          </small>
        </span>
      </div>
    </div>
    <div v-if="!loading && !failed && notices.length" class="reduced-notice-list">
      <span v-for="notice in notices" :key="notice.title + '-' + notice.publishedAt" class="notice-item">
        <strong>{{ notice.title }}</strong>
        <span>{{ plainNoticeText(notice.message) }}</span>
        <small>{{ notice.publisher || '站点维护者' }} · {{ formatDate(notice.publishedAt) }}</small>
      </span>
    </div>
    <button ref="detailsTrigger" type="button" class="notice-details-trigger" @click="openDetails">
      查看详情
      <ArrowUpRight :size="14" aria-hidden="true" />
    </button>
  </section>

  <Teleport to="body">
    <div v-if="detailOpen" class="notice-modal-backdrop" @click="closeDetails">
      <section
        class="notice-detail-dialog glass-card"
        role="dialog"
        aria-modal="true"
        aria-labelledby="notice-detail-title"
        @click.stop
      >
        <header class="notice-dialog-head">
          <div>
            <span class="notice-dialog-eyebrow"><Megaphone :size="14" aria-hidden="true" />小站公告</span>
            <h2 id="notice-detail-title">近七天公告</h2>
          </div>
          <button
            ref="detailsClose"
            type="button"
            class="notice-dialog-close"
            aria-label="关闭公告详情"
            @click="closeDetails"
          >
            <X :size="18" aria-hidden="true" />
          </button>
        </header>
        <div class="notice-dialog-body">
          <div v-if="detailLoading" class="notice-dialog-state" role="status">正在加载近七天公告…</div>
          <div v-else-if="detailFailed" class="notice-dialog-state" role="alert">
            <span>公告暂时无法加载</span>
            <button type="button" @click="loadDetails"><RotateCw :size="13" />重新加载</button>
          </div>
          <div v-else-if="!detailNotices.length" class="notice-dialog-state">
            近七天暂无公告，愿你阅读愉快。
          </div>
          <div v-else class="notice-detail-list">
            <article
              v-for="notice in detailNotices"
              :key="notice.title + '-' + notice.publishedAt"
              class="notice-detail-card"
            >
              <header>
                <h3>{{ notice.title }}</h3>
                <p>{{ notice.publisher || '站点维护者' }} · {{ formatDate(notice.publishedAt) }}</p>
              </header>
              <div class="notice-detail-content">
                <ArticleBody :content="notice.message" :breaks="true" />
              </div>
            </article>
          </div>
        </div>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
.notice-marquee {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  grid-template-areas: 'heading window action';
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
  grid-area: heading;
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
  grid-area: window;
  min-width: 0;
  min-height: 25px;
  overflow: hidden;
  mask-image: linear-gradient(90deg, transparent, #000 3%, #000 97%, transparent);
}
.notice-flow-track {
  display: inline-flex;
  visibility: hidden;
  width: max-content;
  white-space: nowrap;
  will-change: transform;
}
.notice-flow-track.ready {
  visibility: visible;
  animation: notice-flow var(--notice-duration, 5s) linear forwards;
}
.marquee-window:hover .notice-flow-track.ready {
  animation-play-state: paused;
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
.notice-item small {
  color: var(--muted);
  font-size: 12px;
}
.notice-state {
  grid-area: window;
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
.notice-details-trigger {
  grid-area: action;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  min-height: 34px;
  padding: 7px 11px;
  border: 1px solid color-mix(in srgb, var(--accent) 24%, var(--border));
  border-radius: 999px;
  color: var(--accent);
  background: color-mix(in srgb, var(--accent-soft) 76%, var(--surface-solid));
  font-size: 13px;
  font-weight: 650;
  white-space: nowrap;
  transition:
    transform 0.18s ease,
    border-color 0.18s ease,
    background 0.18s ease;
}
.notice-details-trigger:hover {
  transform: translateY(-1px);
  border-color: color-mix(in srgb, var(--accent) 46%, var(--border));
  background: color-mix(in srgb, var(--accent-soft) 90%, var(--surface-solid));
}
.reduced-notice-list {
  display: none;
  grid-area: window;
}
.notice-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 95;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgb(7 16 30 / 24%);
  backdrop-filter: blur(2px);
  -webkit-backdrop-filter: blur(2px);
}
.notice-detail-dialog {
  display: flex;
  flex-direction: column;
  width: min(680px, calc(100vw - 32px));
  max-height: min(70svh, 680px);
  overflow: hidden;
  border-radius: 20px;
  background: color-mix(in srgb, var(--surface-solid) 94%, transparent);
  box-shadow: 0 22px 64px rgb(9 24 48 / 24%);
}
.notice-dialog-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 18px 20px 14px;
  border-bottom: 1px solid var(--border);
}
.notice-dialog-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--accent);
  font-size: 12px;
  font-weight: 650;
  letter-spacing: 0.08em;
}
.notice-dialog-head h2 {
  margin: 4px 0 0;
  color: var(--ink);
  font: 700 21px/1.4 var(--font-display);
}
.notice-dialog-close {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border: 1px solid var(--border);
  border-radius: 50%;
  color: var(--muted);
  background: color-mix(in srgb, var(--surface-solid) 82%, transparent);
}
.notice-dialog-close:hover {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 36%, var(--border));
  background: var(--accent-soft);
}
.notice-dialog-body {
  min-height: 0;
  padding: 16px 20px 20px;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.notice-dialog-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 132px;
  color: var(--muted);
  font-size: 14px;
  text-align: center;
}
.notice-dialog-state button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 7px 11px;
  border-radius: 9px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 13px;
}
.notice-detail-card {
  padding: 16px 18px;
  border: 1px solid var(--border);
  border-radius: 15px;
  background: color-mix(in srgb, var(--surface-solid) 76%, transparent);
}
.notice-detail-card + .notice-detail-card {
  margin-top: 12px;
}
.notice-detail-card > header {
  display: grid;
  gap: 4px;
}
.notice-detail-card h3 {
  margin: 0;
  color: var(--ink);
  font: 700 17px/1.55 var(--font-display);
}
.notice-detail-card header p {
  margin: 0;
  color: var(--muted);
  font-size: 12px;
}
.notice-detail-content {
  margin-top: 11px;
  padding-top: 11px;
  border-top: 1px dashed var(--border);
}
.notice-detail-content :deep(.article-prose) {
  font-size: 14px;
  line-height: 1.85;
}
.notice-detail-content :deep(.article-prose > :first-child) {
  margin-top: 0;
}
.notice-detail-content :deep(.article-prose > :last-child) {
  margin-bottom: 0;
}
.notice-detail-content :deep(.article-prose p) {
  margin: 0.7em 0;
}
.notice-detail-content :deep(.article-prose ul) {
  margin: 0.7em 0;
}
@keyframes notice-flow {
  from {
    transform: translateX(var(--notice-window-width, 100vw));
  }
  to {
    transform: translateX(-100%);
  }
}
@media (max-width: 639px) {
  .notice-marquee {
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-areas:
      'heading action'
      'window window';
    gap: 9px 10px;
    padding: 13px 13px 13px 17px;
  }
  .notice-heading {
    padding-right: 0;
    border-right: 0;
  }
  .notice-details-trigger {
    min-height: 32px;
    padding: 6px 10px;
  }
  .notice-modal-backdrop {
    padding: 12px;
  }
  .notice-detail-dialog {
    width: calc(100vw - 24px);
    max-height: 78svh;
    border-radius: 17px;
  }
  .notice-dialog-head {
    padding: 15px 16px 12px;
  }
  .notice-dialog-body {
    padding: 13px 14px 16px;
  }
  .notice-detail-card {
    padding: 14px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .marquee-window {
    display: none;
  }
  .reduced-notice-list {
    display: grid;
    gap: 7px;
  }
  .notice-flow-track,
  .notice-flow-track.ready {
    animation: none;
  }
  .notice-item {
    white-space: normal;
    align-items: flex-start;
    flex-wrap: wrap;
    row-gap: 2px;
  }
}
</style>
