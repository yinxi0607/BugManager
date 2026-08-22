<template>
  <div class="page compact-table">
    <div class="page-header">
      <h2 class="page-title">项目</h2>
      <el-button v-if="userStore.isAdmin" type="primary" @click="showCreate = true">+ 新建项目</el-button>
    </div>

    <el-table v-loading="loading" :data="projects" style="width: 100%">
      <el-table-column label="KEY" width="100">
        <template #default="{ row }"><span class="mono">{{ row.key }}</span></template>
      </el-table-column>
      <el-table-column label="项目名称" min-width="200">
        <template #default="{ row }">
          <router-link :to="`/projects/${row.id}`" class="p-link">{{ row.name }}</router-link>
        </template>
      </el-table-column>
      <el-table-column label="描述" min-width="240" show-overflow-tooltip prop="description" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small" effect="plain">
            {{ row.status === 'active' ? '进行中' : '已归档' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" width="110">
        <template #default="{ row }">{{ shortTime(row.created_at) }}</template>
      </el-table-column>
      <template #empty><el-empty description="暂无项目" :image-size="80" /></template>
    </el-table>

    <el-dialog v-model="showCreate" title="新建项目" width="460">
      <el-form label-position="top">
        <el-form-item label="项目名称" required>
          <el-input v-model="form.name" placeholder="如:工业遥测平台" maxlength="128" />
        </el-form-item>
        <el-form-item label="项目 KEY" required>
          <el-input v-model="form.key" placeholder="如:OPS(2-16 位大写字母/数字,用于 Bug 编号前缀)" maxlength="16" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" maxlength="512" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreate = false">取消</el-button>
        <el-button type="primary" :loading="creating" @click="onCreate">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { projectApi } from '../../api'
import { useAppStore } from '../../stores/app'
import { useUserStore } from '../../stores/user'
import type { Project } from '../../types'

const appStore = useAppStore()
const userStore = useUserStore()
const projects = ref<Project[]>([])
const loading = ref(false)
const showCreate = ref(false)
const creating = ref(false)
const form = reactive({ name: '', key: '', description: '' })

async function load() {
  loading.value = true
  try {
    projects.value = await projectApi.list(true)
  } finally {
    loading.value = false
  }
}

async function onCreate() {
  if (!form.name.trim() || !form.key.trim()) {
    ElMessage.warning('请填写项目名称和 KEY')
    return
  }
  creating.value = true
  try {
    await projectApi.create({
      name: form.name.trim(),
      key: form.key.trim().toUpperCase(),
      description: form.description.trim() || undefined,
    })
    ElMessage.success('项目创建成功')
    showCreate.value = false
    form.name = ''
    form.key = ''
    form.description = ''
    await load()
    appStore.loadProjects(true)
  } catch {
    // ignore
  } finally {
    creating.value = false
  }
}

function shortTime(t: string): string {
  return new Date(t).toLocaleDateString('zh-CN')
}

onMounted(load)
</script>

<style scoped>
.mono { font-family: 'SF Mono', Menlo, monospace; color: var(--primary); font-weight: 600; }
.p-link { font-weight: 500; }
</style>
