<script setup lang="ts">
import { authorChapters } from '@/data/site-content'
import ScrollNarrative from '@/components/story/ScrollNarrative.vue'
</script>
<template>
  <ScrollNarrative :chapters="authorChapters" title="关于我" label="ABOUT / 01" />
</template>
