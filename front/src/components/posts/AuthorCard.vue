<script setup lang="ts">
import { computed } from 'vue'
import { ArrowUpRight, MapPin, PenLine, Sparkles } from '@lucide/vue'
import { site } from '@/config/site'
import { useReadingStore } from '@/stores/reading'
import { userRoleLabel, userRoleTone } from '@/utils/user'

/** 详情页右侧的作者卡片 取代天气/日历/标签小组件 */
const reading = useReadingStore()
const author = computed(() => reading.author)
const name = computed(() => author.value?.username || reading.publisherId || '本文作者')
const avatar = computed(() => author.value?.avatar || '/images/avatar.svg')
const roleLabel = computed(() => userRoleLabel(author.value?.role))
const roleTone = computed(() => userRoleTone(author.value?.role))
const age = computed(() => author.value?.age)
const introduction = computed(() => {
  if (author.value?.selfIntroduction) return author.value.selfIntroduction
  if (reading.authorLoading) return '正在读取作者资料…'
  if (reading.authorFailed) return '作者资料暂时无法加载。'
  return '这位作者还没有留下简介。'
})
</script>

<template>
  <aside class="author-rail" aria-label="作者信息">
    <section class="author-card glass-card">
      <div class="author-cover" aria-hidden="true">
        <span class="cover-star star-a">✦</span>
        <span class="cover-star star-b">✧</span>
        <span class="cover-tag"><PenLine :size="12" /> 本文作者</span>
      </div>
      <div class="author-body">
        <RouterLink
          v-if="author"
          :to="{ name: 'author', params: { id: author.id } }"
          class="author-avatar"
          :aria-label="'查看 ' + name + ' 的个人主页'"
        >
          <img :src="avatar" :alt="name" width="92" height="92" />
          <span><Sparkles :size="13" /></span>
        </RouterLink>
        <div v-else class="author-avatar is-plain">
          <img :src="avatar" :alt="name" width="92" height="92" />
          <span><Sparkles :size="13" /></span>
        </div>
        <div class="author-copy">
          <h2>
            {{ name }}
            <span class="role-badge author-badge">作者</span>
            <span v-if="author" class="role-badge" :class="'is-' + roleTone">{{ roleLabel }}</span>
          </h2>
          <p>{{ introduction }}</p>
          <span class="author-meta">
            <MapPin :size="12" />{{ site.location }}
            <template v-if="age !== undefined"> · {{ age }} 岁</template>
          </span>
        </div>
        <RouterLink v-if="author" :to="{ name: 'author', params: { id: author.id } }" class="profile-button">
          进入个人主页 <ArrowUpRight :size="14" />
        </RouterLink>
      </div>
    </section>
  </aside>
</template>

<style scoped>
.author-rail {
  /* 与文章目录一样吸顶 读到哪儿都能看到作者 */
  position: sticky;
  top: calc(var(--site-header-height) + 22px);
  align-self: start;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 21px;
}
.author-card {
  overflow: hidden;
}
.author-cover {
  position: relative;
  height: 102px;
  overflow: hidden;
  background:
    radial-gradient(circle at 25% 30%, rgb(255 255 255 / 72%), transparent 23%),
    linear-gradient(
      135deg,
      color-mix(in srgb, var(--accent) 62%, #cfe2ff),
      color-mix(in srgb, var(--secondary) 44%, #e8ddff)
    );
}
.author-cover::after {
  content: '';
  position: absolute;
  width: 130px;
  height: 130px;
  right: -34px;
  bottom: -88px;
  border: 1px solid rgb(255 255 255 / 48%);
  border-radius: 50%;
}
.cover-star {
  position: absolute;
  color: rgb(255 255 255 / 90%);
  animation: twinkle 3.8s ease-in-out infinite;
}
.star-a {
  top: 17px;
  right: 29px;
  font-size: 24px;
}
.star-b {
  top: 53px;
  right: 67px;
  font-size: 13px;
  animation-delay: 1.2s;
}
.cover-tag {
  position: absolute;
  left: 14px;
  /* 放在左上角 避免被下移的头像压住 */
  top: 14px;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border: 1px solid rgb(255 255 255 / 46%);
  border-radius: 999px;
  color: #fff;
  background: rgb(23 41 66 / 42%);
  font-size: 12px;
  letter-spacing: 0.06em;
  backdrop-filter: blur(6px);
}
.author-body {
  padding: 0 19px 20px;
  text-align: center;
}
.author-avatar {
  position: relative;
  display: block;
  width: 92px;
  height: 92px;
  margin: -42px auto 12px;
}
.author-avatar img {
  width: 92px;
  height: 92px;
  border: 5px solid var(--surface-solid);
  border-radius: 32%;
  object-fit: cover;
  box-shadow: 0 10px 28px color-mix(in srgb, var(--accent) 20%, transparent);
  transition: transform 0.25s ease;
}
.author-avatar:hover img {
  transform: translateY(-2px) rotate(-1deg);
}
.author-avatar > span {
  position: absolute;
  right: -5px;
  bottom: 4px;
  display: grid;
  place-items: center;
  width: 27px;
  height: 27px;
  border: 3px solid var(--surface-solid);
  border-radius: 50%;
  color: #fff;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
}
.author-copy h2 {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 7px;
  margin: 0;
  font: 760 21px/1.35 var(--font-display);
}
.author-badge {
  color: var(--accent);
  background: var(--accent-soft);
  border-color: color-mix(in srgb, var(--accent) 24%, transparent);
}
.author-copy p {
  margin: 11px 0 9px;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.8;
  text-wrap: pretty;
}
.author-meta {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--muted);
  font-size: 12px;
}
.profile-button {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 7px;
  margin-top: 15px;
  padding: 10px;
  border-radius: 12px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 13px;
  font-weight: 700;
}
@keyframes twinkle {
  50% {
    opacity: 0.45;
    transform: scale(0.8) rotate(12deg);
  }
}
@media (max-width: 1279px) {
  .author-rail {
    display: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .cover-star {
    animation: none;
  }
}
</style>
