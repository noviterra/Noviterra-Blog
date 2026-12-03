<script setup lang="ts">
import { BookOpen, ChevronRight, Code2, Compass, Home, Leaf, MapPin, Sparkles } from '@lucide/vue'
import { useRoute } from 'vue-router'
import { categoryLink } from '@/config/articles'
import { site } from '@/config/site'
const route = useRoute()

const links = [
  { label: '林间来信', icon: Home, to: '/', group: 'home' },
  { label: '学习札记', icon: Code2, to: categoryLink(), group: 'articles' },
  { label: '附近的风景', icon: Compass, to: '/explore/friends', group: 'explore' },
]
</script>
<template>
  <aside class="left-rail" aria-label="个人资料与分类">
    <section class="profile-card glass-card">
      <div class="profile-cover" aria-hidden="true"><span>stay curious, stay gentle.</span></div>
      <div class="profile-body">
        <div class="avatar-wrap">
          <img src="/images/avatar.svg" width="86" height="86" alt="小站作者的插画头像" /><span
            class="avatar-leaf"
            aria-hidden="true"
            ><Leaf :size="13"
          /></span>
        </div>
        <div class="profile-intro">
          <h2>{{ site.owner }}<Sparkles :size="14" aria-hidden="true" /></h2>
          <span class="profile-role">写代码，也写生活。</span>
          <p>{{ site.description }}</p>
          <span class="location"><MapPin :size="11" />{{ site.location }}</span>
        </div>
        <RouterLink to="/about/me" class="profile-button"
          >很高兴遇见你 <ChevronRight :size="13"
        /></RouterLink>
      </div>
    </section>
    <nav class="side-nav glass-card" aria-label="小站入口">
      <h2 class="eyebrow">MY LITTLE WORLD</h2>
      <RouterLink
        v-for="link in links"
        :key="link.label"
        :to="link.to"
        :class="{ selected: (route.meta.group || route.name) === link.group }"
        ><component :is="link.icon" :size="16" /><span>{{ link.label }}</span
        ><ChevronRight :size="12"
      /></RouterLink>
      <div class="side-nav-bottom"><BookOpen :size="12" /> 每一次记录，都有意义</div>
    </nav>
    <section class="little-note glass-card">
      <span class="eyebrow">A LITTLE REMINDER</span><Leaf :size="24" :stroke-width="1.2" />
      <p>不必行色匆匆，<br />也可以慢慢抵达。</p>
      <span class="note-line" /><span class="note-caption">送给路过这里的你</span>
    </section>
  </aside>
</template>
<style scoped>
.left-rail {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 21px;
}
.profile-card {
  overflow: hidden;
}
.profile-cover {
  height: 94px;
  background:
    linear-gradient(0deg, #35526b26, #35526b16),
    url('/images/forest-960.webp') center 62% / cover;
  padding: 15px;
  display: flex;
  align-items: flex-start;
  justify-content: center;
}
.profile-cover span {
  font-family: Georgia, serif;
  font-style: italic;
  font-size: 13px;
  color: #ffffed;
  text-shadow: 0 1px 5px #1d334877;
  letter-spacing: 0.02em;
}
.profile-body {
  padding: 0 20px 21px;
  text-align: center;
}
.avatar-wrap {
  width: 82px;
  height: 82px;
  position: relative;
  margin: -38px auto 12px;
}
.avatar-wrap img {
  border: 5px solid var(--surface-solid);
  border-radius: 50%;
  width: 82px;
  height: 82px;
}
.avatar-leaf {
  position: absolute;
  right: -1px;
  bottom: 5px;
  width: 23px;
  height: 23px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background: var(--accent);
  color: var(--surface-solid);
  border: 2px solid var(--surface-solid);
}
.profile-intro h2 {
  margin: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-size: 21px;
  font-family: Georgia, serif;
}
.profile-intro h2 svg {
  color: var(--sand);
}
.profile-role {
  font-size: 13px;
  color: var(--subtle);
  display: block;
  margin-top: 7px;
}
.profile-intro p {
  font-size: 13px;
  color: var(--muted);
  line-height: 1.9;
  margin: 14px 0 11px;
  text-wrap: balance;
}
.location {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  font-size: 12px;
  color: var(--muted);
}
.profile-button {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 17px;
  padding: 10px;
  border-radius: 9px;
  color: var(--accent);
  background: var(--accent-soft);
  font-size: 13px;
  transition: filter 0.2s;
}
.profile-button:hover {
  filter: brightness(0.96);
}
.side-nav {
  padding: 20px 13px 0;
}
.side-nav h2 {
  margin: 0 8px 15px;
  font-size: 11px;
  letter-spacing: 0.14em;
  color: var(--muted);
  font-weight: 500;
}
.side-nav a {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 12px 11px;
  margin-block: 4px;
  font-size: 14px;
  border-radius: 9px;
  color: var(--subtle);
}
.side-nav a svg:last-child {
  margin-left: auto;
  opacity: 0.6;
}
.side-nav a:hover {
  background: var(--accent-soft);
}
.side-nav a.selected {
  color: var(--accent);
  background: var(--accent-soft);
  font-weight: 600;
}
.side-nav-bottom {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-size: 12px;
  color: var(--muted);
  padding: 17px 0;
  border-top: 1px dashed var(--border);
  margin-top: 15px;
}
.little-note {
  padding: 23px 22px;
  position: relative;
  overflow: hidden;
}
.little-note .eyebrow {
  font-size: 8px;
  color: var(--muted);
}
.little-note > svg {
  position: absolute;
  top: 37px;
  right: 23px;
  color: var(--accent);
  transform: rotate(-25deg);
  animation: float-leaf 6s ease-in-out infinite;
}
.little-note p {
  font-size: 15px;
  line-height: 2;
  font-weight: 500;
  margin: 23px 0 15px;
}
.note-line {
  width: 24px;
  height: 1px;
  display: block;
  background: var(--accent);
  margin-bottom: 12px;
  opacity: 0.5;
}
.note-caption {
  color: var(--muted);
  font-size: 12px;
}
@media (max-width: 899px) {
  .left-rail {
    display: none;
  }
}
</style>
