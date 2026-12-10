<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { ListTree } from '@lucide/vue'
import { useReadingStore } from '@/stores/reading'

const reading = useReadingStore()
const activeId = ref('')
let frame = 0

function updateActive() {
  frame = 0
  if (!reading.headings.length) {
    activeId.value = ''
    return
  }
  let current = reading.headings[0]?.id ?? ''
  for (const heading of reading.headings) {
    const element = document.getElementById(heading.id)
    if (!element) continue
    if (element.getBoundingClientRect().top <= 125) current = heading.id
    else break
  }
  activeId.value = current
}

function scheduleUpdate() {
  if (frame) return
  frame = window.requestAnimationFrame(updateActive)
}

function jumpTo(id: string, event: MouseEvent) {
  event.preventDefault()
  const element = document.getElementById(id)
  if (!element) return
  activeId.value = id
  element.scrollIntoView({
    behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
    block: 'start',
  })
  history.replaceState(null, '', `#${id}`)
}

function indent(level: number) {
  return { paddingLeft: `${(level - 1) * 13}px` }
}

watch(
  () => reading.headings,
  () => {
    void nextTick(scheduleUpdate)
  },
  { deep: true },
)

onMounted(() => {
  window.addEventListener('scroll', scheduleUpdate, { passive: true })
  window.addEventListener('resize', scheduleUpdate, { passive: true })
  void nextTick(scheduleUpdate)
})

onUnmounted(() => {
  window.removeEventListener('scroll', scheduleUpdate)
  window.removeEventListener('resize', scheduleUpdate)
  if (frame) window.cancelAnimationFrame(frame)
})
</script>

<template>
  <section class="article-toc glass-card" aria-labelledby="article-toc-title">
    <span class="eyebrow"><ListTree :size="14" /> CONTENTS</span>
    <h2 id="article-toc-title">文章目录</h2>
    <p v-if="reading.title" class="toc-article-title">{{ reading.title }}</p>
    <nav v-if="reading.headings.length" aria-label="文章标题导航">
      <a
        v-for="heading in reading.headings"
        :key="heading.id"
        :href="`#${heading.id}`"
        :class="{ active: activeId === heading.id, [`level-${heading.level}`]: true }"
        :style="indent(heading.level)"
        @click="jumpTo(heading.id, $event)"
      >
        <span />
        {{ heading.text }}
      </a>
    </nav>
    <p v-else class="toc-empty">正文还没有标题。使用 #、##、### 添加章节后，目录会显示在这里。</p>
    <div class="toc-hint">
      <span>点击标题</span>
      <span>平滑跳转到对应章节</span>
    </div>
  </section>
</template>

<style scoped>
.article-toc {
  position: sticky;
  top: calc(var(--site-header-height) + 22px);
  max-height: calc(100svh - var(--site-header-height) - 44px);
  padding: 20px 17px;
  overflow-y: auto;
}
.eyebrow {
  display: flex;
  align-items: center;
  gap: 6px;
}
h2 {
  margin: 5px 0 4px;
  font: 700 20px/1.35 var(--font-display);
}
.toc-article-title {
  margin: 0 0 15px;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.6;
}
nav {
  display: grid;
  gap: 3px;
}
nav a {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 7px;
  padding: 7px 8px;
  border-radius: 8px;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.55;
  transition:
    color 0.2s,
    background 0.2s;
}
nav a > span {
  flex: 0 0 auto;
  width: 4px;
  height: 4px;
  margin-top: 7px;
  border-radius: 50%;
  background: var(--border);
}
nav a.level-1 {
  color: var(--subtle);
  font-weight: 650;
}
nav a:hover {
  color: var(--accent);
  background: color-mix(in srgb, var(--accent-soft) 68%, transparent);
}
nav a.active {
  color: var(--accent);
  background: var(--accent-soft);
}
nav a.active > span {
  background: var(--accent);
  box-shadow: 0 0 9px color-mix(in srgb, var(--accent) 55%, transparent);
}
.toc-empty {
  margin: 16px 0 0;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.8;
}
.toc-hint {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  margin-top: 17px;
  padding-top: 12px;
  border-top: 1px dashed var(--border);
  color: var(--muted);
  font-size: 10px;
}
</style>
