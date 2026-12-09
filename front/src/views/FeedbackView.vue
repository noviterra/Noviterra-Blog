<script setup lang="ts">
import { computed, ref } from 'vue'
import StoryHeader from '@/components/story/StoryHeader.vue'

const comment = ref('')
const result = ref<{ comment: string }>()
const length = computed(() => comment.value.length)
/** UX preview only: no fetch, persistent storage or fake success state. */
function preview() {
  const content = comment.value.trim()
  if (content) {
    result.value = {
      comment: content,
    }
  }
}
</script>
<template>
  <div class="stack">
    <StoryHeader
      title="站点评价"
      label="EXPLORE / 03"
      description="喜欢这里的什么？又有哪些地方让你停住了？在这张小纸条里试写一下。"
      image="/images/quiet-lake.svg"
    />
    <section class="glass-card story-panel" aria-labelledby="feedback-title">
      <h2 id="feedback-title">写一张小纸条</h2>
      <p id="feedback-note">这是本地预览。评价不会发送或保存，请不要填写隐私信息。</p>
      <form aria-describedby="feedback-note" @submit.prevent="preview">
        <label class="comment-label" for="feedback-comment">感受或建议</label>
        <textarea id="feedback-comment" v-model="comment" rows="4" maxlength="280" required />
        <span class="counter">{{ length }} / 280</span>
        <button class="soft-button" type="submit" :disabled="!comment.trim()">预览评价</button>
      </form>
      <div v-if="result" class="feedback-preview" role="status">
        仅本页预览，未发送或保存。
        <p>{{ result.comment }}</p>
      </div>
    </section>
  </div>
</template>
<style scoped>
form {
  margin-top: 18px;
}
.comment-label {
  font-weight: 650;
}
textarea {
  display: block;
  width: 100%;
  margin-top: 8px;
  padding: 10px;
  border: 1px solid var(--border);
  background: var(--surface-solid);
  border-radius: 12px;
  resize: vertical;
}
.counter {
  display: block;
  text-align: right;
  font-size: 13px;
  color: var(--muted);
  margin: 6px 0 10px;
}
.feedback-preview {
  margin-top: 15px;
  padding: 12px;
  background: var(--accent-soft);
  border-radius: 12px;
  overflow-wrap: anywhere;
}
</style>
