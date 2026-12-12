<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { ArrowUpRight, ChevronDown, Menu, Mountain, X } from '@lucide/vue'
import { useRoute } from 'vue-router'
import ThemeToggle from '@/components/common/ThemeToggle.vue'
import { demoHiddenLinks, navigation } from '@/config/navigation'
import { site } from '@/config/site'
import { useAuthStore } from '@/stores/auth'
import type { NavigationEntry, NavigationItem } from '@/types/navigation'

const route = useRoute()
const auth = useAuthStore()
/** 演示数据下隐藏归档与站点助手 顶层链接和分组条目一起过滤 */
function hiddenInDemo(to: NavigationItem['to']) {
  return site.dataSource === 'demo' && typeof to === 'string' && demoHiddenLinks.includes(to)
}
const visibleNavigation = computed<readonly NavigationEntry[]>(() =>
  navigation
    .filter((entry) => entry.kind === 'group' || !hiddenInDemo(entry.to))
    .map((entry) =>
      entry.kind === 'group'
        ? { ...entry, items: entry.items.filter((item) => !hiddenInDemo(item.to)) }
        : entry,
    ),
)
const mobileOpen = ref(false)
const expanded = ref<string>()
const nav = ref<HTMLElement>()
const mobileToggle = ref<HTMLButtonElement>()
function closeNavigation() {
  expanded.value = undefined
  mobileOpen.value = false
}
function signOutAndClose() {
  auth.signOut()
  closeNavigation()
}
function toggleMobile() {
  if (mobileOpen.value) closeNavigation()
  else mobileOpen.value = true
}
function toggleGroup(id: string) {
  expanded.value = expanded.value === id ? undefined : id
}
watch(() => route.path, closeNavigation)
function outside(event: PointerEvent) {
  if (
    event.target instanceof Node &&
    !nav.value?.contains(event.target) &&
    !mobileToggle.value?.contains(event.target)
  )
    closeNavigation()
}
function escape(event: KeyboardEvent) {
  if (event.key !== 'Escape' || event.defaultPrevented) return
  if (expanded.value) {
    const trigger = nav.value?.querySelector<HTMLButtonElement>(`[aria-controls="nav-${expanded.value}"]`)
    expanded.value = undefined
    trigger?.focus()
  } else if (mobileOpen.value) {
    closeNavigation()
    mobileToggle.value?.focus()
  }
}
onMounted(() => {
  document.addEventListener('pointerdown', outside)
  document.addEventListener('keydown', escape)
})
onUnmounted(() => {
  document.removeEventListener('pointerdown', outside)
  document.removeEventListener('keydown', escape)
})
</script>

<template>
  <header class="site-header">
    <div class="header-inner">
      <RouterLink to="/" class="brand" aria-label="Noviterra 首页" @click="closeNavigation">
        <span class="brand-mark"><Mountain :size="24" :stroke-width="1.55" aria-hidden="true" /></span>
        <span class="brand-name">Noviterra <small>林间来信</small></span>
      </RouterLink>
      <nav
        id="main-nav"
        ref="nav"
        class="main-nav"
        :class="{ 'mobile-open': mobileOpen }"
        aria-label="主导航"
      >
        <template v-for="entry in visibleNavigation" :key="entry.label">
          <RouterLink
            v-if="entry.kind === 'link'"
            :to="entry.to"
            class="nav-trigger"
            :class="{ current: route.meta.group === entry.group }"
            @click="closeNavigation"
            >{{ entry.label }}</RouterLink
          >
          <div v-else class="nav-group">
            <button
              class="nav-trigger"
              type="button"
              :class="{ current: route.meta.group === entry.id }"
              :aria-expanded="expanded === entry.id"
              :aria-controls="`nav-${entry.id}`"
              @click="toggleGroup(entry.id)"
            >
              {{ entry.label }} <ChevronDown :size="14" aria-hidden="true" />
            </button>
            <div v-show="expanded === entry.id" :id="`nav-${entry.id}`" class="dropdown-panel">
              <RouterLink
                v-for="item in entry.items"
                :key="item.label"
                :to="item.to"
                @click="closeNavigation"
              >
                <span
                  ><strong>{{ item.label }}</strong
                  ><small>{{ item.description }}</small></span
                ><ArrowUpRight :size="15" aria-hidden="true" />
              </RouterLink>
            </div>
          </div>
        </template>
        <div v-if="site.dataSource !== 'demo'" class="mobile-account-links">
          <RouterLink v-if="!auth.isAuthenticated" to="/login" @click="closeNavigation"
            >登录 / 注册</RouterLink
          >
          <template v-else>
            <RouterLink to="/account" @click="closeNavigation">账号中心</RouterLink>
            <RouterLink v-if="auth.isPublisher" to="/dashboard" @click="closeNavigation">管理后台</RouterLink>
            <button type="button" @click="signOutAndClose">退出登录</button>
          </template>
        </div>
      </nav>
      <div class="header-tools">
        <span v-if="site.dataSource === 'demo'" class="demo-badge" title="文章和天气均为演示数据">演示</span>
        <RouterLink v-if="site.dataSource !== 'demo' && !auth.isAuthenticated" class="auth-link" to="/login"
          >登录 / 注册</RouterLink
        >
        <RouterLink
          v-else-if="site.dataSource !== 'demo' && auth.isAuthenticated"
          class="user-chip"
          to="/account"
        >
          <img :src="auth.user?.avatar || '/media/useravatar/default.jpg'" alt="" width="32" height="32" />
          <span>{{ auth.user?.username || '账号中心' }}</span>
        </RouterLink>
        <RouterLink v-if="site.dataSource !== 'demo' && auth.isPublisher" class="manage-link" to="/dashboard"
          >管理</RouterLink
        >
        <button
          v-if="site.dataSource !== 'demo' && auth.isAuthenticated"
          class="signout-link"
          type="button"
          @click="auth.signOut()"
        >
          退出
        </button>
        <ThemeToggle />
        <button
          ref="mobileToggle"
          type="button"
          class="icon-button mobile-menu-button"
          :aria-expanded="mobileOpen"
          aria-controls="main-nav"
          :aria-label="mobileOpen ? '收起导航' : '展开导航'"
          @click="toggleMobile"
        >
          <X v-if="mobileOpen" /><Menu v-else />
        </button>
      </div>
    </div>
  </header>
</template>

<style scoped>
.site-header {
  position: sticky;
  top: 0;
  z-index: 40;
  background: var(--chrome);
  border-bottom: 1px solid var(--border);
  box-shadow: 0 8px 32px rgb(94 83 128 / 7%);
  backdrop-filter: blur(22px) saturate(1.18);
}
.header-inner {
  max-width: 1920px;
  min-height: calc(var(--site-header-height) - 1px);
  margin: auto;
  padding: 0 clamp(18px, 3.6vw, 62px);
  display: flex;
  align-items: center;
  gap: clamp(20px, 4.5vw, 82px);
}
.brand {
  display: inline-flex;
  align-items: center;
  gap: 11px;
  flex-shrink: 0;
}
.brand-mark {
  display: grid;
  place-items: center;
  width: 41px;
  height: 41px;
  border-radius: 15px;
  color: #fff;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
  box-shadow: 0 8px 22px color-mix(in srgb, var(--accent) 22%, transparent);
}
.brand-name {
  font-family: var(--font-display);
  font-size: 25px;
  line-height: 0.95;
  letter-spacing: -0.022em;
}
.brand-name small {
  display: block;
  margin-top: 6px;
  font: 600 10px/1 var(--font-sans);
  letter-spacing: 0.26em;
  color: var(--muted);
}
.main-nav,
.header-tools {
  display: flex;
  align-items: center;
}
.main-nav {
  gap: clamp(4px, 1.5vw, 24px);
}
.header-tools {
  margin-left: auto;
  gap: 10px;
}
.nav-group {
  position: relative;
}
.nav-trigger {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  min-height: 43px;
  padding: 0 9px;
  font-size: 15px;
  font-weight: 600;
  color: var(--subtle);
  border-radius: 9px;
  white-space: nowrap;
}
.nav-trigger:hover,
.nav-trigger.current,
.nav-trigger[aria-expanded='true'] {
  background: var(--accent-soft);
  color: var(--accent);
}
.nav-trigger svg {
  transition: transform 0.2s;
}
.nav-trigger[aria-expanded='true'] svg {
  transform: rotate(180deg);
}
.dropdown-panel {
  position: absolute;
  top: calc(100% + 10px);
  left: 0;
  width: 236px;
  padding: 7px;
  border: 1px solid var(--border);
  border-radius: 17px;
  background: var(--surface-solid);
  box-shadow: var(--shadow);
  backdrop-filter: blur(20px);
}
.dropdown-panel a {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 11px;
  border-radius: 10px;
}
.dropdown-panel a:hover,
.dropdown-panel a[aria-current='page'] {
  background: var(--accent-soft);
}
.dropdown-panel strong {
  font-size: 15px;
}
.dropdown-panel small {
  display: block;
  margin-top: 2px;
  color: var(--muted);
  font-size: 12px;
}
.dropdown-panel svg,
.demo-badge {
  color: var(--accent);
}
.demo-badge {
  padding: 4px 9px;
  border-radius: 20px;
  background: var(--accent-soft);
  font-size: 12px;
  white-space: nowrap;
}
.mobile-account-links {
  display: none;
}
.auth-link,
.user-chip,
.manage-link,
.signout-link {
  border-radius: 9px;
  padding: 8px 10px;
  color: var(--accent);
  font-size: 13px;
  font-weight: 650;
  white-space: nowrap;
}
.user-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px 4px 4px;
  background: color-mix(in srgb, var(--surface-solid) 72%, transparent);
}
.user-chip img {
  border-radius: 50%;
  object-fit: cover;
  background: var(--accent-soft);
}
.auth-link {
  background: var(--accent-soft);
}
.signout-link {
  color: var(--muted);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.mobile-menu-button {
  display: none;
}
/* 导航条目变多 中等宽度先收紧字号与内边距 避免挤压右侧账号区 */
@media (max-width: 1279px) {
  .nav-trigger {
    padding: 0 7px;
    font-size: 14px;
  }
}
@media (max-width: 739px) {
  .auth-link,
  .user-chip,
  .manage-link,
  .signout-link {
    display: none;
  }
  .mobile-account-links {
    display: grid;
    gap: 2px;
    margin-top: 8px;
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }
  .mobile-account-links a,
  .mobile-account-links button {
    padding: 12px 11px;
    border-radius: 9px;
    text-align: left;
    color: var(--accent);
    font-size: 14px;
    font-weight: 650;
  }
  .mobile-account-links a:hover,
  .mobile-account-links button:hover {
    background: var(--accent-soft);
  }
  .header-inner {
    gap: 10px;
  }
  .brand-name {
    font-size: 22px;
  }
  .mobile-menu-button {
    display: inline-flex;
  }
  .main-nav {
    display: none;
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    padding: 10px 18px 15px;
    background: var(--surface-solid);
    box-shadow: var(--shadow);
    max-height: calc(100dvh - 62px);
    overflow: auto;
  }
  .main-nav.mobile-open {
    display: block;
  }
  .nav-trigger {
    width: 100%;
  }
  .dropdown-panel {
    position: static;
    width: auto;
    padding: 0 0 3px 16px;
    border: 0;
    box-shadow: none;
  }
}
</style>
