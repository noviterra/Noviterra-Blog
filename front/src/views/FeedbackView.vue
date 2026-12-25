<script setup lang="ts">
import { MessageCircle } from '@lucide/vue'
import CommentPanel from '@/components/posts/CommentPanel.vue'
import { site } from '@/config/site'
</script>

<template>
  <div class="stack station-comment-page">
    <section class="comment-intro glass-card">
      <h1><MessageCircle :size="22" /> 和这座小站说说话</h1>
    </section>
    <CommentPanel
      class="station-comment-board"
      :address="site.commentAddress"
      :show-interaction="false"
      title="站点留言板"
    />
  </div>
</template>

<style scoped>
.station-comment-page {
  max-width: 980px;
  margin-inline: auto;
}
.comment-intro {
  padding: clamp(22px, 4vw, 34px);
}
.comment-intro h1 {
  display: flex;
  align-items: center;
  gap: 9px;
  margin: 8px 0;
  font: 700 clamp(25px, 4vw, 36px)/1.25 var(--font-display);
}
.comment-intro h1 svg {
  color: var(--accent);
}
.station-comment-board {
  margin-top: 0;
}
</style>
