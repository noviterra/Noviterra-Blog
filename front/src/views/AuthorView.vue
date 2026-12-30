<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  ArrowUpRight,
  Bookmark,
  CalendarDays,
  Heart,
  MapPin,
  PenLine,
  Sparkles,
  UserRound,
} from '@lucide/vue'
import PostCard from '@/components/posts/PostCard.vue'
import PostSkeleton from '@/components/posts/PostSkeleton.vue'
import ContentState from '@/components/common/ContentState.vue'
import { articleManagementApi, userApi } from '@/services/api'
import type { UserInfo } from '@/services/backend'
import { errorMessage } from '@/services/http'
import type { Post } from '@/types/blog'
import { useAuthStore } from '@/stores/auth'
import { useOwnerStore } from '@/stores/owner'
import { profileLocation, userRoleLabel, userRoleTone } from '@/utils/user'

type AuthorTab = 'published' | 'liked' | 'collected'
const route = useRoute()
const router = useRouter()
// 读取当前历史记录的来源，刷新主页或在多个用户主页之间切换时也能逐级返回。
const origin = computed(() => {
  if (route.name !== 'author') return
  const { back, commentPath } = router.options.history.state
  if (typeof back !== 'string') return
  const previous = router.resolve(back)
  if (previous.name === 'not-found') return
  const comments = Array.isArray(commentPath) ? commentPath : undefined
  const labels: Record<string, string> = {
    home: '首页',
    'article-category': '文章列表',
    post: comments ? '文章评论区' : '文章',
    feedback: comments ? '站点评论区' : '留言',
    assistant: 'AI 助手',
  }
  return {
    path: previous.path,
    label: labels[String(previous.name)] || previous.meta.title,
    comments,
  }
})
function goBack() {
  if (origin.value) router.back()
  else void router.replace({ name: 'home' })
}
onBeforeRouteLeave((to) => {
  const source = origin.value
  if (source?.comments && source.path === to.path) to.meta.returnCommentPath = source.comments
})

const tabs: ReadonlyArray<{ id: AuthorTab; label: string; icon: typeof PenLine }> = [
  { id: 'published', label: '发布的文章', icon: PenLine },
  { id: 'liked', label: '点赞的文章', icon: Heart },
  { id: 'collected', label: '收藏的文章', icon: Bookmark },
]
const tab = ref<AuthorTab>('published')
const posts = ref<Post[]>([])
const page = ref(1)
const total = ref(0)
const hasMore = ref(false)
const loading = ref(false)
const error = ref('')
const profile = ref<UserInfo>()
const profileLoading = ref(true)
const profileError = ref('')
let postsRequest: AbortController | undefined
const owner = useOwnerStore()
// 站主账号来自后端 /user/host 不再写死
void owner.load()
const userId = computed(() => String(route.params.id || owner.id))
const auth = useAuthStore()
const location = computed(() =>
  profileLocation(profile.value ?? (auth.user?.id === userId.value ? auth.user : undefined), auth.user),
)
const displayName = computed(() => profile.value?.username || userId.value)
const avatar = computed(() => profile.value?.avatar || '/media/useravatar/default.jpg')
const description = computed(() => {
  if (profile.value?.selfIntroduction) return profile.value.selfIntroduction
  if (profileLoading.value) return '正在读取个人简介…'
  if (profileError.value) return '个人简介暂时无法加载。'
  return '这位作者还没有填写个人简介。'
})
const roleLabel = computed(() => userRoleLabel(profile.value?.role))
const roleTone = computed(() => userRoleTone(profile.value?.role))

async function loadProfile(id: string, signal: AbortSignal) {
  profile.value = undefined
  profileLoading.value = true
  profileError.value = ''
  try {
    const result = await userApi.getPublicProfile(id, signal)
    if (!signal.aborted) profile.value = result
  } catch (cause) {
    if (!signal.aborted) profileError.value = errorMessage(cause)
  } finally {
    if (!signal.aborted) profileLoading.value = false
  }
}

async function load(reset = true) {
  postsRequest?.abort()
  const request = new AbortController()
  postsRequest = request
  const nextPage = reset ? 1 : page.value + 1
  const id = userId.value
  const activeTab = tab.value
  if (reset) {
    page.value = 1
    posts.value = []
    total.value = 0
    hasMore.value = false
  }
  loading.value = true
  error.value = ''
  try {
    const result =
      activeTab === 'published'
        ? await articleManagementApi.listByUser(id, nextPage, 9, request.signal)
        : await articleManagementApi.listEngagement(
            id,
            activeTab === 'liked' ? 'like' : 'collect',
            nextPage,
            9,
            request.signal,
          )
    if (request.signal.aborted) return
    posts.value = reset ? result.items : [...posts.value, ...result.items]
    page.value = nextPage
    total.value = result.totalCount
    hasMore.value = result.hasMore
  } catch (cause) {
    if (!request.signal.aborted) error.value = errorMessage(cause)
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}

function selectTab(next: AuthorTab) {
  if (tab.value === next) return
  tab.value = next
  void load()
}

watch(
  userId,
  (id, _previous, onCleanup) => {
    const request = new AbortController()
    onCleanup(() => request.abort())
    tab.value = 'published'
    void loadProfile(id, request.signal)
    void load()
  },
  { immediate: true },
)
onBeforeUnmount(() => postsRequest?.abort())
</script>

<template>
  <div class="author-page stack">
    <button type="button" class="soft-button back-link" @click="goBack">
      <ArrowLeft :size="14" />返回{{ origin?.label || '首页' }}
    </button>
    <section class="author-hero glass-card">
      <div class="hero-orbit orbit-one" aria-hidden="true"></div>
      <div class="hero-orbit orbit-two" aria-hidden="true"></div>
      <div class="author-avatar">
        <img :src="avatar" :alt="`${displayName} 的头像`" width="120" height="120" />
        <span><Sparkles :size="13" /></span>
      </div>
      <div class="author-copy" :aria-busy="profileLoading">
        <h1>{{ displayName }}</h1>
        <p>{{ description }}</p>
        <div class="author-facts">
          <span v-if="profile?.age !== undefined"><UserRound :size="13" />{{ profile.age }} 岁</span>
          <span><MapPin :size="13" />{{ location }}</span>
          <span v-if="profile" class="role-badge" :class="`is-${roleTone}`">{{ roleLabel }}</span>
        </div>
        <div v-if="profile?.selfLinks.length" class="profile-links">
          <a
            v-for="(item, index) in profile.selfLinks"
            :key="index"
            :href="item.link"
            target="_blank"
            rel="noopener noreferrer"
          >
            {{ item.link_name }}<ArrowUpRight :size="12" aria-hidden="true" />
          </a>
        </div>
      </div>
      <div class="author-count">
        <strong>{{ loading && !posts.length ? '…' : total }}</strong>
        <span>{{ tabs.find((item) => item.id === tab)?.label }}</span>
      </div>
    </section>

    <section class="author-content glass-card" aria-live="polite">
      <header>
        <div>
          <h2>留下的足迹</h2>
        </div>
        <div class="author-tabs" role="tablist" aria-label="作者内容">
          <button
            v-for="item in tabs"
            :key="item.id"
            type="button"
            role="tab"
            :aria-selected="tab === item.id"
            :class="{ active: tab === item.id }"
            @click="selectTab(item.id)"
          >
            <component :is="item.icon" :size="14" />{{ item.label }}
          </button>
        </div>
      </header>

      <PostSkeleton v-if="loading && !posts.length" />
      <ContentState
        v-else-if="error && !posts.length"
        title="足迹暂时无法读取"
        :description="error"
        retry
        @retry="load()"
      />
      <div v-else-if="!posts.length" class="author-empty">
        <CalendarDays :size="30" />
        <p>这里还没有公开记录。</p>
      </div>
      <div v-else class="author-posts">
        <PostCard v-for="(post, index) in posts" :key="post.id" :post="post" :index="index" compact />
      </div>
      <p v-if="error && posts.length" class="author-error" role="alert">{{ error }}</p>
      <button v-if="hasMore" class="soft-button load-more" :disabled="loading" @click="load(false)">
        {{ loading ? '加载中…' : '继续翻阅' }}
      </button>
    </section>
  </div>
</template>

<style scoped>
.author-page {
  max-width: 1120px;
  margin-inline: auto;
}
.back-link {
  justify-self: start;
}
.author-hero {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: clamp(18px, 3vw, 34px);
  min-height: 250px;
  padding: clamp(26px, 5vw, 50px);
  background:
    radial-gradient(circle at 80% 25%, color-mix(in srgb, var(--accent) 24%, transparent), transparent 26%),
    linear-gradient(
      135deg,
      color-mix(in srgb, var(--surface-solid) 87%, transparent),
      color-mix(in srgb, var(--secondary-soft) 72%, transparent)
    );
}
.hero-orbit {
  position: absolute;
  z-index: -1;
  border: 1px solid color-mix(in srgb, var(--accent) 24%, transparent);
  border-radius: 50%;
}
.orbit-one {
  width: 260px;
  height: 260px;
  right: -70px;
  top: -120px;
}
.orbit-two {
  width: 170px;
  height: 170px;
  right: -12px;
  top: -75px;
}
.author-avatar {
  position: relative;
  padding: 7px;
  border-radius: 36%;
  background: rgba(255, 255, 255, 0.54);
  box-shadow: 0 18px 45px color-mix(in srgb, var(--accent) 17%, transparent);
}
.author-avatar img {
  width: clamp(94px, 13vw, 126px);
  height: clamp(94px, 13vw, 126px);
  border-radius: 30%;
  object-fit: cover;
}
.author-avatar > span {
  position: absolute;
  right: -4px;
  bottom: 5px;
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  color: #fff;
  background: linear-gradient(135deg, var(--accent), var(--secondary));
  border: 3px solid var(--surface-solid);
}
.author-copy h1 {
  margin: 6px 0 8px;
  font: 760 clamp(31px, 5vw, 52px)/1.1 var(--font-display);
  letter-spacing: -0.035em;
}
.author-copy > p {
  max-width: 560px;
  color: var(--muted);
  line-height: 1.85;
}
.author-facts {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 9px;
  margin-top: 14px;
}
.author-facts > span {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 6px 10px;
  border-radius: 999px;
  color: var(--muted);
  background: color-mix(in srgb, var(--surface-solid) 72%, transparent);
  font-size: 12px;
}
.author-facts .role-badge {
  font-weight: 650;
}
.author-count {
  display: grid;
  justify-items: center;
  gap: 4px;
  padding-left: 28px;
  border-left: 1px solid var(--border);
}
.author-count strong {
  font-size: 34px;
  font-weight: 350;
}
.author-count span {
  color: var(--muted);
  font-size: 12px;
}
.author-content {
  padding: clamp(20px, 3vw, 32px);
}
.author-content > header {
  display: flex;
  justify-content: space-between;
  align-items: end;
  gap: 18px;
  margin-bottom: 22px;
}
.author-content h2 {
  margin: 5px 0 0;
  font: 700 27px/1.3 var(--font-display);
}
.author-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}
.author-tabs button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  border-radius: 999px;
  color: var(--muted);
  background: color-mix(in srgb, var(--surface-solid) 68%, transparent);
  font-size: 13px;
}
.author-tabs button.active {
  color: var(--accent);
  background: var(--accent-soft);
  font-weight: 700;
}
.author-posts {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}
.author-empty {
  display: grid;
  justify-items: center;
  gap: 10px;
  padding: 58px 0;
  color: var(--muted);
}
.author-error {
  color: var(--danger);
  font-size: 13px;
}
.load-more {
  display: flex;
  margin: 22px auto 0;
}
@media (max-width: 980px) {
  .author-posts {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 680px) {
  .author-hero {
    grid-template-columns: auto minmax(0, 1fr);
  }
  .author-count {
    grid-column: 1 / -1;
    justify-items: start;
    padding: 14px 0 0;
    border-left: 0;
    border-top: 1px solid var(--border);
  }
  .author-content > header {
    align-items: flex-start;
    flex-direction: column;
  }
  .author-posts {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 460px) {
  .author-hero {
    grid-template-columns: minmax(0, 1fr);
    justify-items: start;
  }
}
</style>
