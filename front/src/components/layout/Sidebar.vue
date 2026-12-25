<script setup lang="ts">
import { computed } from 'vue'
import {
  BookOpen,
  Bot,
  ChevronRight,
  Heart,
  Home,
  Link2,
  LogIn,
  MessageCircle,
  UserRoundPlus,
} from '@lucide/vue'
import { useRoute } from 'vue-router'
import ProfileCard from '@/components/common/ProfileCard.vue'
import { categoryLink } from '@/config/articles'
import { site } from '@/config/site'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const auth = useAuthStore()
const redirect = computed(() => (route.name === 'login' ? route.query.redirect : route.fullPath))
const links = [
  { label: '首页', icon: Home, to: '/', group: 'home' },
  { label: '文章', icon: BookOpen, to: categoryLink(), group: 'articles' },
  { label: '留言', icon: MessageCircle, to: '/explore/feedback', group: 'feedback' },
  { label: 'AI 助手', icon: Bot, to: '/explore/assistant', group: 'assistant' },
  { label: '友链', icon: Link2, to: '/explore/friends', group: 'friends' },
]
</script>

<template>
  <aside class="left-rail" aria-label="个人资料与快捷入口">
    <ProfileCard v-if="auth.isAuthenticated && auth.user" :user-id="auth.user.id" :profile="auth.user" />
    <section
      v-else-if="!auth.isAuthenticated && site.dataSource !== 'demo'"
      class="guest-card glass-card"
      aria-label="访客入口"
    >
      <div class="guest-cover" aria-hidden="true"></div>
      <img class="guest-avatar" src="/images/avatar.svg" alt="" width="78" height="78" />
      <h2>HI！请登录</h2>
      <div class="guest-actions">
        <RouterLink :to="{ name: 'login', query: { redirect } }">
          <LogIn :size="15" aria-hidden="true" />登录
        </RouterLink>
        <RouterLink :to="{ name: 'login', query: { mode: 'register', redirect } }">
          <UserRoundPlus :size="15" aria-hidden="true" />注册
        </RouterLink>
      </div>
    </section>

    <nav class="side-nav glass-card" aria-label="小站入口">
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
  </aside>
</template>

<style scoped>
.left-rail {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.guest-card {
  overflow: hidden;
  text-align: center;
}
.guest-cover {
  position: relative;
  overflow: hidden;
  height: 122px;
  background:
    radial-gradient(circle at 16% 30%, #fff 0.8px, transparent 1.5px),
    radial-gradient(circle at 74% 15%, #dbeafe 0.7px, transparent 1.4px),
    radial-gradient(circle at 87% 49%, #fff 1px, transparent 2px),
    linear-gradient(165deg, #060f24, #142f57 70%, #4885b9);
}
.guest-cover::after {
  content: '';
  position: absolute;
  inset: 54% -45% auto -55%;
  height: 175%;
  transform: rotate(8deg);
  border-radius: 50%;
  background:
    var(--site-cover-image) center 42% / cover,
    #5d9acb;
  box-shadow:
    0 -3px 12px #a0dfff,
    inset 0 5px 12px #e1f5ff;
}
.guest-avatar {
  position: relative;
  margin: -39px auto 0;
  border: 5px solid var(--surface-solid);
  border-radius: 50%;
  background: var(--surface-solid);
}
.guest-card h2 {
  margin: 14px 0 20px;
  font: 600 17px/1.5 var(--font-display);
}
.guest-actions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  padding: 0 17px 23px;
}
.guest-actions a {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding-block: 10px;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 700;
  color: white;
  background: linear-gradient(120deg, #408ae3, #3665d4);
}
.guest-actions a:last-child {
  background: linear-gradient(120deg, #ec883f, #d35a24);
}
.guest-actions a:hover {
  filter: brightness(1.08);
}
.side-nav {
  padding: 18px 13px 0;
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
  font-size: 12px;
}
@media (max-width: 899px) {
  .left-rail {
    display: none;
  }
}
</style>
