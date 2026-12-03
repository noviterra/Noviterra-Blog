<script setup lang="ts">
import { ArrowUpRight, Feather } from '@lucide/vue'
import { categoryLink } from '@/config/articles'
import { vReveal } from '@/composables/reveal'
import LatestPosts from '@/components/home/LatestPosts.vue'
import NoticeStrip from '@/components/home/NoticeStrip.vue'

const paths = [
  {
    label: '读一些文章',
    note: '01 / NOTEBOOK',
    detail: '打开学习札记，拾起一个新想法。',
    image: '/images/desk-notes.svg',
    to: categoryLink(),
  },
  {
    label: '拜访邻居',
    note: '02 / ELSEWHERE',
    detail: '从友链出发，遇到另一片天地。',
    image: '/images/blue-coast.svg',
    to: '/explore/friends',
  },
  {
    label: '认识这座小站',
    note: '03 / THE STUDIO',
    detail: '看看 Noviterra 是如何长成的。',
    image: '/images/cloud-house.svg',
    to: '/about/site',
  },
] as const
</script>

<template>
  <div class="stack home-deck">
    <section v-reveal aria-labelledby="trail-title" class="glass-card trail-panel">
      <div class="trail-heading">
        <div>
          <span class="eyebrow">THE FIRST CLEARING</span>
          <h2 id="trail-title">林间小径</h2>
        </div>
        <p>选一条喜欢的路，慢慢逛。</p>
      </div>
      <div class="trail-grid">
        <RouterLink v-for="path in paths" :key="path.label" :to="path.to" class="trail-card">
          <img :src="path.image" alt="" width="600" height="350" loading="lazy" decoding="async" />
          <div class="trail-copy">
            <small>{{ path.note }}</small><strong>{{ path.label }} <ArrowUpRight :size="17" /></strong
            ><span>{{ path.detail }}</span>
          </div>
        </RouterLink>
      </div>
    </section>
    <div v-reveal><LatestPosts /></div>
    <section v-reveal class="glass-card story-panel closing-panel" aria-labelledby="closing-title">
      <span class="eyebrow"><Feather :size="15" /> A POSTCARD FOR YOU</span>
      <h2 id="closing-title">今日，留一点空白。</h2>
      <p>离开屏幕一会儿，听一听窗外的声音。等你回来，这里的故事还在。</p>
      <NoticeStrip />
      <RouterLink class="soft-button" to="/explore/feedback">说说你的感受 <ArrowUpRight /></RouterLink>
    </section>
  </div>
</template>

<style scoped>
.trail-panel {
  padding: clamp(16px, 2.5vw, 28px);
}
.trail-heading {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 17px;
}
.trail-heading h2 {
  font-family: var(--font-display);
  font-size: clamp(26px, 3.35vw, 37px);
  font-weight: 700;
  margin-top: 2px;
}
.trail-heading p {
  font-size: 14px;
  color: var(--muted);
  margin: 0 0 5px;
}
.trail-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}
.trail-card {
  position: relative;
  isolation: isolate;
  display: flex;
  align-items: end;
  border-radius: 15px;
  overflow: hidden;
  min-height: 160px;
  background: #38586a;
  color: #fff9eb;
}
.trail-card::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(0deg, #1b2c39f2, #1b2c3985 49%, #24344920);
  z-index: -1;
}
.trail-card img {
  z-index: -2;
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.45s;
}
.trail-card:hover img {
  transform: scale(1.07);
}
.trail-copy {
  display: grid;
  padding: 14px 12px;
  gap: 4px;
}
.trail-copy strong {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 17px;
}
.trail-copy small {
  font-size: 10px;
  letter-spacing: 0.15em;
  color: #ffdfb2;
}
.trail-copy > span {
  font-size: 13px;
}
.closing-panel .eyebrow {
  display: flex;
  align-items: center;
  gap: 7px;
  margin-bottom: 10px;
}
.closing-panel > p {
  margin-bottom: 13px;
}
@media (max-width: 649px) {
  .trail-heading {
    display: block;
  }
  .trail-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .trail-card {
    min-height: 137px;
  }
  .trail-copy {
    padding: 14px 16px;
  }
}
</style>
