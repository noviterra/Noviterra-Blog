<script setup lang="ts">
import StaticArticle from '@/components/common/StaticArticle.vue'
import { aboutSitePage } from '@/data/site-content'
</script>

<template>
  <StaticArticle :title="aboutSitePage.title" :intro="aboutSitePage.intro" :content="aboutSitePage.content" />
</template>
