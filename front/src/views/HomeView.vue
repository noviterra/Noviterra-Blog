<script setup lang="ts">
import { ArrowUpRight, Bot, FileText, Link2 } from '@lucide/vue'
import { vReveal } from '@/composables/reveal'
import FeedbackPanel from '@/components/home/FeedbackPanel.vue'
import LatestPosts from '@/components/home/LatestPosts.vue'
import NoticeStrip from '@/components/home/NoticeStrip.vue'
import SubscribePanel from '@/components/home/SubscribePanel.vue'

/** 首页只保留内容本身：跳转入口做成与“今日，留一点空白”同风格的板块 */
const doorways = [
  {
    icon: Bot,
    title: '有什么想问的，问问助手。',
    detail: '小站写过的文章都进了它的记忆，随便说一句，它会把相近的那段文字找给你。',
    action: '去和助手聊聊',
    to: '/explore/assistant',
  },
  {
    icon: Link2,
    title: '隔壁的小岛，也值得逛逛。',
    detail: '友链里的邻居都经过审核，顺着海风过去坐坐，也许就遇见新的写法。',
    action: '去友情链接',
    to: '/explore/friends',
  },
  {
    icon: FileText,
    title: '想知道这里是怎么长成的？',
    detail: '关于本站写着这座小站的来处、边界，还有它想一直保留的样子。',
    action: '看看关于本站',
    to: '/about/site',
  },
] as const
</script>

<template>
  <div class="stack home-deck">
    <NoticeStrip />
    <div v-reveal class="doorway-grid">
      <section v-for="door in doorways" :key="door.to" class="glass-card story-panel doorway-card">
        <h2><component :is="door.icon" :size="19" aria-hidden="true" /> {{ door.title }}</h2>
        <p>{{ door.detail }}</p>
        <RouterLink class="soft-button" :to="door.to">{{ door.action }} <ArrowUpRight /></RouterLink>
      </section>
    </div>
    <div v-reveal><LatestPosts /></div>
    <section v-reveal class="glass-card story-panel closing-panel" aria-labelledby="closing-title">
      <h2 id="closing-title">今日，留一点空白。</h2>
      <p>离开屏幕一会儿，听一听窗外的声音。等你回来，这里的故事还在。</p>
      <RouterLink class="soft-button" to="/explore/feedback">给站点留言 <ArrowUpRight /></RouterLink>
    </section>
    <div v-reveal><FeedbackPanel /></div>
    <div v-reveal><SubscribePanel /></div>
  </div>
</template>

<style scoped>
.closing-panel > p {
  margin-bottom: 13px;
}
.doorway-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  align-items: stretch;
}
.doorway-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding: clamp(18px, 2.4vw, 26px);
}
.doorway-card h2 {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 6px;
  font-size: clamp(18px, 1.9vw, 22px);
  line-height: 1.5;
}
.doorway-card h2 > svg {
  color: var(--accent);
  flex: 0 0 auto;
}
.doorway-card p {
  flex: 1 1 auto;
  margin: 0 0 14px;
  font-size: 14px;
}
@media (max-width: 899px) {
  .doorway-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
