<script setup lang="ts">
import { nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowUpRight, Bot, FileText, MessageCircle } from '@lucide/vue'
import { vReveal } from '@/composables/reveal'
import ArchiveTimeline from '@/components/home/ArchiveTimeline.vue'
import FeedbackPanel from '@/components/home/FeedbackPanel.vue'
import LatestPosts from '@/components/home/LatestPosts.vue'
import NoticeStrip from '@/components/home/NoticeStrip.vue'
import SubscribePanel from '@/components/home/SubscribePanel.vue'

const route = useRoute()
let archiveRequested = route.hash === '#archive'

async function onLatestSettled() {
  if (!archiveRequested || route.hash !== '#archive') return
  archiveRequested = false
  await nextTick()
  document.getElementById('archive')?.scrollIntoView({ block: 'start' })
}

const doorways = [
  {
    icon: Bot,
    title: '有什么想问的，问问助手。',
    detail: '小站写过的文章都进了它的记忆，随便说一句，它会把相近的那段文字找给你。',
    action: '去和助手聊聊',
    to: '/explore/assistant',
  },
  {
    icon: MessageCircle,
    title: '今日，留一点空白。',
    detail: '离开屏幕一会儿，听一听窗外的声音。等你回来，这里的故事还在。',
    action: '给站点留言',
    to: '/explore/feedback',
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
    <div v-reveal><LatestPosts @settled="onLatestSettled" /></div>
    <ArchiveTimeline />
    <div v-reveal><FeedbackPanel /></div>
    <div v-reveal><SubscribePanel /></div>
  </div>
</template>

<style scoped>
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
