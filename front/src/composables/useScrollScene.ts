import { onMounted, onUnmounted } from 'vue'

/** One listener for the shell. Native scrolling stays in control; only decorative transforms are updated. */
export function useScrollScene() {
  let frame = 0
  let media: MediaQueryList | undefined
  const update = () => {
    frame = 0
    const root = document.documentElement
    const scroll = Math.max(0, window.scrollY)
    const strength = media?.matches ? 0 : 1
    // Smoothly approach a capped displacement so the fixed photo never exposes an edge.
    root.style.setProperty('--scene-shift', `${-66 * (1 - Math.exp(-scroll / 520)) * strength}px`)
    root.style.setProperty('--greeting-shift', `${Math.min(scroll, 900) * 0.16 * strength}px`)
    root.style.setProperty(
      '--greeting-fade',
      String(1 - Math.min(scroll / (window.innerHeight * 0.78), 1) * strength),
    )
  }
  const schedule = () => {
    if (!frame) frame = requestAnimationFrame(update)
  }
  onMounted(() => {
    media = window.matchMedia('(prefers-reduced-motion: reduce)')
    media.addEventListener('change', schedule)
    window.addEventListener('scroll', schedule, { passive: true })
    window.addEventListener('resize', schedule)
    update()
  })
  onUnmounted(() => {
    cancelAnimationFrame(frame)
    media?.removeEventListener('change', schedule)
    window.removeEventListener('scroll', schedule)
    window.removeEventListener('resize', schedule)
    for (const property of ['--scene-shift', '--greeting-shift', '--greeting-fade']) {
      document.documentElement.style.removeProperty(property)
    }
  })
}
