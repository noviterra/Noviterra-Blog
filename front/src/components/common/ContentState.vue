<script setup lang="ts">
import { Leaf, RotateCw } from '@lucide/vue'
defineProps<{ title: string; description: string; retry?: boolean }>()
defineEmits<{ retry: [] }>()
</script>
<template>
  <div class="content-state glass-card" :role="retry ? 'alert' : 'status'">
    <Leaf :size="34" :stroke-width="1" />
    <h2>{{ title }}</h2>
    <p>{{ description }}</p>
    <button v-if="retry" type="button" class="soft-button" @click="$emit('retry')">
      <RotateCw :size="14" /> 重新加载</button
    ><slot />
  </div>
</template>
<style scoped>
.content-state {
  text-align: center;
  padding: 48px 25px;
  margin-bottom: 18px;
}
.content-state > svg {
  margin: auto;
  color: var(--accent);
}
.content-state h2 {
  font-size: 17px;
  font-weight: 500;
  margin: 20px 0 10px;
}
.content-state p {
  color: var(--muted);
  font-size: 14px;
  line-height: 1.9;
  margin: 0 auto 21px;
  max-width: 380px;
}
</style>
