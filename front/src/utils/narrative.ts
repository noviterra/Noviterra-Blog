export interface ChapterFrame {
  index: number
  opacity: number
  blur: number
  offset: number
  imageOffset: number
  imageScale: number
}

const clamp = (value: number) => Math.min(1, Math.max(0, value))
const ease = (value: number) => {
  const t = clamp(value)
  return t * t * (3 - 2 * t)
}

/** Scroll position is the only clock, so an upward gesture exactly reverses the transition. */
export function narrativeFrame(position: number, count: number) {
  const steps = Math.max(0, count - 1)
  const step = Math.max(0, Math.min(position, steps))
  const previous = Math.floor(step)
  const next = previous + 1
  // A short reading plateau at each end, with overlapping, eased fades in between.
  const blend = clamp((step - previous - 0.08) / 0.84)
  const drift = ease(blend)
  const fadeOut = 1 - ease(blend / 0.92)
  const fadeIn = ease((blend - 0.08) / 0.92)
  const frames: ChapterFrame[] = []
  if (count && fadeOut > 0) {
    frames.push({
      index: previous,
      opacity: fadeOut,
      blur: 10 * (1 - fadeOut),
      offset: -58 * drift,
      imageOffset: -31 * drift,
      imageScale: 1 + 0.055 * drift,
    })
  }
  if (next < count && fadeIn > 0) {
    frames.push({
      index: next,
      opacity: fadeIn,
      blur: 10 * (1 - fadeIn),
      offset: 67 * (1 - drift),
      imageOffset: 40 * (1 - drift),
      imageScale: 1 + 0.11 * (1 - drift),
    })
  }
  return {
    frames,
    active: next < count && fadeIn > fadeOut ? next : previous,
    progress: steps ? step / steps : 0,
  }
}
