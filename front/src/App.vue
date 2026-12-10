<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import AppHeader from '@/components/layout/AppHeader.vue'
import Sidebar from '@/components/layout/Sidebar.vue'
import ArticleTocSidebar from '@/components/posts/ArticleTocSidebar.vue'
import WidgetSidebar from '@/components/layout/WidgetSidebar.vue'
import BackToTop from '@/components/common/BackToTop.vue'
import { useThemeStore } from '@/stores/theme'
import { useAuthStore } from '@/stores/auth'
const theme = useThemeStore()
const auth = useAuthStore()
const route = useRoute()
const narrativeLayout = computed(() => route.meta.group === 'about')
const dashboardLayout = computed(() => route.meta.dashboard === true)
const homeLayout = computed(() => route.name === 'home')
const postLayout = computed(() => route.name === 'post')
let dispose: (() => void) | undefined
onMounted(() => {
  dispose = theme.initialize()
  void auth.initialize()
})
onUnmounted(() => dispose?.())
</script>

<template>
  <a class="skip-link" href="#main-content">跳到主要内容</a>
  <AppHeader />
  <RouterView name="intro" />
  <div
    class="site-layout"
    :class="{
      'narrative-layout': narrativeLayout,
      'dashboard-layout': dashboardLayout,
      'home-layout': homeLayout,
    }"
  >
    <ArticleTocSidebar v-if="postLayout && !narrativeLayout && !dashboardLayout" />
    <Sidebar v-else-if="!narrativeLayout && !dashboardLayout" />
    <main id="main-content" class="page-content" tabindex="-1">
      <RouterView />
    </main>
    <WidgetSidebar v-if="!narrativeLayout && !dashboardLayout" />
  </div>
  <footer v-if="!dashboardLayout" class="site-footer" :class="{ 'narrative-footer': narrativeLayout }">
    <span
      >© {{ new Date().getFullYear() }} Noviterra <span class="footer-dot">·</span> 一隅天地，万物可爱。</span
    >
    <button
      v-if="theme.preference !== 'system'"
      type="button"
      class="footer-theme"
      @click="theme.setPreference('system')"
    >
      主题跟随系统
    </button>
  </footer>
  <BackToTop v-if="!narrativeLayout && !dashboardLayout" />
</template>

<style scoped>
.site-layout {
  display: grid;
  grid-template-columns: 236px minmax(0, 1fr) 258px;
  align-items: start;
  gap: 24px;
  width: 100%;
  margin: 0 auto;
  padding: 28px clamp(20px, 3vw, 54px) 36px;
  min-height: calc(100svh - 146px);
}
.site-footer {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  max-width: 1920px;
  margin: auto;
  padding: 4px 38px 25px;
  font-size: 13px;
  color: var(--muted);
}
.footer-dot {
  padding: 0 7px;
}
.footer-theme {
  text-decoration: underline;
  text-underline-offset: 4px;
  white-space: nowrap;
}
@media (min-width: 1700px) {
  .site-layout {
    grid-template-columns: 258px minmax(0, 1fr) 280px;
    gap: 28px;
    padding-inline: 42px;
  }
}
@media (max-width: 1279px) {
  .site-layout {
    grid-template-columns: 210px minmax(0, 1fr);
    gap: 22px;
    padding-inline: 26px;
  }
}
@media (max-width: 899px) {
  .site-layout {
    grid-template-columns: minmax(0, 1fr);
    padding: 20px 24px 28px;
  }
}
@media (max-width: 639px) {
  .site-layout {
    padding: 16px 16px 24px;
    gap: 18px;
  }
  .site-footer {
    padding-inline: 19px;
    font-size: 12px;
  }
}
.site-layout.narrative-layout {
  display: block;
  width: 100%;
  min-height: calc(100svh - var(--site-header-height));
  padding: 0;
}
.site-layout.dashboard-layout {
  display: block;
  width: 100%;
  height: calc(100svh - var(--site-header-height));
  min-height: 0;
  overflow: hidden;
  padding: 18px clamp(14px, 2vw, 28px) 26px;
}
.site-layout.dashboard-layout .page-content {
  height: 100%;
  min-height: 0;
  overflow: hidden;
}
@media (max-width: 639px) {
  .site-layout.dashboard-layout,
  .site-layout.dashboard-layout .page-content {
    height: auto;
    overflow: visible;
  }
}
.site-layout.home-layout {
  background: var(--background);
}
.site-footer.narrative-footer {
  max-width: none;
  padding-block-start: 12px;
  color: var(--muted);
  text-shadow: none;
  background: color-mix(in srgb, var(--surface-solid) 66%, transparent);
}
</style>
