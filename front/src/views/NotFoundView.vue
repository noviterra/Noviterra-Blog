<script setup lang="ts">
import { ArrowLeft, Leaf } from '@lucide/vue'
</script>
<template>
  <section class="not-found glass-card">
    <Leaf :size="42" :stroke-width="1" /><span>404</span>
    <h1>好像走进了一条安静的小路。</h1>
    <p>这个地址没有找到内容，回到熟悉的地方再看看吧。</p>
    <RouterLink to="/" class="soft-button"><ArrowLeft :size="14" /> 回到拾光手记</RouterLink>
  </section>
</template>
<style scoped>
.not-found {
  padding: 70px 25px;
  text-align: center;
}
.not-found > svg {
  color: var(--accent);
  margin: auto;
}
.not-found > span {
  font-family: var(--font-display);
  font-size: 74px;
  color: var(--accent);
  display: block;
  margin: 15px;
  opacity: 0.6;
}
.not-found h1 {
  font-size: 20px;
  line-height: 1.8;
  font-weight: 500;
}
.not-found p {
  font-size: 12px;
  color: var(--muted);
  line-height: 2;
  margin: 15px 0 25px;
}
</style>
