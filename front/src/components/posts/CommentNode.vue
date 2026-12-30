<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDown, CornerDownRight, MessageCircle } from '@lucide/vue'
import CommentAvatar from '@/components/posts/CommentAvatar.vue'
import type { CommentItem } from '@/services/api'
import { formatDate } from '@/utils/format'

const props = defineProps<{
  comment: CommentItem
  ancestors: string[]
  returnPath: string[]
}>()
const emit = defineEmits<{
  reply: [comment: CommentItem]
}>()
const children = computed(() => props.comment.children ?? [])
const nextId = props.returnPath[props.ancestors.length + 1]
const childIndex = children.value.findIndex((child) => child.id === nextId)
const expanded = ref(childIndex >= 0)
const visibleCount = ref(Math.max(2, childIndex + 1))
const visibleChildren = computed(() => children.value.slice(0, visibleCount.value))
const remaining = computed(() => Math.max(children.value.length - visibleChildren.value.length, 0))
</script>

<template>
  <article class="comment-node" :style="{ '--comment-depth': Math.min(ancestors.length, 5) }">
    <div class="comment-author">
      <CommentAvatar :comment="comment" :size="36" :ancestors="ancestors" />
      <div>
        <strong>{{ comment.name }}</strong>
        <time>{{ formatDate(comment.publishedAt) }}</time>
      </div>
    </div>
    <p class="comment-content">{{ comment.content }}</p>
    <div class="comment-actions">
      <button type="button" @click="emit('reply', comment)"><CornerDownRight :size="12" />回复</button>
      <button v-if="children.length" type="button" @click="expanded = !expanded">
        <MessageCircle :size="12" />
        {{ expanded ? '收起回复' : `展开 ${children.length} 条回复` }}
        <ChevronDown :size="11" :class="{ rotated: expanded }" />
      </button>
    </div>
    <div v-if="expanded && children.length" class="comment-children">
      <CommentNode
        v-for="child in visibleChildren"
        :key="child.id"
        :comment="child"
        :ancestors="[...ancestors, comment.id]"
        :return-path="returnPath"
        @reply="emit('reply', $event)"
      />
      <button v-if="remaining" class="show-more-replies" type="button" @click="visibleCount += 2">
        再看 {{ Math.min(remaining, 2) }} 条，剩余 {{ remaining }} 条
      </button>
    </div>
  </article>
</template>

<style scoped>
.comment-node {
  position: relative;
  padding: 15px 16px;
  border-radius: 16px;
  background: color-mix(in srgb, var(--surface-solid) 76%, transparent);
  border: 1px solid color-mix(in srgb, var(--border) 66%, transparent);
}
.comment-node::before {
  content: '';
  position: absolute;
  left: -11px;
  top: 24px;
  width: 10px;
  height: 1px;
  background: color-mix(in srgb, var(--accent) 45%, transparent);
}
.comment-author {
  display: flex;
  align-items: center;
  gap: 9px;
}
.comment-author > div {
  display: grid;
  gap: 2px;
}
.comment-author strong {
  font-size: 14px;
}
.comment-author time {
  color: var(--muted);
  font-size: 12px;
}
.comment-content {
  margin: 9px 0;
  line-height: 1.75;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.comment-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.comment-actions button {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--muted);
  font-size: 12px;
}
.comment-actions button:hover {
  color: var(--accent);
}
.comment-actions svg {
  transition: transform 0.2s ease;
}
.comment-actions svg.rotated {
  transform: rotate(180deg);
}
.comment-children {
  display: grid;
  gap: 10px;
  margin: 13px 0 0 12px;
  padding-left: 13px;
  border-left: 1px solid color-mix(in srgb, var(--accent) 23%, var(--border));
}
.show-more-replies {
  justify-self: start;
  padding: 7px 10px;
  border-radius: 9px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 12px;
  font-weight: 650;
}
@media (max-width: 560px) {
  .comment-node {
    padding: 13px;
  }
  .comment-children {
    margin-left: 3px;
    padding-left: 9px;
  }
}
</style>
