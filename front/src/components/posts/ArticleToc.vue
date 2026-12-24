<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useReadingStore } from '@/stores/reading'

const reading = useReadingStore()
const activeId = ref('')
const toc = ref<HTMLElement>()
let frame = 0
let pinnedAtBottom = ''
let wasAtBottom = false

// 每个标题归属于前面最近的上级。跳级或从二级开始的文章也保留可导航的根节点。
const parents = computed(() => {
  const stack: typeof reading.headings = []
  const result = new Map<string, string>()
  for (const heading of reading.headings) {
    while (stack.length && stack[stack.length - 1]!.level >= heading.level) stack.pop()
    const parent = stack.at(-1)
    if (parent) result.set(heading.id, parent.id)
    stack.push(heading)
  }
  return result
})
const visibleHeadings = computed(() => {
  const expanded = new Set<string>()
  for (let id = activeId.value; id; id = parents.value.get(id) ?? '') expanded.add(id)
  return reading.headings.filter(({ id }) => {
    const parent = parents.value.get(id)
    return !parent || expanded.has(parent)
  })
})

watch(
  activeId,
  () => {
    const panel = toc.value
    const link = panel?.querySelector<HTMLElement>('a.active')
    if (!panel || !link || panel.scrollHeight <= panel.clientHeight) return
    const top = link.offsetTop
    const bottom = top + link.offsetHeight
    if (top < panel.scrollTop) panel.scrollTop = top
    else if (bottom > panel.scrollTop + panel.clientHeight) panel.scrollTop = bottom - panel.clientHeight
  },
  { flush: 'post' },
)

function updateActive() {
  frame = 0
  if (!reading.headings.length) {
    activeId.value = ''
    return
  }
  const maxScroll = document.documentElement.scrollHeight - window.innerHeight
  const atBottom = maxScroll > 0 && window.scrollY >= maxScroll - 2
  if (atBottom) {
    wasAtBottom = true
    activeId.value = pinnedAtBottom || reading.headings.at(-1)?.id || ''
    return
  }
  if (wasAtBottom) pinnedAtBottom = ''
  wasAtBottom = false
  let current = ''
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

async function jumpTo(id: string, event: MouseEvent) {
  event.preventDefault()
  const element = document.getElementById(id)
  if (!element) return
  activeId.value = id
  await nextTick()
  // 短文章末尾的标题无法滚到阅读基准线时，保持用户点击的章节。
  const margin = parseFloat(getComputedStyle(element).scrollMarginTop) || 0
  const targetTop = element.getBoundingClientRect().top + window.scrollY - margin
  const maxScroll = document.documentElement.scrollHeight - window.innerHeight
  pinnedAtBottom = targetTop >= maxScroll - 2 ? id : ''
  element.scrollIntoView({
    behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
    block: 'start',
  })
  history.replaceState(history.state, '', `#${id}`)
}

function releasePinnedHeading() {
  pinnedAtBottom = ''
}

function indent(level: number) {
  return { paddingLeft: `${(level - 1) * 13}px` }
}

watch(
  () => reading.headings,
  () => {
    activeId.value = ''
    pinnedAtBottom = ''
    wasAtBottom = false
    void nextTick(scheduleUpdate)
  },
  { deep: true },
)

onMounted(() => {
  window.addEventListener('scroll', scheduleUpdate, { passive: true })
  window.addEventListener('resize', scheduleUpdate, { passive: true })
  window.addEventListener('wheel', releasePinnedHeading, { passive: true })
  window.addEventListener('touchmove', releasePinnedHeading, { passive: true })
  void nextTick(scheduleUpdate)
})

onUnmounted(() => {
  window.removeEventListener('scroll', scheduleUpdate)
  window.removeEventListener('resize', scheduleUpdate)
  window.removeEventListener('wheel', releasePinnedHeading)
  window.removeEventListener('touchmove', releasePinnedHeading)
  if (frame) window.cancelAnimationFrame(frame)
})
</script>

<template>
  <section ref="toc" class="article-toc glass-card" aria-labelledby="article-toc-title">
    <h2 id="article-toc-title">文章目录</h2>
    <p v-if="reading.title" class="toc-article-title">{{ reading.title }}</p>
    <nav v-if="reading.headings.length" aria-label="文章标题导航">
      <a
        v-for="heading in visibleHeadings"
        :key="heading.id"
        :href="`#${heading.id}`"
        :class="{ active: activeId === heading.id, [`level-${heading.level}`]: true }"
        :aria-current="activeId === heading.id ? 'location' : undefined"
        :style="indent(heading.level)"
        @click="jumpTo(heading.id, $event)"
      >
        <span />
        {{ heading.text }}
      </a>
    </nav>
    <p v-else class="toc-empty">正文还没有标题。使用 #、##、### 添加章节后，目录会显示在这里。</p>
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
</style>
