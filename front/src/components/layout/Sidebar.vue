<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  ArrowUpRight,
  BookOpen,
  ChevronRight,
  Compass,
  Code2,
  Heart,
  Home,
  MapPin,
  Sparkles,
} from '@lucide/vue'
import { useRoute } from 'vue-router'
import { categoryLink } from '@/config/articles'
import { site } from '@/config/site'
import { userApi } from '@/services/api'
import type { UserInfo } from '@/services/backend'

const route = useRoute()
const owner = ref<UserInfo>()
const ownerLoading = ref(true)
const ownerFailed = ref(false)
const ownerName = computed(() => owner.value?.username || site.owner)
const ownerAvatar = computed(() => owner.value?.avatar || site.ownerAvatar)
const ownerAge = computed(() => owner.value?.age)
const ownerRoleLabel = computed(() =>
  owner.value?.role === 2 ? '超级管理员' : owner.value?.role === 1 ? '管理员' : '用户',
)
const ownerIntroduction = computed(() => {
  if (owner.value?.selfIntroduction) return owner.value.selfIntroduction
  if (ownerLoading.value) return '正在读取站主简介…'
  if (ownerFailed.value) return '站主简介暂时无法加载。'
  return '站主还没有填写个人简介。'
})
const links = [
  { label: '首页', icon: Home, to: '/', group: 'home' },
  { label: '文章', icon: BookOpen, to: categoryLink(), group: 'articles' },
  { label: '归档', icon: Compass, to: '/archive', group: 'explore' },
]

onMounted(async () => {
  try {
    owner.value = await userApi.getPublicProfile(site.ownerId)
  } catch {
    ownerFailed.value = true
  } finally {
    ownerLoading.value = false
  }
})
</script>

<template>
  <aside class="left-rail" aria-label="站主资料与快捷入口">
    <section class="owner-card glass-card">
      <div class="owner-cover" aria-hidden="true">
        <span class="cover-star star-a">✦</span>
        <span class="cover-star star-b">✧</span>
        <span class="cover-line">create · collect · breathe</span>
      </div>
      <div class="owner-body">
        <RouterLink
          :to="{ name: 'author', params: { id: site.ownerId } }"
          class="owner-avatar"
          :aria-label="`查看 ${ownerName} 的个人主页`"
        >
          <img :src="ownerAvatar" :alt="ownerName" width="94" height="94" />
          <span><Sparkles :size="13" /></span>
        </RouterLink>
        <div class="owner-copy">
          <h2>
            {{ ownerName }}<span>{{ ownerRoleLabel }}</span>
          </h2>
          <p>{{ ownerIntroduction }}</p>
          <span class="owner-location">
            <MapPin :size="12" />{{ site.location }}
            <template v-if="ownerAge !== undefined"> · {{ ownerAge }} 岁</template>
          </span>
        </div>
        <RouterLink :to="{ name: 'author', params: { id: site.ownerId } }" class="profile-button">
          进入个人主页 <ArrowUpRight :size="14" />
        </RouterLink>
        <a class="github-link" :href="site.ownerGithub" target="_blank" rel="noopener noreferrer">
          <Code2 :size="15" />
          <span>Github：<strong>https://github.com/noviterra</strong></span>
        </a>
      </div>
    </section>

    <nav class="side-nav glass-card" aria-label="小站入口">
      <h2 class="eyebrow">NAVIGATION</h2>
      <RouterLink
        v-for="link in links"
        :key="link.label"
        :to="link.to"
        :class="{ selected: (route.meta.group || route.name) === link.group }"
        ><component :is="link.icon" :size="16" /><span>{{ link.label }}</span
        ><ChevronRight :size="12"
      /></RouterLink>
      <div class="side-nav-bottom"><Heart :size="12" /> 认真记录每一次相遇</div>
    </nav>

    <section class="little-note glass-card">
      <span class="eyebrow">TODAY'S NOTE</span>
      <Sparkles :size="25" :stroke-width="1.25" />
      <p>保持好奇，<br />也保持柔软。</p>
      <span class="note-line" />
      <span class="note-caption">写给路过这里的你</span>
    </section>
  </aside>
</template>

<style scoped>
.left-rail {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.owner-card {
  overflow: hidden;
}
.owner-cover {
  position: relative;
  height: 102px;
  overflow: hidden;
  background:
    radial-gradient(circle at 25% 30%, rgba(255, 255, 255, 0.72), transparent 23%),
    linear-gradient(
      135deg,
      color-mix(in srgb, var(--accent) 62%, #cfe2ff),
      color-mix(in srgb, var(--secondary) 44%, #e8ddff)
    );
}
.owner-cover::after {
  content: '';
  position: absolute;
  width: 130px;
  height: 130px;
  right: -34px;
  bottom: -88px;
  border: 1px solid rgba(255, 255, 255, 0.48);
  border-radius: 50%;
}
.cover-star {
  position: absolute;
  color: rgba(255, 255, 255, 0.9);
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
.cover-line {
  position: absolute;
  left: 17px;
  bottom: 13px;
  color: rgba(255, 255, 255, 0.84);
  font-size: 10px;
  letter-spacing: 0.13em;
  text-transform: uppercase;
}
.owner-body {
  padding: 0 19px 20px;
  text-align: center;
}
.owner-avatar {
  position: relative;
  display: block;
  width: 92px;
  height: 92px;
  margin: -42px auto 12px;
}
.owner-avatar img {
  width: 92px;
  height: 92px;
  border: 5px solid var(--surface-solid);
  border-radius: 32%;
  object-fit: cover;
  box-shadow: 0 10px 28px color-mix(in srgb, var(--accent) 20%, transparent);
  transition: transform 0.25s ease;
}
.owner-avatar:hover img {
  transform: translateY(-2px) rotate(-1deg);
}
.owner-avatar > span {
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
.owner-copy h2 {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  margin: 0;
  font: 760 22px/1.25 var(--font-display);
}
.owner-copy h2 span {
  padding: 3px 7px;
  border-radius: 999px;
  color: var(--accent);
  background: var(--accent-soft);
  font: 650 10px/1 var(--font-sans);
}
.owner-copy p {
  margin: 11px 0 9px;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.8;
  text-wrap: balance;
}
.owner-location {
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
.github-link {
  display: flex;
  align-items: center;
  gap: 7px;
  margin-top: 12px;
  padding: 9px 10px;
  border: 1px solid var(--border);
  border-radius: 11px;
  color: var(--muted);
  text-align: left;
  font-size: 11px;
  overflow-wrap: anywhere;
}
.github-link strong {
  color: var(--ink);
  font-weight: 600;
}
.side-nav {
  padding: 18px 13px 0;
}
.side-nav h2 {
  margin: 0 9px 12px;
  color: var(--muted);
  font-size: 10px;
  letter-spacing: 0.16em;
}
.side-nav a {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 11px;
  margin-block: 3px;
  border-radius: 12px;
  color: var(--subtle);
  font-size: 14px;
}
.side-nav a svg:last-child {
  margin-left: auto;
  opacity: 0.45;
}
.side-nav a:hover {
  background: color-mix(in srgb, var(--accent-soft) 65%, transparent);
}
.side-nav a.selected {
  color: var(--accent);
  background: var(--accent-soft);
  font-weight: 700;
}
.side-nav-bottom {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 15px 0;
  margin-top: 12px;
  border-top: 1px dashed var(--border);
  color: var(--muted);
  font-size: 11px;
}
.little-note {
  position: relative;
  overflow: hidden;
  padding: 21px;
  background:
    radial-gradient(
      circle at 90% 15%,
      color-mix(in srgb, var(--secondary) 18%, transparent),
      transparent 33%
    ),
    var(--surface);
}
.little-note > svg {
  position: absolute;
  top: 34px;
  right: 21px;
  color: var(--secondary);
  animation: float-spark 5s ease-in-out infinite;
}
.little-note p {
  margin: 23px 0 14px;
  font: 650 16px/1.9 var(--font-display);
}
.note-line {
  display: block;
  width: 24px;
  height: 2px;
  margin-bottom: 10px;
  border-radius: 2px;
  background: linear-gradient(90deg, var(--accent), var(--secondary));
}
.note-caption {
  color: var(--muted);
  font-size: 11px;
}
@keyframes twinkle {
  50% {
    opacity: 0.45;
    transform: scale(0.8) rotate(12deg);
  }
}
@keyframes float-spark {
  50% {
    transform: translateY(-5px) rotate(9deg);
  }
}
@media (max-width: 899px) {
  .left-rail {
    display: none;
  }
}
</style>
