<script setup lang="ts">
import { Mail, MessageSquareText } from '@lucide/vue'

const contacts = [
  { label: 'anyoneuolo@gmail.com', href: 'mailto:anyoneuolo@gmail.com' },
  { label: '3489673482@qq.com', href: 'mailto:3489673482@qq.com' },
] as const
</script>

<template>
  <section class="feedback-panel glass-card" aria-labelledby="feedback-title">
    <div class="feedback-intro">
      <h2 id="feedback-title"><MessageSquareText :size="18" aria-hidden="true" />使用与反馈</h2>
      <p>
        如果你在使用 Noviterra
        的过程中遇到文章内容格式不合适、站点功能报错，或者使用体验有待改进，欢迎随时通过邮箱联系我。请附上相关问题与必要说明，我会尽快查看并修复，感谢你的反馈！
      </p>
    </div>
    <div class="feedback-contact">
      <span>负责人邮箱</span>
      <div class="feedback-emails">
        <a v-for="contact in contacts" :key="contact.href" :href="contact.href">
          <Mail :size="14" aria-hidden="true" />{{ contact.label }}
        </a>
      </div>
    </div>
  </section>
</template>

<style scoped>
.feedback-panel {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(260px, 380px);
  align-items: center;
  gap: clamp(16px, 2.4vw, 30px);
  padding: clamp(18px, 2.6vw, 26px);
  background:
    radial-gradient(circle at 88% 8%, color-mix(in srgb, var(--secondary) 14%, transparent), transparent 42%),
    var(--surface);
}
.feedback-intro h2 {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  color: var(--ink);
  font: 700 20px/1.5 var(--font-display);
}
.feedback-intro p {
  margin: 9px 0 0;
  color: var(--subtle);
  font-size: 14px;
  line-height: 1.85;
}
.feedback-contact {
  display: grid;
  gap: 9px;
  min-width: 0;
}
.feedback-contact > span {
  color: var(--subtle);
  font-size: 13px;
  font-weight: 650;
}
.feedback-emails {
  display: grid;
  gap: 8px;
}
.feedback-emails a {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--field-border);
  border-radius: 11px;
  color: var(--accent);
  background: color-mix(in srgb, var(--surface-solid) 82%, transparent);
  font-size: 13px;
  overflow-wrap: anywhere;
  transition:
    border-color 0.16s ease,
    background 0.16s ease;
}
.feedback-emails a:hover {
  border-color: color-mix(in srgb, var(--accent) 42%, var(--field-border));
  background: var(--accent-soft);
}
.feedback-emails svg {
  flex: 0 0 auto;
}
@media (max-width: 719px) {
  .feedback-panel {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
