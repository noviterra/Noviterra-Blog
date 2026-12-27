<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { X } from '@lucide/vue'

defineProps<{ src: string; alt: string }>()
const emit = defineEmits<{ close: [] }>()
const dialog = ref<HTMLDialogElement>()
const image = ref<HTMLImageElement>()
const scale = ref(1)
const x = ref(0)
const y = ref(0)
const pointers = new Map<number, PointerEvent>()

function clamp(value: number, min: number, max: number) {
  return Math.max(min, Math.min(max, value))
}

// 每个方向都留出一部分可拖拽区域，防止图片完全移出视口。
function keepVisible() {
  if (!image.value || !dialog.value) return
  const width = image.value.offsetWidth * scale.value
  const height = image.value.offsetHeight * scale.value
  const limitX = (dialog.value.clientWidth + width) / 2 - Math.min(48, width / 2)
  const limitY = (dialog.value.clientHeight + height) / 2 - Math.min(48, height / 2)
  x.value = clamp(x.value, -limitX, limitX)
  y.value = clamp(y.value, -limitY, limitY)
}

// 缩放时保持指针或两指中点下的像素不动。
function zoom(factor: number, clientX: number, clientY: number) {
  const viewport = dialog.value!
  const next = clamp(scale.value * factor, 0.2, 8)
  const ratio = next / scale.value
  x.value += (clientX - viewport.clientWidth / 2 - x.value) * (1 - ratio)
  y.value += (clientY - viewport.clientHeight / 2 - y.value) * (1 - ratio)
  scale.value = next
}

function onWheel(event: WheelEvent) {
  const unit = event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? dialog.value!.clientHeight : 1
  const delta = clamp(event.deltaY * unit, -240, 240)
  const overImage = event.target === image.value
  zoom(
    Math.exp(-delta * 0.002),
    overImage ? event.clientX : dialog.value!.clientWidth / 2 + x.value,
    overImage ? event.clientY : dialog.value!.clientHeight / 2 + y.value,
  )
  keepVisible()
}

function startDrag(event: PointerEvent) {
  if (event.button !== 0 || pointers.size >= 2) return
  image.value!.setPointerCapture(event.pointerId)
  pointers.set(event.pointerId, event)
}

function move(event: PointerEvent) {
  const previous = pointers.get(event.pointerId)
  if (!previous) return
  const other = [...pointers.values()].find((point) => point.pointerId !== event.pointerId)
  let dx = event.clientX - previous.clientX
  let dy = event.clientY - previous.clientY
  if (other) {
    const distance = (point: PointerEvent) =>
      Math.hypot(point.clientX - other.clientX, point.clientY - other.clientY)
    const before = distance(previous)
    if (before > 0) {
      zoom(
        distance(event) / before,
        (previous.clientX + other.clientX) / 2,
        (previous.clientY + other.clientY) / 2,
      )
    }
    dx /= 2
    dy /= 2
  }
  x.value += dx
  y.value += dy
  pointers.set(event.pointerId, event)
  keepVisible()
}

onMounted(() => {
  dialog.value!.showModal()
  window.addEventListener('resize', keepVisible)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', keepVisible)
  dialog.value?.close()
})
</script>

<template>
  <dialog
    ref="dialog"
    class="image-preview"
    aria-label="插图预览"
    @wheel.stop.prevent="onWheel"
    @click.self="emit('close')"
    @keydown.esc.stop.prevent="emit('close')"
    @cancel.prevent="emit('close')"
  >
    <button type="button" class="preview-close" aria-label="关闭预览" @click="emit('close')">
      <X :size="21" />
    </button>
    <img
      ref="image"
      :src="src"
      :alt="alt || '正文插图预览'"
      referrerpolicy="no-referrer"
      draggable="false"
      :style="{ transform: `translate(${x}px, ${y}px) scale(${scale})` }"
      @pointerdown="startDrag"
      @pointermove="move"
      @pointerup="pointers.delete($event.pointerId)"
      @pointercancel="pointers.delete($event.pointerId)"
      @lostpointercapture="pointers.delete($event.pointerId)"
    />
  </dialog>
</template>

<style scoped>
:global(html:has(dialog.image-preview[open])) {
  overflow: hidden;
  scrollbar-gutter: stable;
}
.image-preview[open] {
  position: fixed;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  max-width: none;
  max-height: none;
  margin: 0;
  padding: clamp(14px, 4vmin, 40px);
  border: 0;
  background: transparent;
  overflow: clip;
  touch-action: none;
  overscroll-behavior: none;
  user-select: none;
}
.image-preview::backdrop {
  background: rgb(5 12 24 / 82%);
}
.image-preview img {
  flex: none;
  max-width: 100%;
  max-height: 100%;
  border-radius: 12px;
  box-shadow: 0 24px 64px rgb(0 0 0 / 45%);
  cursor: grab;
}
.image-preview img:active {
  cursor: grabbing;
}
.preview-close {
  position: absolute;
  top: max(18px, env(safe-area-inset-top));
  left: max(18px, env(safe-area-inset-left));
  z-index: 1;
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border: 1px solid rgb(255 255 255 / 30%);
  border-radius: 50%;
  background: rgb(17 28 44 / 72%);
  color: #fff;
  cursor: pointer;
}
.preview-close:hover {
  background: var(--accent);
}
</style>
