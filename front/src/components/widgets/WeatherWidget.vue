<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  Cloud,
  CloudFog,
  CloudLightning,
  CloudMoon,
  CloudRain,
  CloudSnow,
  CloudSun,
  MapPin,
  Moon,
  Sun,
  Wind,
} from '@lucide/vue'
import { site } from '@/config/site'
import { useAuthStore } from '@/stores/auth'
import { userLocation } from '@/utils/user'

const auth = useAuthStore()
const demo = site.dataSource === 'demo'
const sample = ['多云', '晴', '小雨'].map((dayweather, index) => ({
  date: String(index),
  dayweather,
  nightweather: '多云',
  daytemp: String(24 - index),
  nighttemp: String(16 - index),
  daywind: '东南',
  daypower: '1-3',
}))
const location = computed(() => (demo ? '浙江省 · 杭州市' : userLocation(auth.user)))
const days = computed(() => (demo ? sample : auth.isAuthenticated ? (auth.user?.weathers ?? []) : []))
const labels = ['明天', '后天']

function weatherIcon(weather: string, night = false) {
  if (/雷/.test(weather)) return CloudLightning
  if (/雪|冰雹/.test(weather)) return CloudSnow
  if (/雨/.test(weather)) return CloudRain
  if (/雾|霾|沙|尘/.test(weather)) return CloudFog
  if (/风/.test(weather)) return Wind
  if (/多云/.test(weather)) return night ? CloudMoon : CloudSun
  if (/晴/.test(weather)) return night ? Moon : Sun
  return Cloud
}

function windLabel(wind: string, power: string) {
  const direction = wind && !/风|持续风向/.test(wind) ? wind + '风' : wind
  return [direction, power && !power.endsWith('级') ? power + '级' : power].filter(Boolean).join(' ')
}

// 长时间打开页面时，按预报所在地的日期刷新。
const dateFormat = new Intl.DateTimeFormat('sv-SE', { timeZone: 'Asia/Shanghai' })
const currentDate = ref(dateFormat.format(new Date()))
const today = computed(() => {
  const day = days.value[0]
  if (!day || (!demo && day.date !== currentDate.value)) return
  if (!day.dayweather.trim() || !day.daytemp.trim() || !day.nightweather.trim() || !day.nighttemp.trim())
    return
  return day
})
let timer: number
function refresh() {
  if (!auth.loadingUser && auth.isAuthenticated) void auth.loadUser().catch(() => undefined)
}
function checkDate() {
  const date = dateFormat.format(new Date())
  if (date !== currentDate.value) {
    currentDate.value = date
    refresh()
  }
}
onMounted(() => {
  if (!demo) {
    timer = window.setInterval(checkDate, 60000)
    document.addEventListener('visibilitychange', checkDate)
  }
})
onUnmounted(() => {
  window.clearInterval(timer)
  document.removeEventListener('visibilitychange', checkDate)
})
</script>

<template>
  <section class="weather-card glass-card" aria-labelledby="weather-title">
    <header>
      <h2 id="weather-title"><CloudSun :size="16" /> 天气一角</h2>
      <span v-if="demo">示例</span>
      <span v-else-if="today">三日预报</span>
      <span v-else class="widget-label">小组件</span>
    </header>
    <template v-if="today">
      <p v-if="location" class="place"><MapPin :size="14" />{{ location }}</p>
      <div class="today">
        <component
          :is="weatherIcon(today.dayweather)"
          class="sky"
          :class="{ sunny: today.dayweather === '晴' }"
          :size="58"
          :stroke-width="1.4"
          aria-hidden="true"
        />
        <div>
          <div class="temperature">{{ today.daytemp }}<sup>°C</sup></div>
          <span>今天 · {{ today.dayweather }}</span>
        </div>
      </div>
      <div class="details">
        <span
          ><component :is="weatherIcon(today.nightweather, true)" :size="15" />夜间 {{ today.nightweather }}
          {{ today.nighttemp }}°</span
        >
        <span v-if="today.daywind || today.daypower"
          ><Wind :size="15" />{{ windLabel(today.daywind, today.daypower) }}</span
        >
      </div>
      <div v-for="(day, index) in days.slice(1, 3)" :key="day.date" class="forecast">
        <span>{{ labels[index] }}</span>
        <span><component :is="weatherIcon(day.dayweather)" :size="17" />{{ day.dayweather }}</span>
        <span class="range">{{ day.nighttemp }}° / {{ day.daytemp }}°</span>
      </div>
    </template>
    <div v-else class="empty" role="status">
      <CloudSun :size="56" :stroke-width="1" aria-hidden="true" />
      <p v-if="!auth.isAuthenticated">登录后可查看天气信息</p>
      <p v-else-if="auth.loadingUser">正在加载天气…</p>
      <template v-else>
        <strong>愿你今天心里有晴天</strong>
        <p>天气小组件未配置城市。</p>
      </template>
    </div>
  </section>
</template>

<style scoped>
.weather-card {
  padding: 20px;
  color: var(--subtle);
  background: linear-gradient(
    145deg,
    color-mix(in srgb, var(--accent-soft) 84%, var(--surface-solid)),
    var(--surface) 80%
  );
  font-size: 13px;
}
header,
h2,
.place,
.today,
.details,
.details span,
.forecast span,
.empty {
  display: flex;
  align-items: center;
  gap: 6px;
}
header,
.details {
  justify-content: space-between;
}
header span,
.details,
.place,
.empty {
  color: var(--muted);
  font-size: 12px;
}
h2,
p {
  margin: 0;
}
h2 {
  font-size: 15px;
  font-weight: 600;
}
.place {
  margin-top: 16px;
}
.today {
  justify-content: center;
  gap: 22px;
  padding: 12px 0 16px;
}
.sky,
.forecast svg {
  color: var(--accent);
}
.sky {
  filter: drop-shadow(0 5px 10px color-mix(in srgb, var(--accent) 24%, transparent));
}
.sky.sunny {
  color: #eda42b;
}
.temperature {
  font-size: 42px;
  line-height: 1.15;
  font-weight: 500;
  margin-bottom: 3px;
}
sup {
  font-size: 18px;
  vertical-align: super;
  margin-left: 3px;
}
.details {
  flex-wrap: wrap;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--border);
}
.forecast {
  display: grid;
  grid-template-columns: 2.6em 1fr auto;
  gap: 10px;
  align-items: center;
  margin-top: 13px;
}
.range {
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.widget-label {
  padding: 2px 6px;
  border: 1px solid var(--border);
  border-radius: 5px;
  color: var(--subtle);
}
.empty {
  flex-direction: column;
  text-align: center;
  padding: 22px 0 3px;
  gap: 13px;
  font-size: 13px;
  line-height: 1.8;
}
.empty svg {
  color: var(--sand);
}
.empty strong {
  color: var(--subtle);
  font-size: 14px;
  font-weight: 500;
  line-height: 1.5;
}
</style>
