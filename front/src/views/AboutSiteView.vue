<script setup lang="ts">
import { ArrowUpRight, MapPin, Sparkles, UserRound } from '@lucide/vue'
import AboutPage from '@/components/common/AboutPage.vue'
import { profileLocation } from '@/utils/user'
import { useAuthStore } from '@/stores/auth'
import { useOwnerStore } from '@/stores/owner'

const auth = useAuthStore()
const owner = useOwnerStore()
void owner.load()
</script>

<template>
  <div class="stack about-site">
    <section v-if="owner.id" class="owner-card glass-card" aria-label="站主资料">
      <RouterLink
        class="owner-avatar"
        :to="{ name: 'author', params: { id: owner.id } }"
        aria-label="查看站主主页"
      >
        <img
          :src="owner.profile?.avatar || '/media/useravatar/default.jpg'"
          alt=""
          width="120"
          height="120"
        />
        <span><Sparkles :size="15" /></span>
      </RouterLink>
      <div class="owner-copy">
        <h2>
          {{ owner.profile?.username || owner.id }}
          <span class="role-badge is-owner">站主</span>
        </h2>
        <p v-if="owner.state === 'loading'">正在读取站主简介…</p>
        <p v-else-if="owner.state === 'failed'">站主简介暂时无法加载。</p>
        <p v-else>{{ owner.profile?.selfIntroduction || '站主还没有填写个人简介。' }}</p>
        <div class="owner-facts">
          <span><MapPin :size="14" />{{ profileLocation(owner.profile, auth.user) }}</span>
          <span v-if="owner.profile?.age"><UserRound :size="14" />{{ owner.profile.age }} 岁</span>
        </div>
        <div v-if="owner.profile?.selfLinks.length" class="profile-links">
          <a
            v-for="(item, index) in owner.profile.selfLinks"
            :key="index"
            :href="item.link"
            target="_blank"
            rel="noopener noreferrer"
          >
            {{ item.link_name }}<ArrowUpRight :size="12" aria-hidden="true" />
          </a>
        </div>
      </div>
      <RouterLink class="soft-button" :to="{ name: 'author', params: { id: owner.id } }">
        {{ auth.user?.id === owner.id ? '进入个人主页' : '进入站主主页' }}
        <ArrowUpRight :size="15" />
      </RouterLink>
    </section>
    <AboutPage title="关于本站" />
  </div>
</template>

<style scoped>
.about-site {
  grid-template-columns: minmax(0, 1fr);
}
.owner-card {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: clamp(20px, 3vw, 36px);
  min-height: 244px;
  padding: clamp(26px, 3.4vw, 42px);
  background:
    radial-gradient(ellipse at 0 0, color-mix(in srgb, var(--accent) 19%, transparent), transparent 48%),
    linear-gradient(110deg, var(--surface), color-mix(in srgb, var(--secondary-soft) 78%, transparent));
}
.owner-card::before,
.owner-card::after {
  content: '';
  position: absolute;
  z-index: -1;
  right: -105px;
  top: -215px;
  width: 390px;
  height: 390px;
  border: 1px solid color-mix(in srgb, var(--accent) 19%, transparent);
  border-radius: 50%;
}
.owner-card::after {
  right: -50px;
  top: -270px;
  background: color-mix(in srgb, var(--accent) 5%, transparent);
}
.owner-avatar {
  position: relative;
  padding: 6px;
  border-radius: 34%;
  background: var(--surface-solid);
  box-shadow: 0 12px 30px color-mix(in srgb, var(--accent) 18%, transparent);
}
.owner-avatar img {
  width: clamp(92px, 8vw, 120px);
  aspect-ratio: 1;
  object-fit: cover;
  border-radius: 31%;
}
.owner-avatar span {
  position: absolute;
  bottom: 4px;
  right: -3px;
  padding: 6px;
  border: 3px solid var(--surface-solid);
  border-radius: 50%;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
  color: white;
}
.owner-copy {
  overflow-wrap: anywhere;
}
.owner-copy h2,
.owner-facts {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 9px 14px;
}
.owner-copy h2 {
  font: 700 clamp(29px, 3.2vw, 42px)/1.25 var(--font-display);
}
.owner-copy p {
  margin: 9px 0 16px;
  line-height: 1.8;
  color: var(--subtle);
}
.owner-facts {
  font-size: 13px;
  color: var(--muted);
}
.owner-facts > * {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.owner-card .soft-button {
  background: var(--surface);
}
@media (max-width: 720px), (min-width: 900px) and (max-width: 1000px) {
  .owner-card {
    grid-template-columns: auto minmax(0, 1fr);
    gap: 16px;
  }
  .owner-card .soft-button {
    grid-column: 1 / -1;
    justify-self: start;
  }
}
@media (max-width: 480px) {
  .owner-card {
    grid-template-columns: minmax(0, 1fr);
    justify-items: center;
    text-align: center;
  }
  .owner-copy h2,
  .owner-facts {
    justify-content: center;
  }
  .owner-card .soft-button {
    justify-self: center;
  }
}
</style>
