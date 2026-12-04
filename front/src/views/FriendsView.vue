<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { friends } from '@/data/site-content'
import StoryHeader from '@/components/story/StoryHeader.vue'
import FriendMarquee from '@/components/story/FriendMarquee.vue'
import { siteApi } from '@/services/api'
import { backendMessage } from '@/services/backend'
import { errorMessage } from '@/services/http'
import { useAuthStore } from '@/stores/auth'
import { site } from '@/config/site'

const auth = useAuthStore()
const link = ref('')
const linkName = ref('')
const logo = ref('')
const description = ref('')
const email = ref('')
const busy = ref(false)
const error = ref('')
const notice = ref('')
watch(
  () => auth.user,
  (user) => {
    if (user && !email.value) email.value = user.email
  },
  { immediate: true },
)
onMounted(() => {
  if (auth.isAuthenticated && !auth.user) void auth.loadUser().catch(() => undefined)
})
async function apply() {
  error.value = ''
  notice.value = ''
  if (!auth.isAuthenticated) {
    error.value = '请先登录，再提交友链申请。'
    return
  }
  if (linkName.value.trim().length > 10) {
    error.value = '站点名称最多 10 个字符。'
    return
  }
  if (logo.value.trim().length > 20) {
    error.value = 'Logo 标识最多 20 个字符。'
    return
  }
  if (description.value.trim().length > 30) {
    error.value = '站点简介最多 30 个字符。'
    return
  }
  busy.value = true
  try {
    const raw = await siteApi.applyFriendLink({
      request_info: {
        link: link.value.trim(),
        link_name: linkName.value.trim(),
        link_logo: logo.value.trim(),
        self_information: description.value.trim(),
      },
      email: email.value.trim(),
    })
    notice.value = backendMessage(raw, '友链申请已提交。')
    link.value = ''
    linkName.value = ''
    logo.value = ''
    description.value = ''
  } catch (cause) {
    error.value = errorMessage(cause)
  } finally {
    busy.value = false
  }
}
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
    <section
      v-if="site.dataSource !== 'demo'"
      class="glass-card story-panel application-panel"
      aria-labelledby="apply-title"
    >
      <span class="eyebrow">FRIEND LINK APPLICATION</span>
      <h2 id="apply-title">申请交换友链</h2>
      <p>申请由现有 Site API 保存，并按后端流程发送通知。需要登录；请填写可联系邮箱。</p>
      <div v-if="!auth.isAuthenticated" class="login-prompt">
        <RouterLink class="soft-button" :to="{ path: '/login', query: { redirect: '/explore/friends' } }"
          >登录后申请</RouterLink
        >
      </div>
      <form v-else class="friend-form" @submit.prevent="apply">
        <label>站点名称（最多 10 字）<input v-model.trim="linkName" maxlength="10" required /></label>
        <label
          >站点地址<input
            v-model.trim="link"
            type="url"
            maxlength="255"
            placeholder="https://example.com"
            required
        /></label>
        <label
          >Logo 标识（最多 20 字）<input v-model.trim="logo" maxlength="20" required /><small
            >后端 DTO 有此字段，但目前 API 到 RPC 的逻辑没有继续传递该字段。</small
          ></label
        >
        <label
          >站点简介（最多 30 字）<textarea v-model.trim="description" rows="2" maxlength="30" required />
        </label>
        <label>联系邮箱<input v-model.trim="email" type="email" maxlength="100" required /></label>
        <button class="soft-button" :disabled="busy">{{ busy ? '提交中…' : '提交申请' }}</button>
      </form>
      <p v-if="error" class="form-message error" role="alert">{{ error }}</p>
      <p v-if="notice" class="form-message success" role="status">{{ notice }}</p>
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
.friend-list img {
  border-radius: 11px;
  background: var(--accent-soft);
}
.friend-list h3 {
  font-weight: 650;
}
.friend-list p {
  font-size: 14px;
}
.application-panel > p {
  color: var(--muted);
  line-height: 1.8;
}
.friend-form {
  display: grid;
  gap: 14px;
  max-width: 720px;
  margin-top: 20px;
}
.friend-form label {
  display: grid;
  gap: 7px;
  font-size: 14px;
  font-weight: 650;
}
.friend-form input,
.friend-form textarea {
  width: 100%;
  padding: 11px 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-solid);
  color: var(--ink);
}
.friend-form textarea {
  resize: vertical;
}
.friend-form small {
  color: var(--muted);
  font-size: 12px;
  font-weight: 400;
}
.friend-form button {
  justify-self: start;
}
.login-prompt {
  margin-top: 18px;
}
.form-message {
  padding: 10px 12px;
  border-radius: 9px;
  font-size: 14px;
}
.error {
  color: var(--danger);
  background: color-mix(in srgb, var(--danger) 9%, transparent);
}
.success {
  color: var(--accent);
  background: var(--accent-soft);
}
</style>
