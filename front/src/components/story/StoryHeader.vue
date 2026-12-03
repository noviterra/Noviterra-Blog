<script setup lang="ts">
defineProps<{ title: string; label: string; description: string; image: string }>()
</script>
<template>
  <header class="glass-card story-header">
    <div class="story-copy">
      <span class="eyebrow">{{ label }}</span>
      <h1 class="page-heading">{{ title }}</h1>
      <p>{{ description }}</p>
    </div>
    <img :src="image" alt="" width="600" height="360" decoding="async" />
  </header>
</template>
<style scoped>
.story-header {
  min-height: 214px;
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr);
  align-items: stretch;
  overflow: hidden;
}
.story-copy {
  align-self: center;
  padding: clamp(21px, 3vw, 38px);
}
h1 {
  margin: 8px 0 7px;
}
p {
  color: var(--subtle);
  line-height: 1.75;
}
img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
@media (max-width: 599px) {
  .story-header {
    grid-template-columns: minmax(0, 1fr);
  }
  img {
    height: 126px;
  }
}
</style>
