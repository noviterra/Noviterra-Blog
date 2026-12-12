<script setup lang="ts">
import { useId, useTemplateRef, watch } from 'vue'
import { ArrowDown, ArrowUp, MoveDown } from '@lucide/vue'
import { useScrollNarrative } from '@/composables/useScrollNarrative'
import type { StoryChapter } from '@/data/site-content'

const props = defineProps<{ chapters: readonly StoryChapter[]; title: string }>()
const track = useTemplateRef<HTMLElement>('track')
const stage = useTemplateRef<HTMLElement>('stage')
const grid = useTemplateRef<HTMLElement>('grid')
const runway = useTemplateRef<HTMLElement>('runway')
const uid = useId()
const { enabled, active, jumpTo, requestMeasure } = useScrollNarrative(track, stage, grid, runway)
watch(() => props.chapters, requestMeasure, { flush: 'post' })
const number = (index: number) => String(index).padStart(2, '0')
</script>

<template>
  <section
    ref="track"
    class="scroll-story"
    :class="{ 'is-cinematic': enabled }"
    :aria-labelledby="`${uid}-title`"
    :style="{ '--story-steps': Math.max(0, chapters.length - 1) }"
  >
    <div ref="stage" class="story-stage">
      <header class="story-toolbar">
        <div class="story-heading">
          <h1 :id="`${uid}-title`">{{ title }}</h1>
        </div>
        <div v-if="enabled" role="group" aria-label="跳转章节" class="story-pagination">
          <button
            v-for="(chapter, index) in chapters"
            :key="chapter.id"
            type="button"
            :aria-label="`第 ${index + 1} 章：${chapter.title}`"
            :aria-current="active === index ? 'step' : undefined"
            :aria-controls="`${uid}-${chapter.id}`"
            @click="jumpTo(index)"
          >
            {{ number(index + 1) }}
          </button>
        </div>
      </header>
      <div class="story-meter" aria-hidden="true"><span /></div>
      <div ref="grid" class="story-grid">
        <article
          v-for="(chapter, index) in chapters"
          :id="`${uid}-${chapter.id}`"
          :key="chapter.id"
          class="story-shot"
          :data-chapter="chapter.id"
          :inert="enabled && active !== index"
          :aria-hidden="enabled && active !== index ? true : undefined"
        >
          <div class="shot-copy">
            <span class="shot-kicker">{{ chapter.index }}</span>
            <h2>{{ chapter.title }}</h2>
            <p>{{ chapter.text }}</p>
            <dl v-if="chapter.facts?.length" class="shot-facts">
              <div v-for="fact in chapter.facts" :key="fact.label">
                <dt>{{ fact.label }}</dt>
                <dd>
                  <strong>{{ fact.value }}</strong><small>{{ fact.note }}</small>
                </dd>
              </div>
            </dl>
          </div>
          <figure class="shot-image">
            <div class="shot-window">
              <img
                :src="chapter.image"
                :alt="chapter.imageAlt || ''"
                width="600"
                height="360"
                decoding="async"
              />
            </div>
            <figcaption>
              <span>{{ chapter.caption }}</span><small aria-hidden="true"
                >{{ number(index + 1) }} / {{ number(chapters.length) }}</small
              >
            </figcaption>
          </figure>
        </article>
      </div>
      <div v-if="enabled" class="story-bottom">
        <div class="story-cue">
          <span class="cue-icon"><MoveDown :size="17" /></span
          ><span>{{ active < chapters.length - 1 ? '向下滑动，继续阅读' : '已到最后一章，向上可回看' }}</span>
        </div>
        <div class="story-controls">
          <button type="button" aria-label="上一章节" :disabled="active === 0" @click="jumpTo(active - 1)">
            <ArrowUp :size="17" />
          </button>
          <button
            type="button"
            aria-label="下一章节"
            :disabled="active >= chapters.length - 1"
            @click="jumpTo(active + 1)"
          >
            <ArrowDown :size="17" />
          </button>
        </div>
      </div>
    </div>
    <div ref="runway" class="story-runway" aria-hidden="true" />
  </section>
</template>

<style scoped>
.scroll-story {
  --story-top: var(--site-header-height);
  --story-inline: max(clamp(16px, 5.4vw, 82px), calc((100% - 1510px) / 2));
  --story-block: clamp(12px, 3.2dvh, 34px);
}
.story-stage {
  top: var(--story-top);
  display: grid;
  grid-template-rows: auto auto 1fr auto;
  gap: clamp(10px, 2dvh, 19px);
  min-height: calc(100svh - var(--story-top));
  min-height: calc(100dvh - var(--story-top));
  padding: var(--story-block) var(--story-inline);
  /* About uses a single veil. Keep the contrast under copy, and reveal the forest around the artwork. */
  --story-scrim-start: color-mix(in srgb, var(--surface-solid) 66%, transparent);
  --story-scrim-middle: color-mix(in srgb, var(--surface-solid) 52%, transparent);
  --story-scrim-end: color-mix(in srgb, var(--surface-solid) 31%, transparent);
  background: linear-gradient(
    105deg,
    var(--story-scrim-start) 32%,
    var(--story-scrim-middle) 55%,
    var(--story-scrim-end) 94%
  );
}
.story-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-height: 46px;
}
.story-heading {
  flex: 0 0 auto;
}
.story-heading h1 {
  color: var(--ink);
  font-weight: 650;
  font-size: clamp(22px, 2.45vw, 34px);
  line-height: 1.24;
}
.story-pagination {
  display: none;
  justify-content: flex-end;
  min-width: 0;
  overflow-x: auto;
  gap: 5px;
}
.story-pagination button,
.story-controls button {
  display: inline-grid;
  place-items: center;
  flex: 0 0 auto;
  width: 40px;
  height: 40px;
  border: 1px solid transparent;
  border-radius: 11px;
  color: var(--muted);
  font-size: 14px;
  font-variant-numeric: tabular-nums;
}
.story-pagination button:focus-visible {
  outline-offset: -3px;
}
.story-pagination button:hover,
.story-controls button:not(:disabled):hover {
  background: var(--accent-soft);
}
.story-pagination button[aria-current] {
  background: var(--accent);
  color: var(--surface-solid);
}
.story-meter {
  height: 2px;
  background: var(--border);
}
.story-meter span {
  display: none;
  width: 100%;
  height: 100%;
  transform: scaleX(var(--story-progress, 0));
  transform-origin: left;
  background: linear-gradient(90deg, var(--accent), var(--sand));
}
.story-grid {
  display: grid;
  align-items: center;
  gap: clamp(16px, 3vw, 36px);
}
.story-shot {
  display: grid;
  grid-template-columns: minmax(0, 0.85fr) minmax(0, 1.15fr);
  align-items: center;
  gap: clamp(22px, 5.6vw, 90px);
  padding: 10px 0;
}
.story-shot + .story-shot {
  border-top: 1px solid var(--border);
}
.shot-kicker {
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.12em;
  color: var(--accent);
  display: flex;
  align-items: center;
  gap: 10px;
}
.shot-kicker::before {
  content: '';
  width: 22px;
  height: 1px;
  background: var(--sand);
}
.shot-copy h2 {
  margin: 10px 0 14px;
  font: 700 clamp(30px, 4vw, 62px)/1.18 var(--font-display);
}
.shot-copy p {
  max-width: 34em;
  color: var(--ink);
  font-size: clamp(16px, 1.42vw, 21px);
  line-height: 1.8;
  overflow-wrap: anywhere;
}
.shot-image {
  min-width: 0;
  padding: clamp(7px, 1.15vw, 16px);
  border: 1px solid var(--border);
  border-radius: clamp(14px, 2vw, 28px);
  background: var(--surface);
  box-shadow: 0 18px 45px -29px rgb(11 30 44 / 49%);
}
.shot-window {
  display: grid;
  overflow: hidden;
  border-radius: clamp(9px, 1.25vw, 17px);
}
.shot-window img {
  width: 100%;
  height: auto;
  max-height: min(56svh, 630px);
  aspect-ratio: 3 / 2;
  object-fit: cover;
}
.shot-image figcaption {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 6px;
  padding: 10px 4px 1px;
  color: var(--muted);
  font-size: 14px;
}
.shot-image small {
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
.shot-facts {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 7px;
  margin-top: clamp(10px, 3dvh, 26px);
}
.shot-facts > div {
  padding: clamp(7px, 1.25vw, 15px);
  border-radius: 11px;
  background: var(--accent-soft);
  overflow-wrap: anywhere;
}
.shot-facts dt,
.shot-facts small {
  display: block;
  color: var(--muted);
  font-size: 12px;
}
.shot-facts strong {
  display: block;
  color: var(--accent);
  font:
    600 clamp(27px, 3vw, 48px)/1.12 Georgia,
    serif;
}
.story-bottom {
  display: none;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  min-height: 42px;
  border-top: 1px solid var(--border);
  padding-top: 8px;
}
.story-cue {
  display: flex;
  align-items: center;
  gap: 9px;
  font-weight: 600;
  font-size: 13px;
  color: var(--accent);
}
.cue-icon {
  display: grid;
  width: 29px;
  height: 29px;
  place-items: center;
  border-radius: 50%;
  background: var(--accent-soft);
}
.story-controls {
  display: flex;
  gap: 6px;
}
.story-controls button {
  border-color: var(--border);
}
.story-controls button:disabled {
  cursor: default;
  opacity: 0.36;
}
.story-runway {
  display: none;
}

@media (prefers-reduced-motion: no-preference) {
  .is-cinematic .story-stage {
    position: sticky;
    overflow: clip;
  }
  .is-cinematic .story-pagination,
  .is-cinematic .story-bottom {
    display: flex;
  }
  .is-cinematic .story-meter span {
    display: block;
  }
  .is-cinematic .story-shot {
    grid-area: 1 / 1;
    border: 0;
    visibility: hidden;
    opacity: 0;
    pointer-events: none;
  }
  .is-cinematic .story-shot[data-painted] {
    visibility: visible;
    opacity: var(--shot-opacity, 1);
    filter: blur(var(--shot-blur, 0px));
  }
  .is-cinematic .story-shot[data-painted]:not([inert]) {
    pointer-events: auto;
  }
  .is-cinematic .story-shot[data-painted] .shot-copy {
    transform: translate3d(0, var(--shot-offset, 0px), 0);
  }
  .is-cinematic .story-shot[data-painted] .shot-image {
    transform: translate3d(0, var(--art-offset, 0px), 0);
  }
  .is-cinematic .story-shot[data-painted] .shot-window img {
    transform: scale(var(--art-scale, 1));
  }
  .is-cinematic .story-runway {
    display: block;
    height: calc(var(--story-steps) * clamp(370px, 75svh, 820px));
  }
}
@media (max-width: 680px) {
  .scroll-story {
    --story-block: clamp(12px, 2.3dvh, 19px);
  }
  .story-stage {
    /* Text is above the image on narrow screens; turn the veil with the layout. */
    background: linear-gradient(
      180deg,
      var(--story-scrim-start) 35%,
      var(--story-scrim-middle) 65%,
      var(--story-scrim-end)
    );
  }
  .story-shot {
    grid-template-columns: minmax(0, 1fr);
    gap: 13px;
  }
  .shot-copy h2 {
    font-size: clamp(24px, 7.4vw, 37px);
    margin: 7px 0 9px;
  }
  .shot-copy p {
    font-size: 15px;
    line-height: 1.7;
  }
  .shot-window img {
    max-height: min(29svh, 250px);
    aspect-ratio: 16 / 9;
  }
  .shot-image figcaption {
    font-size: 12px;
    padding-top: 7px;
  }
  .shot-facts {
    margin-top: 11px;
  }
  .shot-facts dt,
  .shot-facts small {
    font-size: 12px;
  }
  .story-pagination button {
    width: 34px;
  }
}
@media print {
  .is-cinematic .story-stage {
    position: static;
    min-height: auto;
  }
  .is-cinematic .story-shot,
  .is-cinematic .story-shot[data-painted] {
    grid-area: auto;
    visibility: visible;
    opacity: 1;
    filter: none;
  }
  .is-cinematic .story-shot[data-painted] :is(.shot-copy, .shot-image, .shot-window img) {
    transform: none;
  }
  .is-cinematic :is(.story-runway, .story-pagination, .story-bottom) {
    display: none;
  }
}
</style>
