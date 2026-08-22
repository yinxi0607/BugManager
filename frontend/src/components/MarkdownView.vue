<template>
  <div class="md-content" v-html="html" ref="containerRef"></div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watchEffect } from 'vue'
import { marked } from 'marked'
import DOMPurify from 'dompurify'

const props = defineProps<{ content: string }>()
const containerRef = ref<HTMLElement>()
const html = computed(() => {
  if (!props.content) return ''
  let raw = marked.parse(props.content, { async: false }) as string
  // @用户名 高亮
  raw = raw.replace(/(^|[^\w])@([a-zA-Z0-9_\u4e00-\u9fa5]{2,32})/g,
    '$1<span class="md-mention">@$2</span>')
  const clean = DOMPurify.sanitize(raw)
  if (!clean) return ''
  // 链接统一新窗口打开
  return clean.replace(/<a\s+href=/g, '<a target="_blank" rel="noopener" href=')
})

// 附件图片需要 JWT,拦截 src 改为 blob URL(模块级缓存避免重复拉取)
const blobCache = new Map<string, string>()
let loadedImages: HTMLImageElement[] = []

async function toBlobUrl(src: string): Promise<string> {
  const cached = blobCache.get(src)
  if (cached) return cached
  const token = localStorage.getItem('token') || ''
  const resp = await fetch(src, { headers: { Authorization: `Bearer ${token}` } })
  if (!resp.ok) throw new Error('image load failed')
  const url = URL.createObjectURL(await resp.blob())
  blobCache.set(src, url)
  return url
}

// 渲染后处理内容中的附件图片
async function processImages() {
  if (!containerRef.value) return
  const imgs = Array.from(containerRef.value.querySelectorAll('img[src^="/api/v1/attachments/"]')) as HTMLImageElement[]
  for (const img of imgs) {
    if (img.dataset.loaded) continue
    img.dataset.loaded = '1'
    const src = img.getAttribute('src') || ''
    try {
      img.src = await toBlobUrl(src)
      loadedImages.push(img)
    } catch {
      img.alt = '图片加载失败'
    }
  }
}

onMounted(processImages)
watchEffect(() => { if (html.value) processImages() })
onUnmounted(() => {
  loadedImages = []
})
</script>
