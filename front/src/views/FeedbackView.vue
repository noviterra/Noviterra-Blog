<script setup lang="ts">
import { computed, ref } from 'vue'
import StoryHeader from '@/components/story/StoryHeader.vue'

const ratings = [1, 2, 3, 4, 5] as const
type Rating = (typeof ratings)[number]
const rating = ref<Rating>()
const comment = ref('')
const result = ref<{ rating: Rating; comment: string }>()
const length = computed(() => comment.value.length)
/** UX preview only: no fetch, persistent storage or fake success state. */
function preview() {
  if (rating.value) result.value = { rating: rating.value, comment: comment.value.trim() }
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
        <fieldset>
          <legend>你的阅读体验</legend>
          <div class="ratings">
            <label v-for="score in ratings" :key="score"
              ><input v-model="rating" type="radio" name="rating" :value="score" /><span
                >{{ score }} 分</span
              ></label
            >
          </div>
        </fieldset>
        <label class="comment-label" for="feedback-comment">感受或建议（选填）</label>
        <textarea id="feedback-comment" v-model="comment" rows="4" maxlength="280" />
        <span class="counter">{{ length }} / 280</span>
        <button class="soft-button" type="submit" :disabled="!rating">预览评价</button>
      </form>
      <div v-if="result" class="feedback-preview" role="status">
        仅本页预览：{{ result.rating }} / 5 分，未发送或保存。
        <p v-if="result.comment">{{ result.comment }}</p>
      </div>
    </section>
  </div>
</template>
<style scoped>
form {
  margin-top: 18px;
}
legend,
.comment-label {
  font-weight: 650;
}
.ratings {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 8px 0 17px;
}
.ratings label {
  display: flex;
  align-items: center;
  gap: 5px;
  min-height: 41px;
  padding: 5px 8px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--accent-soft);
}
.ratings input {
  accent-color: var(--accent);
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
