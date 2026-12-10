import { ref } from 'vue'
import { defineStore } from 'pinia'
import { extractMarkdownHeadings, type MarkdownHeading } from '@/utils/markdown'

export const useReadingStore = defineStore('reading', () => {
  const title = ref('')
  const headings = ref<MarkdownHeading[]>([])

  function setArticle(nextTitle: string, content: string) {
    title.value = nextTitle
    headings.value = extractMarkdownHeadings(content)
  }

  function clearArticle() {
    title.value = ''
    headings.value = []
  }

  return {
    title,
    headings,
    setArticle,
    clearArticle,
  }
})
