<script setup lang="ts">
import { friends } from '@/data/site-content'
import StoryHeader from '@/components/story/StoryHeader.vue'
import FriendMarquee from '@/components/story/FriendMarquee.vue'
</script>
<template>
  <div class="stack">
    <StoryHeader
      title="友链"
      label="EXPLORE / 01"
      description="走出森林，看看邻居们的风景。此处站名与标识均为展示示例，真实地址待补充。"
      image="/images/blue-coast.svg"
    />
    <FriendMarquee :friends="friends" />
    <section class="glass-card story-panel" aria-labelledby="friend-list-title">
      <h2 id="friend-list-title">邻居名录 <span class="eyebrow">示例</span></h2>
      <ul class="friend-list">
        <li v-for="friend in friends" :key="friend.id">
          <img :src="friend.logo" alt="" width="42" height="42" loading="lazy" />
          <div>
            <h3>{{ friend.name }}</h3>
            <p>{{ friend.description }}</p>
          </div>
        </li>
      </ul>
    </section>
  </div>
</template>
<style scoped>
.friend-list {
  display: grid;
  gap: 8px;
}
.friend-list li {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 0;
  border-bottom: 1px solid var(--border);
}
.friend-list h3 {
  font-weight: 650;
}
.friend-list p {
  font-size: 14px;
}
</style>
