<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { CloudSun, Droplets, MapPin, Wind } from '@lucide/vue'
import { site } from '@/config/site'
import {
  getCurrentWeather,
  getWeatherLocation,
  weatherDescription,
  type CurrentWeather,
} from '@/services/weather'

const demo = site.dataSource === 'demo'
const location = getWeatherLocation(
  import.meta.env.VITE_WEATHER_CITY,
  import.meta.env.VITE_WEATHER_LATITUDE,
  import.meta.env.VITE_WEATHER_LONGITUDE,
)
const reading = ref<CurrentWeather | null>(
  demo ? { temperature: 24, code: 2, windSpeed: 8, humidity: 64 } : null,
)
const status = ref<'idle' | 'loading' | 'error'>('idle')
const city = computed(() => (demo ? '杭州 · 示例城市' : location?.city))
let request: AbortController | undefined

async function load() {
  if (demo || !location) return
  request?.abort()
  const current = new AbortController()
  request = current
  status.value = 'loading'
  try {
    const result = await getCurrentWeather(location, current.signal)
    if (!current.signal.aborted) {
      reading.value = result
      status.value = 'idle'
    }
  } catch {
    if (!current.signal.aborted) status.value = 'error'
  }
}

onMounted(load)
onUnmounted(() => request?.abort())
</script>

<template>
  <section class="weather-card glass-card" aria-labelledby="weather-title">
    <div class="weather-heading">
      <h2 id="weather-title"><CloudSun :size="16" /> 天气一角</h2>
      <span>{{ demo ? '示例' : '小组件' }}</span>
    </div>
    <div v-if="city" class="weather-location"><MapPin :size="11" /> {{ city }}</div>
    <template v-if="reading">
      <div class="weather-main">
        <div>
          <strong>{{ Math.round(reading.temperature) }}<span>°</span></strong>
          <p>{{ weatherDescription(reading.code) }}</p>
        </div>
        <CloudSun :size="76" :stroke-width="1" aria-hidden="true" />
      </div>
      <div class="weather-details">
        <span><Wind :size="12" /> {{ Math.round(reading.windSpeed) }} km/h</span
        ><span><Droplets :size="12" /> {{ Math.round(reading.humidity) }}%</span>
      </div>
      <p v-if="demo" class="weather-disclaimer">仅为界面示例，非实时天气</p>
      <p v-else class="weather-disclaimer">
        天气模型数据 ·
        <a href="https://open-meteo.com/" rel="noopener noreferrer" target="_blank">Open-Meteo</a>
      </p>
    </template>
    <div v-else class="weather-empty">
      <CloudSun :size="56" :stroke-width="1" aria-hidden="true" />
      <strong>愿你今天心里有晴天</strong>
      <p v-if="status === 'loading'" role="status">正在加载天气…</p>
      <template v-else-if="status === 'error'"
        ><p role="status">天气暂时无法加载。</p>
        <button type="button" class="soft-button" @click="load">重试天气</button></template
      >
      <p v-else>天气小组件未配置城市。</p>
    </div>
  </section>
</template>
<style scoped>
.weather-card {
  padding: 20px;
  background: linear-gradient(
    140deg,
    color-mix(in srgb, var(--accent-soft) 85%, var(--surface-solid)),
    var(--surface)
  );
}
.weather-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.weather-heading h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 8px;
}
.weather-heading > span {
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 5px;
  border: 1px solid var(--border);
  color: var(--subtle);
}
.weather-location {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 20px;
  font-size: 12px;
  color: var(--subtle);
}
.weather-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-block: 6px 19px;
}
.weather-main strong {
  font-size: 53px;
  line-height: 1.2;
  font-weight: 350;
}
.weather-main strong span {
  font-size: 34px;
  vertical-align: top;
  line-height: 1.5;
  margin-left: 2px;
}
.weather-main p {
  font-size: 12px;
  color: var(--subtle);
  margin-top: 5px;
}
.weather-main > svg {
  color: var(--sand);
  margin-right: -1px;
}
.weather-details {
  display: flex;
  align-items: center;
  gap: 20px;
  border-top: 1px solid var(--border);
  padding-top: 14px;
  font-size: 12px;
  color: var(--subtle);
}
.weather-details span {
  display: flex;
  align-items: center;
  gap: 5px;
}
.weather-disclaimer {
  color: var(--muted);
  font-size: 11px;
  margin: 11px 0 0;
}
.weather-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 22px 0 3px;
  gap: 13px;
}
.weather-empty > svg {
  color: var(--sand);
}
.weather-empty strong {
  font-size: 14px;
  font-weight: 500;
}
.weather-empty p {
  color: var(--muted);
  font-size: 13px;
  line-height: 1.8;
  margin: 0;
}
.weather-disclaimer a {
  text-decoration: underline;
  text-underline-offset: 2px;
}
</style>
