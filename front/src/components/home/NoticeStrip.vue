<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Megaphone, RotateCw } from '@lucide/vue'
import { repository } from '@/services/repository'
import type { Notice } from '@/types/blog'
import { formatDate } from '@/utils/format'

const notices = ref<Notice[]>([])
const loading = ref(true)
const failed = ref(false)
let controller: AbortController | undefined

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

onMounted(() => {
  void load()
})
onUnmounted(() => controller?.abort())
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
    <div v-else class="marquee-window">
      <div class="marquee-track">
        <div v-for="copy in 2" :key="copy" class="marquee-segment" :aria-hidden="copy === 2">
          <span
            v-for="notice in notices"
            :key="`${copy}-${notice.title}-${notice.publishedAt}`"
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
.marquee-window:hover .marquee-track,
.marquee-window:focus-within .marquee-track {
  animation-play-state: paused;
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
    transform: translateX(-50%);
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
  .marquee-track {
    animation-duration: 30s;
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
