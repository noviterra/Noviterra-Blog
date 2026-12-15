<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Flag, Home, Ship } from '@lucide/vue'

const route = useRoute()
const router = useRouter()

/** 只接受 http/https 的绝对地址，避免查询参数被用来跳 javascript: 等危险协议 */
function safeTarget(raw: unknown) {
  if (typeof raw !== 'string') return ''
  try {
    const url = new URL(raw)
    return url.protocol === 'http:' || url.protocol === 'https:' ? url.href : ''
  } catch {
    return ''
  }
}

const target = computed(() => safeTarget(route.query.to))
const host = computed(() => {
  if (!target.value) return ''
  try {
    return new URL(target.value).host
  } catch {
    return ''
  }
})
const friendName = computed(() =>
  typeof route.query.name === 'string' && route.query.name.trim() ? route.query.name.trim() : '邻家的小岛',
)
const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
const holdMs = reducedMotion ? 1200 : 2600
const lines = [
  '就要出发，正在铺开那条只属于今天的小道…',
  '风把帆吹满了，海浪也替你把路让开…',
  '闻见那座岛的味道了，再等一小会儿…',
]

const progress = ref(0)
const boatLeft = computed(() => (6 + progress.value * 88).toFixed(2) + '%')
const percent = computed(() => Math.round(progress.value * 100))
const caption = computed(() => {
  if (progress.value >= 1) return '到了，' + friendName.value + '，祝你玩得开心。'
  return lines[Math.min(Math.floor(progress.value * lines.length), lines.length - 1)]
})

let frame = 0
let timer: ReturnType<typeof setTimeout> | undefined
let started = 0

function depart() {
  if (target.value) window.location.replace(target.value)
}

function tick(now: number) {
  if (!started) started = now
  progress.value = Math.min((now - started) / holdMs, 1)
  if (progress.value < 1) frame = requestAnimationFrame(tick)
  else depart()
}

function goBack() {
  router.replace('/explore/friends')
}

onMounted(() => {
  if (!target.value) return
  if (reducedMotion) timer = setTimeout(depart, holdMs)
  else frame = requestAnimationFrame(tick)
})
onBeforeUnmount(() => {
  cancelAnimationFrame(frame)
  clearTimeout(timer)
})
</script>

<template>
  <section class="jump-stage">
    <div class="jump-card glass-card">
      <h1>即将进入一个新的小道</h1>

      <div class="jump-scene" aria-hidden="true">
        <span class="isle"><Home :size="15" /></span>
        <div class="sea">
          <span class="sea-line" />
          <span class="wave wave-a" />
          <span class="wave wave-b" />
          <span class="boat" :style="{ left: boatLeft }"><Ship :size="18" /></span>
        </div>
        <span class="isle isle-goal"><Flag :size="15" /></span>
      </div>

      <p class="jump-caption" aria-live="polite">
        {{ target ? caption : '没有读到有效的地址，这条小道暂时走不通。' }}
      </p>

      <template v-if="target">
        <div
          class="jump-progress"
          role="progressbar"
          :aria-valuenow="percent"
          aria-valuemin="0"
          aria-valuemax="100"
        >
          <span class="jump-progress-fill" :style="{ width: percent + '%' }" />
        </div>
        <p class="jump-destination">
          目的地：<strong>{{ friendName }}</strong
          ><span>{{ host }}</span>
        </p>
      </template>

      <div class="jump-actions">
        <button v-if="target" class="soft-button" type="button" @click="depart">立刻过去</button>
        <button class="quiet-button" type="button" @click="goBack"><ArrowLeft :size="15" /> 返回友链</button>
      </div>
    </div>
  </section>
</template>

<style scoped>
.jump-stage {
  display: grid;
  place-items: center;
  min-height: 100svh;
  padding: clamp(18px, 4vw, 46px);
}
.jump-card {
  width: min(560px, 100%);
  padding: clamp(24px, 4vw, 40px);
  text-align: center;
  background: color-mix(in srgb, var(--surface-solid) 90%, transparent);
}
h1 {
  margin: 12px 0 0;
  font: 760 clamp(24px, 4vw, 34px)/1.35 var(--font-display);
}
.jump-scene {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 26px 2px 18px;
}
.isle {
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  width: 34px;
  height: 34px;
  border-radius: 12px;
  color: var(--accent);
  background: var(--accent-soft);
  border: 1px solid var(--border);
}
.isle-goal {
  color: var(--secondary);
  background: color-mix(in srgb, var(--secondary) 16%, transparent);
}
.sea {
  position: relative;
  flex: 1 1 auto;
  min-width: 0;
  height: 58px;
  border-radius: 18px;
  overflow: hidden;
  background:
    radial-gradient(
      circle at 18% 120%,
      color-mix(in srgb, var(--secondary) 22%, transparent),
      transparent 46%
    ),
    linear-gradient(180deg, color-mix(in srgb, var(--accent-soft) 70%, transparent), transparent 70%),
    color-mix(in srgb, var(--secondary) 8%, var(--surface-solid));
  border: 1px solid var(--border);
}
.sea-line {
  position: absolute;
  left: 10px;
  right: 10px;
  top: 50%;
  border-top: 2px dashed color-mix(in srgb, var(--accent) 34%, transparent);
}
.boat {
  position: absolute;
  top: 50%;
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  transform: translate(-50%, -50%);
  border-radius: 50%;
  color: #fff;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
  box-shadow: 0 8px 22px color-mix(in srgb, var(--accent) 32%, transparent);
  animation: bob 1.9s ease-in-out infinite;
  transition: left 0.12s linear;
}
.wave {
  position: absolute;
  width: 46px;
  height: 10px;
  border-radius: 50%;
  border-top: 2px solid color-mix(in srgb, var(--secondary) 46%, transparent);
  animation: drift 4.6s linear infinite;
}
.wave-a {
  top: 16px;
  left: -46px;
}
.wave-b {
  bottom: 12px;
  left: -46px;
  animation-delay: -2.3s;
}
.jump-caption {
  min-height: 27px;
  margin: 10px 0 0;
  color: var(--muted);
  font-size: 15px;
  line-height: 1.8;
}
.jump-progress {
  height: 6px;
  margin: 20px auto 12px;
  border-radius: 999px;
  overflow: hidden;
  background: color-mix(in srgb, var(--accent) 14%, var(--border));
}
.jump-progress-fill {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, var(--accent), var(--secondary));
  transition: width 0.12s linear;
}
.jump-destination {
  display: flex;
  justify-content: center;
  align-items: baseline;
  gap: 8px;
  flex-wrap: wrap;
  margin: 0;
  color: var(--muted);
  font-size: 13px;
  overflow-wrap: anywhere;
}
.jump-destination strong {
  color: var(--ink);
}
.jump-actions {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 22px;
}
.quiet-button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 10px 15px;
  border: 1px solid var(--border);
  border-radius: 11px;
  color: var(--muted);
  background: none;
  font-size: 14px;
}
.quiet-button:hover {
  color: var(--accent);
  background: var(--accent-soft);
}
@keyframes bob {
  50% {
    transform: translate(-50%, -58%) rotate(-4deg);
  }
}
@keyframes drift {
  to {
    transform: translateX(260px);
  }
}
@media (prefers-reduced-motion: reduce) {
  .boat,
  .wave {
    animation: none;
  }
}
</style>
