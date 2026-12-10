<script setup lang="ts">
import { MessageCircle, Sparkles } from '@lucide/vue'
import StoryHeader from '@/components/story/StoryHeader.vue'
import CommentPanel from '@/components/posts/CommentPanel.vue'
import { site } from '@/config/site'
</script>

<template>
  <div class="stack station-comment-page">
    <StoryHeader
      title="站点留言"
      label="EXPLORE / 03"
      description="这里不是打分，而是留给整座小站的一段话。像文章评论一样，可以继续回复，也可以再次留言。"
      image="/images/quiet-lake.svg"
    />
    <section class="comment-intro glass-card">
      <span class="eyebrow"><Sparkles :size="14" /> STATION COMMENTS</span>
      <h1><MessageCircle :size="22" /> 和这座小站说说话</h1>
      <p>评论地点固定为 {{ site.commentAddress }}，与文章评论共用同一套评论树与回复能力。</p>
    </section>
    <CommentPanel
      :address="site.commentAddress"
      :show-interaction="false"
      title="站点留言板"
      eyebrow="WHOLE STATION"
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
.comment-intro .eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 6px;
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
.comment-intro p {
  margin: 0;
  color: var(--muted);
  line-height: 1.8;
}
</style>
