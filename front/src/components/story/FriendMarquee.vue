<script setup lang="ts">
import { UsersRound } from '@lucide/vue'
import type { FriendSite } from '@/types/blog'

defineProps<{ friends: readonly FriendSite[] }>()
</script>

<template>
  <section class="glass-card marquee-card" aria-labelledby="friends-marquee-title">
    <div class="marquee-heading">
      <div class="marquee-title">
        <h1 id="friends-marquee-title">远方的来客</h1>
        <span class="friend-count"
          ><UsersRound :size="15" aria-hidden="true" />{{ friends.length }} 个链接</span
        >
      </div>
      <slot />
    </div>
    <!-- 两段相同的轨道首尾相接，跑马灯持续向前不再暂停；下方名录才是可聚焦的正式列表。 -->
    <div v-if="friends.length" class="marquee-window" aria-hidden="true">
      <div class="marquee-track">
        <div v-for="copy in 2" :key="copy" class="marquee-segment">
          <div v-for="friend in friends" :key="friend.id" class="marquee-logo">
            <img
              :src="friend.logo || '/images/avatar.svg'"
              :alt="friend.name + ' Logo'"
              width="96"
              height="48"
              decoding="async"
            /><span>{{ friend.name }}</span>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.marquee-card {
  padding: 20px 0;
}
.marquee-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding-inline: clamp(14px, 3vw, 32px);
}
.marquee-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 9px 12px;
}
h1 {
  margin: 0;
  font: 700 clamp(20px, 2.7vw, 29px)/1.4 var(--font-display);
}
.friend-count {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 10px;
  border-radius: 999px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 13px;
}
.marquee-window {
  margin-top: 17px;
  overflow: hidden;
  container-type: inline-size;
  mask-image: linear-gradient(90deg, transparent, black 6% 94%, transparent);
}
.marquee-track {
  display: flex;
  width: max-content;
  animation: pass-by 31s linear infinite;
}
.marquee-segment {
  display: flex;
  padding-right: 12px;
  gap: 12px;
  min-width: 100cqw;
  justify-content: space-around;
}
.marquee-logo {
  width: 10.2rem;
  min-height: 88px;
  padding: 12px 7px;
  display: grid;
  justify-items: center;
  gap: 6px;
  color: var(--subtle);
  background: var(--surface-solid);
  border: 1px solid var(--border);
  border-radius: 15px;
  font-size: 13px;
}
.marquee-logo img {
  width: 96px;
  height: 48px;
  padding: 4px;
  border-radius: 9px;
  object-fit: contain;
  background: color-mix(in srgb, var(--surface-solid) 88%, transparent);
}
@keyframes pass-by {
  to {
    transform: translateX(-50%);
  }
}
@media (prefers-reduced-motion: reduce) {
  .marquee-window {
    overflow: visible;
    mask-image: none;
  }
  .marquee-track {
    width: auto;
    animation: none;
  }
  .marquee-segment {
    flex-wrap: wrap;
    padding: 0 14px;
  }
  .marquee-segment + .marquee-segment {
    display: none;
  }
}
</style>
