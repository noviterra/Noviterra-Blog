import { nextTick, onMounted, onUnmounted, ref, type Ref } from 'vue'
import { narrativeFrame } from '@/utils/narrative'

/** Measure layout only when it changes. Scrolling reads the position and updates at most two painted chapters per frame. */
export function useScrollNarrative(
  track: Ref<HTMLElement | null>,
  stage: Ref<HTMLElement | null>,
  grid: Ref<HTMLElement | null>,
  runway: Ref<HTMLElement | null>,
) {
  const enabled = ref(false)
  const active = ref(0)
  let media: MediaQueryList | undefined
  let observer: ResizeObserver | undefined
  let panels: HTMLElement[] = []
  let painted = new Set<HTMLElement>()
  let start = 0
  let length = 0
  let raf = 0
  let needsMeasure = false
  let disposed = false

  function hide(panel: HTMLElement) {
    delete panel.dataset.painted
  }

  function paint(position: number) {
    const { frames, active: index, progress } = narrativeFrame(position, panels.length)
    stage.value?.style.setProperty('--story-progress', progress.toFixed(4))
    const visible = new Set<HTMLElement>()
    for (const frame of frames) {
      const panel = panels[frame.index]
      if (!panel) continue
      visible.add(panel)
      panel.dataset.painted = ''
      panel.style.setProperty('--shot-opacity', frame.opacity.toFixed(4))
      panel.style.setProperty('--shot-blur', `${frame.blur.toFixed(2)}px`)
      panel.style.setProperty('--shot-offset', `${frame.offset.toFixed(2)}px`)
      panel.style.setProperty('--art-offset', `${frame.imageOffset.toFixed(2)}px`)
      panel.style.setProperty('--art-scale', frame.imageScale.toFixed(4))
    }
    for (const panel of painted) if (!visible.has(panel)) hide(panel)
    painted = visible
    active.value = index
  }

  function measure() {
    const section = track.value
    const screen = stage.value
    const chapters = grid.value
    if (!section || !screen || !chapters) return
    panels = Array.from(chapters.querySelectorAll<HTMLElement>(':scope > [data-chapter]'))
    const stickyTop = Number.parseFloat(getComputedStyle(screen).top) || 0
    const chromeHeight = screen.offsetHeight - chapters.offsetHeight
    const largest = panels.reduce((height, panel) => Math.max(height, panel.offsetHeight), 0)
    // Never pin a chapter that cannot fit, e.g. short landscape, high zoom, or long content from a future API.
    const canPin =
      !media?.matches && panels.length > 1 && largest + chromeHeight + stickyTop <= window.innerHeight + 1
    if (canPin !== enabled.value) {
      if (!canPin) {
        for (const panel of painted) hide(panel)
        painted.clear()
        active.value = 0
      } else {
        // Paint immediately at the actual position on the next Vue flush, before the browser renders the sticky layout.
        void nextTick(() => {
          if (!disposed) updatePosition(true)
        })
      }
      enabled.value = canPin
      return
    }
    start = section.getBoundingClientRect().top + window.scrollY - stickyTop
    length = runway.value?.offsetHeight ?? 0
  }

  function updatePosition(remeasure = false) {
    if (remeasure) measure()
    if (!enabled.value) return
    const progress = length > 0 ? (window.scrollY - start) / length : 0
    paint(progress * (panels.length - 1))
  }

  function requestFrame() {
    if (raf) return
    raf = requestAnimationFrame(() => {
      raf = 0
      const dirty = needsMeasure
      needsMeasure = false
      updatePosition(dirty)
    })
  }

  function requestMeasure() {
    needsMeasure = true
    requestFrame()
  }

  function jumpTo(index: number) {
    if (!enabled.value || !length) return
    window.scrollTo({ top: start + (length * index) / (panels.length - 1), behavior: 'smooth' })
  }

  onMounted(() => {
    media = window.matchMedia('(prefers-reduced-motion: reduce)')
    media.addEventListener('change', requestMeasure)
    window.addEventListener('scroll', requestFrame, { passive: true })
    window.addEventListener('resize', requestMeasure, { passive: true })
    if ('ResizeObserver' in window && stage.value && track.value) {
      observer = new ResizeObserver(requestMeasure)
      observer.observe(stage.value)
      observer.observe(track.value)
    }
    updatePosition(true)
  })

  onUnmounted(() => {
    disposed = true
    cancelAnimationFrame(raf)
    observer?.disconnect()
    media?.removeEventListener('change', requestMeasure)
    window.removeEventListener('scroll', requestFrame)
    window.removeEventListener('resize', requestMeasure)
  })

  return { enabled, active, jumpTo, requestMeasure }
}
