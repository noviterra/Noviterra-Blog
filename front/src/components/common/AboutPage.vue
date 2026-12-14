<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Leaf } from '@lucide/vue'
import ContentState from '@/components/common/ContentState.vue'
import StaticArticle from '@/components/common/StaticArticle.vue'
import { siteApi, type AboutSection } from '@/services/api'
import { errorMessage } from '@/services/http'

const props = defineProps<{ field: 'me' | 'station'; title: string }>()
const sections = ref<AboutSection[]>([])
const information = ref('')
const loading = ref(true)
const loadError = ref('')
let version = 0

/** 后端返回的是 title[] 与 content[] 两条平行数组 这里按序号还原成一节一节的正文 */
function toMarkdown(items: AboutSection[]) {
  return items
    .map((item) =>
      [item.title.trim() ? `## ${item.title.trim()}` : '', item.content.trim().replace(/\n+/g, '\n\n')].filter(Boolean).join('\n\n'),
    )
    .join('\n\n')
}

async function load() {
  const current = ++version
  loading.value = true
  loadError.value = ''
  try {
    const data = await siteApi.about(props.field)
    if (current !== version) return
    information.value = data.information
    sections.value = data.sections
  } catch (cause) {
    if (current === version) loadError.value = errorMessage(cause)
  } finally {
    if (current === version) loading.value = false
  }
}

onMounted(() => {
  void load()
})
onBeforeUnmount(() => {
  version++
})
</script>

<template>
  <div v-if="loading" class="about-loading glass-card" role="status">
    <Leaf :size="28" class="animate-pulse" />
    <p>正在整理这些文字…</p>
  </div>
  <ContentState
    v-else-if="loadError"
    title="关于的内容暂时打不开"
    :description="loadError"
    retry
    @retry="load"
  />
  <StaticArticle v-else :title="title" :intro="information" :content="toMarkdown(sections)" />
</template>

<style scoped>
.about-loading {
  min-height: 420px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 20px;
  color: var(--muted);
  font-size: 14px;
}
</style>
