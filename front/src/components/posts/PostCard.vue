<script setup lang="ts">
import { ref, watch } from 'vue'
import { ArrowUpRight, CalendarDays } from '@lucide/vue'
import type { Post } from '@/types/blog'
import { formatDate } from '@/utils/format'
const props = defineProps<{ post: Post; index: number; compact?: boolean }>()
const failed = ref(false)
watch(
  () => props.post.cover,
  () => {
    failed.value = false
  },
)
</script>
<template>
  <article class="post-card glass-card" :class="{ 'tall-cover': !compact && index % 3 === 1, compact }">
    <RouterLink
      class="post-cover-link"
      :to="{ name: 'post', params: { id: post.id } }"
      tabindex="-1"
      aria-hidden="true"
      ><img
        :src="!failed && post.cover ? post.cover : '/images/quiet-lake.svg'"
        alt=""
        width="600"
        height="360"
        loading="lazy"
        decoding="async"
        @error="failed = true" /><span v-if="post.tags[0]" class="cover-category">{{ post.tags[0] }}</span
      ><span class="cover-arrow"><ArrowUpRight :size="16" /></span
    ></RouterLink>
    <div class="post-body">
      <div class="post-tags">
        <span v-for="tag in post.tags.slice(0, 2)" :key="tag"># {{ tag }}</span
        ><span v-if="!post.tags.length"># 随手记</span>
      </div>
      <h3>
        <RouterLink :to="{ name: 'post', params: { id: post.id } }">{{ post.title }}</RouterLink>
      </h3>
      <p class="post-excerpt">{{ post.excerpt }}</p>
      <div class="post-footer">
        <time :datetime="post.publishedAt > 0 ? new Date(post.publishedAt).toISOString() : undefined"
          ><CalendarDays :size="11" />{{ formatDate(post.publishedAt) }}</time
        ><RouterLink :to="{ name: 'post', params: { id: post.id } }" tabindex="-1" aria-hidden="true"
          >阅读全文 <ArrowUpRight :size="11"
        /></RouterLink>
      </div>
    </div>
  </article>
</template>
<style scoped>
.post-card {
  overflow: hidden;
  break-inside: avoid;
  margin-bottom: 20px;
  transition:
    transform 0.22s ease,
    box-shadow 0.22s ease;
}
.post-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 22px 48px color-mix(in srgb, var(--accent) 12%, transparent);
}
.post-cover-link {
  display: block;
  position: relative;
  overflow: hidden;
}
.post-cover-link > img {
  width: 100%;
  height: auto;
  aspect-ratio: 1.92;
  object-fit: cover;
  transition: transform 0.6s;
}
.tall-cover .post-cover-link > img {
  aspect-ratio: 1.6;
}
.post-card:hover .post-cover-link > img {
  transform: scale(1.035);
}
.cover-category {
  position: absolute;
  left: 13px;
  top: 12px;
  font-size: 13px;
  letter-spacing: 0.04em;
  padding: 4px 9px;
  border: 1px solid rgb(255 255 255 / 56%);
  border-radius: 999px;
  background: rgb(255 255 255 / 72%);
  color: #466489;
  backdrop-filter: blur(8px);
}
.cover-arrow {
  position: absolute;
  right: 13px;
  bottom: 12px;
  width: 29px;
  height: 29px;
  display: grid;
  place-items: center;
  border: 1px solid rgb(255 255 255 / 64%);
  border-radius: 50%;
  color: #466489;
  background: rgb(255 255 255 / 72%);
  opacity: 0;
  transform: translateY(5px);
  transition: 0.2s;
}
.post-card:hover .cover-arrow {
  opacity: 1;
  transform: none;
}
.post-body {
  padding: 19px 20px 16px;
}
.post-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 11px;
  font-size: 13px;
  color: var(--accent);
  margin-bottom: 10px;
}
.post-tags > span:nth-child(2) {
  color: var(--muted);
}
.post-body h3 {
  margin: 0;
  font-weight: 700;
  font-size: 18px;
  line-height: 1.75;
  text-wrap: pretty;
}
.post-body h3 a:hover {
  color: var(--accent);
}
.post-excerpt {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  color: var(--muted);
  font-size: 15px;
  line-height: 1.95;
  margin: 9px 0 19px;
}
.post-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  border-top: 1px solid var(--border);
  padding-top: 13px;
  font-size: 13px;
  color: var(--muted);
}
.post-footer time,
.post-footer a {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.post-footer a {
  color: var(--subtle);
}
@media (max-width: 639px) {
  .post-body {
    padding: 17px 19px 16px;
  }
  .post-body h3 {
    font-size: 18px;
  }
  .post-excerpt {
    font-size: 15px;
  }
  .post-footer {
    font-size: 13px;
  }
  .post-card {
    margin-bottom: 17px;
  }
  .post-tags {
    font-size: 12px;
  }
}
.post-card.compact {
  margin-bottom: 0;
}
.compact .post-cover-link img {
  height: clamp(118px, 12vw, 205px);
}
</style>
