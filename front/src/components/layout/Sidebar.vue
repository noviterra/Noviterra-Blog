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
    <ProfileCard v-else-if="!auth.isAuthenticated && site.dataSource !== 'demo'" guest>
      <h2 class="guest-title">HI！请登录</h2>
      <div class="guest-actions">
        <RouterLink :to="{ name: 'login', query: { redirect } }">
          <LogIn :size="15" aria-hidden="true" />登录
        </RouterLink>
        <RouterLink class="register" :to="{ name: 'login', query: { mode: 'register', redirect } }">
          <UserRoundPlus :size="15" aria-hidden="true" />注册
        </RouterLink>
      </div>
    </ProfileCard>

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
.guest-title {
  margin: 0 0 15px;
  font: 600 17px/1.5 var(--font-display);
}
.guest-actions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
.guest-actions a {
  --button-color: var(--accent);
  --button-bg: var(--accent-soft);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding-block: 9px;
  border: 1px solid color-mix(in srgb, var(--button-color) 18%, transparent);
  border-radius: 12px;
  font-size: 13px;
  font-weight: 700;
  color: var(--button-color);
  background: color-mix(in srgb, var(--button-bg) 78%, transparent);
  backdrop-filter: blur(10px);
  transition:
    background-color 0.2s,
    border-color 0.2s;
}
.guest-actions .register {
  --button-color: var(--owner);
  --button-bg: color-mix(in srgb, #ffda57 20%, var(--owner-soft));
}
.guest-actions a:hover,
.guest-actions a:focus-visible {
  background: var(--button-bg);
  border-color: color-mix(in srgb, var(--button-color) 40%, transparent);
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
