<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import SiteBackdrop from '@/components/layout/SiteBackdrop.vue'
import AppHeader from '@/components/layout/AppHeader.vue'
import Sidebar from '@/components/layout/Sidebar.vue'
import WidgetSidebar from '@/components/layout/WidgetSidebar.vue'
import BackToTop from '@/components/common/BackToTop.vue'
import { useThemeStore } from '@/stores/theme'
import { useAuthStore } from '@/stores/auth'
const theme = useThemeStore()
const auth = useAuthStore()
const route = useRoute()
const narrativeLayout = computed(() => route.meta.group === 'about')
let dispose: (() => void) | undefined
onMounted(() => {
  dispose = theme.initialize()
  void auth.initialize()
})
onUnmounted(() => dispose?.())
</script>

<template>
  <a class="skip-link" href="#main-content">跳到主要内容</a>
  <SiteBackdrop />
  <AppHeader />
  <RouterView name="intro" />
  <div class="site-layout" :class="{ 'narrative-layout': narrativeLayout }">
    <Sidebar v-if="!narrativeLayout" />
    <main id="main-content" class="page-content" tabindex="-1">
      <RouterView />
    </main>
    <WidgetSidebar v-if="!narrativeLayout" />
  </div>
  <footer class="site-footer" :class="{ 'narrative-footer': narrativeLayout }">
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
  <BackToTop v-if="!narrativeLayout" />
</template>

<style scoped>
.site-layout {
  display: grid;
  grid-template-columns: 236px minmax(0, 1fr) 258px;
  align-items: start;
  gap: 24px;
  width: min(100%, 1920px);
  margin: 0 auto;
  padding: 30px 36px 36px;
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
  color: #fffaf1;
  text-shadow:
    0 1px 6px #101920,
    0 1px 15px #101920;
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
.site-footer.narrative-footer {
  max-width: none;
  padding-block-start: 12px;
  color: var(--muted);
  text-shadow: none;
  background: color-mix(in srgb, var(--surface-solid) 66%, transparent);
}
</style>
