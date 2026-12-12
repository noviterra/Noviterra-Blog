<script setup lang="ts">
import StaticArticle from '@/components/common/StaticArticle.vue'
import { aboutMePage } from '@/data/site-content'
</script>

<template>
  <StaticArticle :title="aboutMePage.title" :intro="aboutMePage.intro" :content="aboutMePage.content" />
</template>
