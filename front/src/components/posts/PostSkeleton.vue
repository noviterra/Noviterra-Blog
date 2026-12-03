<template>
  <div class="skeleton-grid" aria-label="正在加载文章" role="status">
    <div v-for="i in 6" :key="i" class="skeleton-card glass-card">
      <div class="skeleton-image shimmer" />
      <div class="skeleton-body">
        <div class="shimmer short" />
        <div class="shimmer" />
        <div class="shimmer" />
        <div class="shimmer short" />
      </div>
    </div>
  </div>
</template>
<style scoped>
.skeleton-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}
.skeleton-card {
  overflow: hidden;
}
.skeleton-image {
  height: 165px;
}
.shimmer {
  background: linear-gradient(
    90deg,
    var(--accent-soft) 25%,
    var(--surface-solid) 50%,
    var(--accent-soft) 75%
  );
  background-size: 200% 100%;
  animation: shimmer 1.8s infinite;
}
.skeleton-body {
  padding: 20px;
}
.skeleton-body > div {
  height: 11px;
  margin-bottom: 14px;
  border-radius: 4px;
}
.skeleton-body .short {
  width: 55%;
}
@media (min-width: 1800px) {
  .skeleton-grid {
    grid-template-columns: repeat(3, 1fr);
  }
}
@media (max-width: 639px) {
  .skeleton-grid {
    grid-template-columns: 1fr;
  }
}
</style>
