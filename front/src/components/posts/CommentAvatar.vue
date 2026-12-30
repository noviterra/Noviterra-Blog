<script setup lang="ts">
import { RouterLink } from 'vue-router'
import type { CommentItem } from '@/services/api'

defineProps<{
  comment: CommentItem
  ancestors?: string[]
  size: number
}>()
</script>

<template>
  <component
    :is="comment.speakerId ? RouterLink : 'span'"
    :id="`comment-${comment.id}`"
    :to="
      comment.speakerId
        ? {
            name: 'author',
            params: { id: comment.speakerId },
            state: { commentPath: [...(ancestors ?? []), comment.id] },
          }
        : undefined
    "
    :aria-label="comment.speakerId ? `查看 ${comment.name} 的个人主页` : undefined"
    class="comment-avatar"
  >
    <img :src="comment.avatar || '/images/avatar.svg'" alt="" :width="size" :height="size" />
  </component>
</template>

<style scoped>
.comment-avatar {
  flex: none;
  border-radius: 50%;
}
a.comment-avatar:hover {
  box-shadow: 0 0 0 2px var(--accent);
}
.comment-avatar img {
  border-radius: inherit;
  object-fit: cover;
  background: var(--accent-soft);
}
</style>
