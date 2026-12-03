import { describe, expect, it } from 'vitest'
import { narrativeFrame } from '@/utils/narrative'

describe('scroll story timeline', () => {
  it('holds a single sharp, fully opaque chapter at the stops and bounds', () => {
    for (const [position, index] of [
      [-1, 0],
      [1, 1],
      [10, 2],
    ] as const) {
      expect(narrativeFrame(position, 3)).toEqual({
        active: index,
        frames: [{ index, blur: 0, opacity: 1, offset: -0, imageOffset: -0, imageScale: 1 }],
        progress: index / 2,
      })
    }
  })
  it('temporarily softens both adjacent chapters during the dissolve, not any others', () => {
    const { frames } = narrativeFrame(0.5, 4)
    expect(frames.map((frame) => frame.index)).toEqual([0, 1])
    for (const { blur, opacity } of frames) {
      expect(blur).toBeGreaterThan(0)
      expect(opacity).toBeGreaterThan(0)
      expect(opacity).toBeLessThan(1)
    }
  })
  it('changes copy and image at different rates and tracks the exact scroll progress', () => {
    const frame = narrativeFrame(1.5, 4)
    expect(frame.progress).toBe(0.5)
    expect(frame.frames[0]?.offset).toBeLessThan(frame.frames[0]?.imageOffset ?? 0)
    expect(frame.frames[1]?.offset).toBeGreaterThan(frame.frames[1]?.imageOffset ?? 0)
    expect(frame.frames[1]?.imageScale).toBeGreaterThan(1)
    expect(narrativeFrame(0.25, 2).progress).toBe(0.25)
  })
  it('moves the accessible chapter to the most visible frame', () => {
    expect(narrativeFrame(1.3, 4).active).toBe(1)
    expect(narrativeFrame(1.7, 4).active).toBe(2)
    expect(narrativeFrame(0, 0).frames).toEqual([])
  })
})
