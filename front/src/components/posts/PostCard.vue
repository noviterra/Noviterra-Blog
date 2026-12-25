<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowUpRight, Bookmark, CalendarDays, Eye, ThumbsUp } from '@lucide/vue'
import { useRoute } from 'vue-router'
import type { Post } from '@/types/blog'
import { site } from '@/config/site'
import { useArticleInteractionsStore } from '@/stores/articleInteractions'
import { useAuthStore } from '@/stores/auth'
import { useUserProfilesStore } from '@/stores/userProfiles'
import { formatDate } from '@/utils/format'
const props = defineProps<{ post: Post; index: number; compact?: boolean }>()
const route = useRoute()
const auth = useAuthStore()
const articleInteractions = useArticleInteractionsStore()
const userProfiles = useUserProfilesStore()
const failed = ref(false)
const postSource = computed(() => {
  if (route.name === 'home') return 'home'
  if (route.name === 'article-category') return 'articles'
  return undefined
})
const postLink = computed(() => ({
  name: 'post',
  params: { id: props.post.id },
  query: postSource.value ? { from: postSource.value } : undefined,
}))
const postLinkAttrs = computed(() => (postSource.value ? { target: '_blank', rel: 'noopener' } : {}))
const publisherName = computed(() => userProfiles.displayName(props.post.publisherId))
const publisherAvatar = computed(() => userProfiles.avatarOf(props.post.publisherId))
const avatarFailed = ref(false)
watch(publisherAvatar, () => {
  avatarFailed.value = false
})
const interaction = computed(() => {
  const value = articleInteractions.get(props.post.id)
  return value && !value.err ? value : undefined
})
const interactionState = computed(() => articleInteractions.stateOf(props.post.id))
function interactionCount(value: number | undefined) {
  if (value !== undefined) return value.toLocaleString('zh-CN')
  return interactionState.value === 'loading' ? '…' : '—'
}
function interactionHint(kind: 'like' | 'collect', active: boolean | undefined) {
  if (interactionState.value === 'loading') return '正在加载互动数据'
  if (!interaction.value) return '互动数据暂不可用'
  if (kind === 'like') return active ? '已点赞' : '未点赞'
  return active ? '已收藏' : '未收藏'
}
watch(
  () => props.post.cover,
  () => {
    failed.value = false
  },
)
watch(
  () => props.post.publisherId,
  (publisherId) => {
    if (publisherId) void userProfiles.resolveUser(publisherId)
  },
  { immediate: true },
)
watch(
  [() => props.post.id, () => auth.session?.accessToken, () => site.dataSource],
  () => {
    if (site.dataSource !== 'demo') articleInteractions.ensure(props.post.id, true)
  },
  { immediate: true },
)
</script>
<template>
  <article class="post-card glass-card" :class="{ 'tall-cover': !compact && index % 3 === 1, compact }">
    <RouterLink class="post-cover-link" :to="postLink" v-bind="postLinkAttrs" tabindex="-1" aria-hidden="true"
      ><img
        :src="!failed && post.cover ? post.cover : '/images/quiet-lake.svg'"
        alt=""
        width="600"
        height="360"
        loading="lazy"
        decoding="async"
        @error="failed = true" /><span v-if="post.category" class="cover-category">{{ post.category }}</span
      ><span class="cover-arrow"><ArrowUpRight :size="16" /></span
    ></RouterLink>
    <div class="post-body">
      <div class="post-tags">
        <span v-for="tag in post.tags.slice(0, 2)" :key="tag"># {{ tag }}</span
        ><span v-if="!post.tags.length"># 随手记</span>
      </div>
      <div class="post-title-row">
        <h3>
          <RouterLink :to="postLink" v-bind="postLinkAttrs">{{ post.title }}</RouterLink>
        </h3>
        <div
          v-if="interactionState === 'loading' || interaction"
          class="post-interactions"
          aria-label="文章互动数据"
        >
          <span
            class="post-interaction"
            :class="{ active: interaction?.liked }"
            :title="interactionHint('like', interaction?.liked)"
          >
            <ThumbsUp :size="13" :fill="interaction?.liked ? 'currentColor' : 'none'" />
            <b>{{ interactionCount(interaction?.likeCount) }}</b>
          </span>
          <span
            class="post-interaction"
            :class="{ active: interaction?.collected }"
            :title="interactionHint('collect', interaction?.collected)"
          >
            <Bookmark :size="13" :fill="interaction?.collected ? 'currentColor' : 'none'" />
            <b>{{ interactionCount(interaction?.collectCount) }}</b>
          </span>
          <span
            class="post-interaction"
            :title="
              interaction
                ? `浏览量 ${interaction.viewCount.toLocaleString('zh-CN')}`
                : interactionState === 'loading'
                  ? '正在加载互动数据'
                  : '互动数据暂不可用'
            "
          >
            <Eye :size="13" /><b>{{ interactionCount(interaction?.viewCount) }}</b>
          </span>
        </div>
      </div>
      <p class="post-excerpt">{{ post.excerpt }}</p>
      <div class="post-footer">
        <div class="post-footer-meta">
          <span class="post-author">
            <img
              :src="avatarFailed ? '/images/avatar.svg' : publisherAvatar"
              alt=""
              width="20"
              height="20"
              loading="lazy"
              @error="avatarFailed = true"
            />
            <span>{{ publisherName }}</span>
          </span>
          <time :datetime="post.publishedAt > 0 ? new Date(post.publishedAt).toISOString() : undefined"
            ><CalendarDays :size="11" />{{ formatDate(post.publishedAt) }}</time
          >
        </div>
        <RouterLink :to="postLink" v-bind="postLinkAttrs" tabindex="-1" aria-hidden="true"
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
  top: 12px;
  left: 12px;
  padding: 5px 10px;
  border: 1px solid rgb(255 255 255 / 68%);
  border-radius: 8px;
  color: var(--accent);
  background: rgb(255 255 255 / 58%);
  box-shadow: 0 4px 16px rgb(24 42 68 / 10%);
  backdrop-filter: blur(10px) saturate(1.1);
  font-size: 13px;
  font-weight: 650;
  line-height: 1.3;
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
.post-title-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}
.post-body h3 {
  flex: 1 1 auto;
  min-width: 0;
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
.post-interactions {
  display: flex;
  align-items: center;
  flex: 0 0 auto;
  gap: 10px;
  padding-top: 7px;
  color: var(--muted);
  font-size: 12px;
  line-height: 1.4;
}
.post-interaction {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  white-space: nowrap;
}
.post-interaction svg {
  flex: 0 0 auto;
}
.post-interaction b {
  color: var(--subtle);
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.post-interaction.active svg {
  color: #e2445f;
}
:root.dark .post-interaction.active svg {
  color: #ff8095;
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
.post-footer-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px 9px;
  min-width: 0;
}
.post-author {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 150px;
  color: var(--muted);
}
.post-author img {
  flex: none;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  object-fit: cover;
  background: var(--accent-soft);
}
.post-author span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.post-footer a {
  flex-shrink: 0;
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
  .post-title-row {
    gap: 8px;
  }
  .post-interactions {
    gap: 7px;
  }
}
.post-card.compact {
  margin-bottom: 0;
}
.compact .post-cover-link img {
  height: clamp(118px, 12vw, 205px);
}
</style>
