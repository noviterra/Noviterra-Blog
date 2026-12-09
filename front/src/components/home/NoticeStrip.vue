<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Megaphone, RotateCw } from '@lucide/vue'
import { repository } from '@/services/repository'
import type { Notice } from '@/types/blog'
import { formatDate } from '@/utils/format'
const notice = ref<Notice>()
const loading = ref(true)
const failed = ref(false)
let controller: AbortController | undefined
async function load() {
  controller?.abort()
  const request = new AbortController()
  controller = request
  loading.value = true
  failed.value = false
  try {
    const results = await repository.getNotices(request.signal)
    if (!request.signal.aborted) notice.value = results[0]
  } catch {
    if (!request.signal.aborted) failed.value = true
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}
onMounted(() => {
  void load()
})
onUnmounted(() => controller?.abort())
</script>
<template>
  <div class="notice-strip" role="status">
    <Megaphone :size="14" aria-hidden="true" /><span class="notice-label">小站公告</span
    ><span class="notice-divider" />
    <p>
      {{
        loading
          ? '正在接收小站的消息…'
          : failed
            ? '公告暂时无法加载'
            : notice
              ? notice.title + ' · ' + notice.message
              : '小站暂无新公告，愿你阅读愉快。'
      }}
    </p>
    <small v-if="notice && !loading && !failed" class="notice-meta"
      >{{ notice.publisher || '站点维护者'
      }}<template v-if="notice.publishedAt > 0"> · {{ formatDate(notice.publishedAt) }}</template></small
    >
    <button v-if="failed" type="button" aria-label="重试加载公告" @click="load">
      <RotateCw :size="13" /></button
    ><span v-else class="notice-flower" aria-hidden="true">✳</span>
  </div>
</template>
<style scoped>
.notice-strip {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 15px 5px;
  margin-bottom: 9px;
  color: var(--subtle);
}
.notice-strip > svg {
  color: var(--accent);
}
.notice-label {
  flex-shrink: 0;
  font-size: 13px;
  color: var(--accent);
}
.notice-divider {
  height: 10px;
  border-right: 1px solid var(--border);
}
.notice-strip p {
  min-width: 0;
  font-size: 14px;
  overflow: hidden;
  overflow-wrap: anywhere;
  text-overflow: ellipsis;
  margin: 0;
  line-height: 1.8;
}
.notice-meta {
  flex-shrink: 0;
  color: var(--muted);
  font-size: 11px;
  white-space: nowrap;
}
.notice-flower {
  margin-left: auto;
  color: var(--accent);
  font-size: 14px;
}
@media (max-width: 639px) {
  .notice-strip {
    align-items: flex-start;
    flex-wrap: wrap;
  }
  .notice-meta {
    width: 100%;
    padding-left: 24px;
  }
}
.notice-strip button {
  background: none;
  border: 0;
  padding: 3px;
  color: var(--accent);
  margin-left: auto;
}
</style>
