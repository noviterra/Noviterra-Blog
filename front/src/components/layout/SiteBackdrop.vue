<script setup lang="ts">
import { useScrollScene } from '@/composables/useScrollScene'
useScrollScene()
</script>

<template>
  <div class="forest-scene" aria-hidden="true">
    <!-- Keep these candidates aligned with the preloads in index.html. Sizes include the 75px parallax runway. -->
    <picture>
      <source
        media="(width < 640px) and (max-aspect-ratio: 2/3)"
        srcset="
          /images/forest-clear-portrait-640.webp?v=2   640w,
          /images/forest-clear-portrait-1280.webp?v=2 1280w,
          /images/forest-clear-portrait-2048.webp?v=2 2048w
        "
        sizes="calc((100vh + 75px) * 2 / 3)"
      />
      <img
        src="/images/forest-clear-1600.webp?v=2"
        srcset="
          /images/forest-clear-960.webp?v=2   960w,
          /images/forest-clear-1600.webp?v=2 1600w,
          /images/forest-clear-2304.webp?v=2 2304w,
          /images/forest-clear-3072.webp?v=2 3072w,
          /images/forest-clear-4096.webp     4096w
        "
        sizes="max(100vw, calc(100vh + 75px))"
        alt=""
        fetchpriority="high"
        decoding="async"
      />
    </picture>
    <div class="ambient-light" />
  </div>
</template>

<style scoped>
.forest-scene {
  pointer-events: none;
  position: fixed;
  inset: 0;
  overflow: hidden;
  z-index: -1;
  background: #3d575f;
}
.forest-scene picture {
  position: absolute;
  inset: 0 0 -75px;
  transform: translate3d(0, var(--scene-shift, 0px), 0);
}
.forest-scene img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: center 51%;
}
.ambient-light {
  position: absolute;
  inset: 0;
  background: var(--forest-wash);
}
@media (width < 640px) {
  .forest-scene img {
    object-position: 53% center;
  }
}
</style>
