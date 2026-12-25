<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppHeader from '@/components/layout/AppHeader.vue'
import Sidebar from '@/components/layout/Sidebar.vue'
import ArticleTocSidebar from '@/components/posts/ArticleTocSidebar.vue'
import WidgetSidebar from '@/components/layout/WidgetSidebar.vue'
import AuthorCard from '@/components/posts/AuthorCard.vue'
import BackToTop from '@/components/common/BackToTop.vue'
import ToastStack from '@/components/common/ToastStack.vue'
import { useThemeStore } from '@/stores/theme'
import { useAuthStore } from '@/stores/auth'
import { useReadingStore } from '@/stores/reading'
const theme = useThemeStore()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const reading = useReadingStore()
const routeReady = ref(false)
const dashboardLayout = computed(() => route.meta.dashboard === true)
const postLayout = computed(() => route.name === 'post')
/** 友链跳转动画页铺满整个视口，不套用小站的常规外壳 */
const bareLayout = computed(() => route.meta.bare === true)
/** 详情页左栏展示本文作者和推荐阅读。 */
const showAuthorRail = computed(() => postLayout.value && Boolean(reading.publisherId))
let dispose: (() => void) | undefined
onMounted(() => {
  dispose = theme.initialize()
  void auth.initialize()
  void router.isReady().then(() => {
    routeReady.value = true
  })
})
onUnmounted(() => dispose?.())
</script>

<template>
  <div v-if="!routeReady" class="route-pending" aria-hidden="true" />
  <RouterView v-else-if="bareLayout" />
  <template v-else>
    <a class="skip-link" href="#main-content">跳到主要内容</a>
    <AppHeader />
    <div
      class="site-layout"
      :class="{ 'dashboard-layout': dashboardLayout, 'author-layout': showAuthorRail }"
    >
      <AuthorCard v-if="showAuthorRail" />
      <Sidebar v-else-if="!dashboardLayout" />
      <main id="main-content" class="page-content" tabindex="-1">
        <RouterView />
      </main>
      <ArticleTocSidebar v-if="postLayout && !dashboardLayout" />
      <WidgetSidebar v-else-if="!dashboardLayout" />
    </div>
    <footer v-if="!dashboardLayout && theme.preference !== 'system'" class="site-footer">
      <button type="button" class="footer-theme" @click="theme.setPreference('system')">主题跟随系统</button>
    </footer>
    <BackToTop v-if="!dashboardLayout" />
  </template>
  <!-- 执行结果提示 任何页面都固定出现在右下角 -->
  <ToastStack />
</template>

<style scoped>
.route-pending {
  min-height: 100svh;
}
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
@media (min-width: 900px) and (max-width: 1279px) {
  .author-layout {
    grid-template-rows: auto 1fr;
  }
  .author-layout .page-content {
    grid-area: 1 / 2 / 3 / 3;
  }
  .author-layout .side-rail {
    grid-area: 1 / 1;
    position: static;
  }
  .author-layout .author-rail {
    grid-area: 2 / 1;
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

.site-layout.dashboard-layout {
  display: block;
  width: 100%;
  height: calc(100svh - var(--site-header-height));
  min-height: 0;
  overflow: hidden;
  /* 后台占满导航栏以下的全部界面 不再留四周空白 */
  padding: 0;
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
</style>
