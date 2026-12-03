<script setup lang="ts">
import { Rss, Mail } from '@lucide/vue'
import StoryHeader from '@/components/story/StoryHeader.vue'
</script>
<template>
  <div class="stack">
    <StoryHeader
      title="订阅"
      label="EXPLORE / 02"
      description="不着急刷新。以后可以在自己的阅读节奏里，收到林间的新消息。"
      image="/images/desk-notes.svg"
    />
    <section class="glass-card story-panel" aria-labelledby="subscriptions-title">
      <h2 id="subscriptions-title">选择喜欢的阅读方式</h2>
      <p>以下是展示预览，订阅服务尚未开放。这里不会索取邮箱，也不会发送任何信息。</p>
      <div class="subscription-choices">
        <details>
          <summary><Rss :size="19" /> RSS 阅读器</summary>
          <p>正式上线后，这里会提供可复制的真实 Feed 地址。现在还没有可用的 RSS 地址。</p>
        </details>
        <details>
          <summary><Mail :size="19" /> 邮件来信</summary>
          <p>如果未来启用邮件订阅，这里会说明发送频率和订阅方式。当前不收集信息。</p>
        </details>
      </div>
    </section>
  </div>
</template>
<style scoped>
.subscription-choices {
  display: grid;
  gap: 12px;
  margin-top: 20px;
}
details {
  border: 1px solid var(--border);
  background: var(--accent-soft);
  border-radius: 13px;
  padding: 12px 16px;
}
summary {
  cursor: pointer;
  color: var(--accent);
  font-weight: 650;
}
summary svg {
  display: inline;
  vertical-align: -0.22em;
  margin: 0 7px;
}
details p {
  margin: 10px 0 1px;
  font-size: 15px;
}
</style>
