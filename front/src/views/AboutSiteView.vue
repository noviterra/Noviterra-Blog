<script setup lang="ts">
import { siteChapters } from '@/data/site-content'
import ScrollNarrative from '@/components/story/ScrollNarrative.vue'
</script>
<template>
  <ScrollNarrative :chapters="siteChapters" title="关于本站" label="ABOUT / 02" />
</template>
