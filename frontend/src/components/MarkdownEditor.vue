<template>
  <div class="md-editor">
    <div class="md-toolbar">
      <el-button-group size="small">
        <el-button size="small" @click="insertText('**', '**', '粗体')">B</el-button>
        <el-button size="small" @click="insertText('*', '*', '斜体')"><i>I</i></el-button>
        <el-button size="small" @click="insertText('`', '`', '代码')">code</el-button>
        <el-button size="small" @click="insertLine('> 引用')">引用</el-button>
        <el-button size="small" @click="insertLine('- 列表项')">列表</el-button>
        <el-button size="small" @click="insertLine('## 标题')">标题</el-button>
        <el-button size="small" @click="insertText('[', '](https://)', '链接')">链接</el-button>
      </el-button-group>
      <el-upload
        :show-file-list="false" :before-upload="() => false"
        :on-change="onFilePick" accept="image/*" multiple
      >
        <el-button size="small">图片</el-button>
      </el-upload>
      <span class="paste-tip">支持 Ctrl+V 直接粘贴截图</span>
    </div>
    <el-input
      ref="textareaRef"
      v-model="model"
      type="textarea"
      :rows="rows"
      placeholder="支持 Markdown,可直接 Ctrl+V 粘贴截图"
      @paste="onPaste"
      resize="vertical"
    />
    <div v-if="uploading" class="uploading-tip">
      <el-icon class="is-loading"><Loading /></el-icon> 正在上传...
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import type { UploadFile } from 'element-plus'
import { attachmentApi, attachmentUrl } from '../api'

const props = withDefaults(defineProps<{ modelValue: string; rows?: number; bugId?: number }>(), { rows: 8 })
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

// 双向绑定代理:无论手动打字还是工具栏插入,任何修改都同步给父组件。
// 之前用本地 ref 副本,手动输入只改本地、不 emit,导致父组件 form.description 始终为空,
// 新建 Bug 提交后描述丢失。
const model = computed<string>({
  get: () => props.modelValue,
  set: (v: string) => emit('update:modelValue', v),
})
const textareaRef = ref()
const uploading = ref(false)

// 在光标处插入文本
function insertText(before: string, after: string, placeholder: string) {
  const el = textareaRef.value?.textarea as HTMLTextAreaElement | undefined
  if (!el) {
    model.value = model.value + before + placeholder + after
    return
  }
  const start = el.selectionStart
  const end = el.selectionEnd
  const selected = model.value.slice(start, end) || placeholder
  const newText = model.value.slice(0, start) + before + selected + after + model.value.slice(end)
  model.value = newText
  requestAnimationFrame(() => {
    el.focus()
    el.selectionStart = el.selectionEnd = start + before.length + selected.length
  })
}

function insertLine(text: string) {
  const el = textareaRef.value?.textarea as HTMLTextAreaElement | undefined
  if (!el) {
    model.value = model.value + '\n' + text
    return
  }
  const start = el.selectionStart
  // 找到当前行的行首
  const lineStart = model.value.lastIndexOf('\n', start - 1) + 1
  const newText = model.value.slice(0, lineStart) + text + '\n' + model.value.slice(lineStart)
  model.value = newText
  requestAnimationFrame(() => el.focus())
}

// 粘贴上传
async function onPaste(e: ClipboardEvent) {
  const items = e.clipboardData?.items
  if (!items) return
  for (const item of items) {
    if (item.type.startsWith('image/')) {
      e.preventDefault()
      const file = item.getAsFile()
      if (file) {
        const name = file.name || `粘贴图片_${Date.now()}.png`
        await uploadAndInsert(file, name, true)
      }
    }
  }
}

// 选择文件上传
async function onFilePick(file: UploadFile) {
  if (file.raw) {
    await uploadAndInsert(file.raw, file.name, file.raw.type.startsWith('image/'))
  }
}

async function uploadAndInsert(file: File | Blob, fileName: string, isImage: boolean) {
  uploading.value = true
  try {
    const att = await attachmentApi.upload(file, fileName, props.bugId)
    if (isImage) {
      insertText('\n![', `](${attachmentUrl(att.id)})\n`, fileName)
    } else {
      insertText('\n[', `](${attachmentUrl(att.id)})\n`, fileName)
    }
    ElMessage.success('上传成功')
  } catch {
    // 拦截器已提示
  } finally {
    uploading.value = false
  }
}
</script>

<style scoped>
.md-editor { width: 100%; }
.md-toolbar {
  display: flex; align-items: center; gap: 8px; margin-bottom: 6px; flex-wrap: wrap;
}
.paste-tip { font-size: 12px; color: var(--text-secondary); }
.uploading-tip { font-size: 12px; color: var(--primary); margin-top: 4px; display: flex; align-items: center; gap: 4px; }
</style>
