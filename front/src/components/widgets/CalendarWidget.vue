<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { CalendarDays, ChevronLeft, ChevronRight } from '@lucide/vue'
const now = ref(new Date())
const displayed = ref(new Date(now.value.getFullYear(), now.value.getMonth(), 1))
const weekdays = ['一', '二', '三', '四', '五', '六', '日']
const title = computed(() =>
  new Intl.DateTimeFormat('zh-CN', { year: 'numeric', month: 'long' }).format(displayed.value),
)
const time = computed(() =>
  new Intl.DateTimeFormat('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false }).format(now.value),
)
const cells = computed(() => {
  const date = displayed.value
  const offset = (new Date(date.getFullYear(), date.getMonth(), 1).getDay() + 6) % 7
  const length = new Date(date.getFullYear(), date.getMonth() + 1, 0).getDate()
  return Array.from({ length: Math.ceil((offset + length) / 7) * 7 }, (_, i) =>
    i >= offset && i < offset + length ? i - offset + 1 : null,
  )
})
function move(direction: number) {
  displayed.value = new Date(displayed.value.getFullYear(), displayed.value.getMonth() + direction, 1)
}
function today(day: number | null) {
  return (
    day === now.value.getDate() &&
    displayed.value.getMonth() === now.value.getMonth() &&
    displayed.value.getFullYear() === now.value.getFullYear()
  )
}
let timer: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  timer = setInterval(() => {
    now.value = new Date()
  }, 30_000)
})
onUnmounted(() => clearInterval(timer))
</script>
<template>
  <section class="calendar-card glass-card" aria-label="本地日历">
    <div class="calendar-top">
      <h2 class="widget-title"><CalendarDays /> 今日光景</h2>
      <span class="clock">{{ time }}</span>
    </div>
    <div class="month-nav">
      <button type="button" aria-label="上个月" @click="move(-1)"><ChevronLeft :size="14" /></button
      ><span aria-live="polite">{{ title }}</span
      ><button type="button" aria-label="下个月" @click="move(1)"><ChevronRight :size="14" /></button>
    </div>
    <div class="calendar-grid" role="grid" :aria-label="title">
      <span v-for="day in weekdays" :key="day" class="weekday" role="columnheader">{{ day }}</span><span
        v-for="(day, index) in cells"
        :key="index"
        class="calendar-day"
        :class="{ today: today(day), weekend: index % 7 >= 5 }"
        role="gridcell"
        :aria-current="today(day) ? 'date' : undefined"
        >{{ day }}</span
      >
    </div>
    <button
      type="button"
      class="calendar-caption"
      @click="displayed = new Date(now.getFullYear(), now.getMonth(), 1)"
    >
      把今天过成喜欢的样子 <span>↗</span>
    </button>
  </section>
</template>
<style scoped>
.calendar-card {
  padding: 20px;
}
.calendar-top {
  display: flex;
  align-items: start;
  justify-content: space-between;
}
.calendar-top .widget-title {
  margin-bottom: 20px;
}
.clock {
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  color: var(--muted);
  padding-top: 2px;
}
.month-nav {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  font-size: 14px;
}
.month-nav button {
  display: grid;
  place-items: center;
  border: 0;
  color: var(--muted);
  background: none;
  border-radius: 5px;
  width: 26px;
  height: 25px;
}
.month-nav button:hover {
  background: var(--accent-soft);
}
.calendar-grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 3px 2px;
  align-items: center;
  justify-items: center;
  font-size: 13px;
  font-variant-numeric: tabular-nums;
}
.weekday {
  font-size: 12px;
  color: var(--muted);
  margin-bottom: 9px;
}
.calendar-day {
  width: 26px;
  height: 27px;
  display: grid;
  place-items: center;
  color: var(--subtle);
}
.calendar-day.weekend {
  color: var(--muted);
}
.calendar-day.today {
  background: var(--accent);
  color: var(--surface-solid);
  border-radius: 8px;
}
.calendar-caption {
  width: 100%;
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--muted);
  background: none;
  border: 0;
  border-top: 1px dashed var(--border);
  padding: 15px 0 0;
  margin-top: 18px;
}
.calendar-caption span {
  color: var(--accent);
}
</style>
