<script setup lang="ts">
import ProfileCard from '@/components/common/ProfileCard.vue'
import RecommendedPosts from '@/components/posts/RecommendedPosts.vue'
import { useReadingStore } from '@/stores/reading'

const reading = useReadingStore()
</script>

<template>
  <aside class="author-rail" aria-label="作者信息与推荐阅读">
    <ProfileCard
      author
      :user-id="reading.publisherId"
      :profile="reading.author"
      :loading="reading.authorLoading"
      :failed="reading.authorFailed"
    />
    <RecommendedPosts />
  </aside>
</template>

<style scoped>
.author-rail {
  position: sticky;
  top: calc(var(--site-header-height) + 22px);
  min-width: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 18px;
}
@media (max-height: 920px), (max-width: 1279px) {
  .author-rail {
    position: static;
  }
}
@media (max-width: 899px) {
  .author-rail {
    order: 1;
  }
}
</style>
