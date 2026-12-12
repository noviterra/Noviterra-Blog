<script setup lang="ts">
import SubscribePanel from '@/components/home/SubscribePanel.vue'
</script>

<template>
  <div class="stack subscribe-page">
    <section class="subscribe-hero glass-card">
      <h1 class="page-heading">让新故事，轻轻抵达</h1>
      <p>订阅只用于站点更新通知，随时可以退订。</p>
    </section>
    <SubscribePanel />
  </div>
</template>

<style scoped>
.subscribe-hero {
  padding: clamp(22px, 3vw, 32px);
  background:
    radial-gradient(
      circle at 12% 18%,
      color-mix(in srgb, var(--secondary) 22%, transparent),
      transparent 34%
    ),
    linear-gradient(
      135deg,
      color-mix(in srgb, var(--surface-solid) 85%, transparent),
      color-mix(in srgb, var(--accent-soft) 62%, transparent)
    );
}
.subscribe-hero h1 {
  margin: 0 0 10px;
  font: 760 clamp(28px, 4.4vw, 42px)/1.2 var(--font-display);
  letter-spacing: -0.03em;
}
.subscribe-hero p {
  margin: 0;
  max-width: 620px;
  color: var(--muted);
  font-size: 15px;
  line-height: 1.9;
}
</style>
