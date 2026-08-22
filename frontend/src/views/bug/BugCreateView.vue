<template>
  <div class="page">
    <div class="page-header">
      <h2 class="page-title">新建 Bug</h2>
      <el-button @click="router.back()">返回</el-button>
    </div>

    <div class="create-form" v-loading="loadingProjects">
      <el-form label-position="top" size="large">
        <el-form-item label="项目" required>
          <el-select v-model="form.project_id" placeholder="选择项目" style="width: 280px" filterable @change="loadMembers">
            <el-option
              v-for="p in appStore.projects" :key="p.id"
              :label="`${p.key} · ${p.name}`" :value="p.id" :disabled="p.status !== 'active'"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="标题" required>
          <el-input v-model="form.title" placeholder="一句话描述问题,例如:Docker 部署后无法连接数据库" maxlength="256" show-word-limit />
        </el-form-item>

        <div class="field-row">
          <el-form-item label="严重程度" required>
            <el-select v-model="form.severity" style="width: 160px">
              <el-option v-for="o in BUG_SEVERITY_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="优先级">
            <el-select v-model="form.priority" style="width: 160px">
              <el-option v-for="o in BUG_PRIORITY_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="Bug 类型">
            <el-select v-model="form.bug_type" clearable placeholder="选择类型" style="width: 160px">
              <el-option v-for="t in BUG_TYPES" :key="t" :label="t" :value="t" />
            </el-select>
          </el-form-item>
          <el-form-item label="影响版本">
            <el-input v-model="form.version" placeholder="如 v1.2.0" style="width: 160px" />
          </el-form-item>
          <el-form-item label="指派给">
            <el-select
              v-model="form.assignee_id" clearable filterable
              :placeholder="form.project_id ? '选择成员' : '请先选择项目'" style="width: 200px"
              :loading="loadingMembers"
            >
              <el-option v-for="m in memberOptions" :key="m.user_id" :label="userName(m.user)" :value="m.user_id" />
              <template #empty>
                <div class="assign-empty">
                  <div v-if="!form.project_id">请先选择项目</div>
                  <template v-else>
                    <div>该项目还没有成员</div>
                    <div class="assign-empty-tip">只有项目成员可被指派,请到「项目管理 → 成员」中添加</div>
                  </template>
                </div>
              </template>
            </el-select>
          </el-form-item>
        </div>

        <el-form-item label="描述(Markdown,支持粘贴截图)">
          <MarkdownEditor v-model="form.description" :rows="14" />
        </el-form-item>

        <div class="submit-row">
          <el-button type="primary" size="large" :loading="submitting" @click="onSubmit">
            提交 Bug(Ctrl+Enter)
          </el-button>
          <el-button size="large" @click="useTemplate" v-if="!templateUsed">使用描述模板</el-button>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { bugApi, projectApi } from '../../api'
import { useAppStore } from '../../stores/app'
import { BUG_SEVERITY_OPTIONS, BUG_PRIORITY_OPTIONS, BUG_TYPES, BUG_TEMPLATE } from '../../constants'
import type { ProjectMember, User, BugSeverity, BugPriority } from '../../types'
import MarkdownEditor from '../../components/MarkdownEditor.vue'

const router = useRouter()
const appStore = useAppStore()

const loadingProjects = ref(false)
const submitting = ref(false)
const memberOptions = ref<ProjectMember[]>([])
const loadingMembers = ref(false)
const templateUsed = ref(false)

const form = reactive({
  project_id: undefined as number | undefined,
  title: '',
  severity: 'MAJOR' as BugSeverity,
  priority: 'P2' as BugPriority,
  bug_type: '',
  version: '',
  description: '',
  assignee_id: undefined as number | undefined,
})

function userName(u?: User): string {
  if (!u) return '-'
  return u.nickname || u.username
}

function useTemplate() {
  if (!form.description) {
    form.description = BUG_TEMPLATE
  }
  templateUsed.value = true
}

async function loadMembers() {
  form.assignee_id = undefined
  if (!form.project_id) {
    memberOptions.value = []
    return
  }
  try {
    memberOptions.value = await projectApi.listMembers(form.project_id)
  } catch {
    memberOptions.value = []
  }
}

async function onSubmit() {
  if (!form.project_id) {
    ElMessage.warning('请选择项目')
    return
  }
  if (!form.title.trim()) {
    ElMessage.warning('请输入标题')
    return
  }
  submitting.value = true
  try {
    const bug = await bugApi.create({
      project_id: form.project_id,
      title: form.title.trim(),
      severity: form.severity,
      priority: form.priority,
      bug_type: form.bug_type || undefined,
      version: form.version || undefined,
      description: form.description || undefined,
      assignee_id: form.assignee_id ?? undefined,
    })
    ElMessage.success(`Bug ${bug.bug_no} 创建成功`)
    router.push(`/bugs/${bug.id}`)
  } catch {
    // 拦截器已提示
  } finally {
    submitting.value = false
  }
}

function onKey(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    onSubmit()
  }
}

onMounted(async () => {
  document.addEventListener('keydown', onKey)
  loadingProjects.value = true
  await appStore.loadProjects(true)
  loadingProjects.value = false
  if (appStore.projects.length === 1) {
    form.project_id = appStore.projects[0].id
    loadMembers()
  }
})
onUnmounted(() => document.removeEventListener('keydown', onKey))
</script>

<style scoped>
.create-form {
  max-width: 880px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 28px 32px;
  box-shadow: var(--shadow-sm);
}
.field-row { display: flex; gap: 16px; flex-wrap: wrap; }
.assign-empty { padding: 10px 4px; text-align: center; font-size: 13px; color: var(--text-secondary); }
.assign-empty-tip { font-size: 12px; margin-top: 4px; opacity: 0.75; line-height: 1.5; }
.submit-row {
  display: flex; gap: 12px; margin-top: 12px; padding-top: 16px;
  border-top: 1px solid var(--border-light);
}
</style>
