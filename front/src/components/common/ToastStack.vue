<script setup lang="ts">
import { CircleCheck, CircleX, X } from '@lucide/vue'
import { TOAST_DURATION, useToastStore } from '@/stores/toast'

/** 右下角执行结果卡片 底部绿色进度条走满即消失 */
const toast = useToastStore()
</script>

<template>
  <div v-if="toast.toasts.length" class="toast-stack" role="status" aria-live="polite">
    <div v-for="item in toast.toasts" :key="item.id" class="toast-card" :class="item.kind">
      <component :is="item.kind === 'success' ? CircleCheck : CircleX" :size="16" aria-hidden="true" />
      <p class="toast-text">{{ item.text }}</p>
      <button type="button" class="toast-close" aria-label="关闭这条提示" @click="toast.dismiss(item.id)">
        <X :size="13" />
      </button>
      <span class="toast-progress" :style="{ animationDuration: TOAST_DURATION + 'ms' }" aria-hidden="true" />
    </div>
  </div>
</template>

<style scoped>
.toast-stack {
  position: fixed;
  right: 22px;
  /* 让开右下角的回到顶部按钮 */
  bottom: 76px;
  z-index: 60;
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 10px;
  width: min(320px, calc(100vw - 44px));
  pointer-events: none;
}
.toast-card {
  position: relative;
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 12px 34px 13px 13px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: 13px;
  color: var(--ink);
  background: color-mix(in srgb, var(--surface-solid) 96%, transparent);
  box-shadow: 0 16px 40px rgb(15 25 40 / 18%);
  pointer-events: auto;
  animation: toast-in 0.22s ease-out both;
}
.toast-card > svg {
  flex: 0 0 auto;
  margin-top: 2px;
}
.toast-card.success > svg {
  color: #2f9e6f;
}
.toast-card.error > svg {
  color: var(--danger);
}
.toast-text {
  margin: 0;
  font-size: 13px;
  line-height: 1.7;
  overflow-wrap: anywhere;
}
.toast-close {
  position: absolute;
  top: 7px;
  right: 7px;
  display: grid;
  place-items: center;
  width: 21px;
  height: 21px;
  border-radius: 7px;
  color: var(--muted);
  background: none;
}
.toast-close:hover {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 12%, transparent);
}
.toast-progress {
  position: absolute;
  left: 0;
  bottom: 0;
  width: 100%;
  height: 3px;
  border-radius: 0 0 13px 13px;
  background: #2f9e6f;
  transform-origin: left center;
  animation: toast-countdown linear forwards;
}
@keyframes toast-in {
  from {
    opacity: 0;
    transform: translateY(12px) scale(0.98);
  }
}
@keyframes toast-countdown {
  from {
    transform: scaleX(1);
  }
  to {
    transform: scaleX(0);
  }
}
@media (max-width: 639px) {
  .toast-stack {
    right: 14px;
    left: 14px;
    bottom: 68px;
    width: auto;
  }
}
@media (prefers-reduced-motion: reduce) {
  .toast-card {
    animation: none;
  }
  .toast-progress {
    animation-timing-function: steps(6, end);
  }
}
</style>
