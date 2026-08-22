<template>
  <div class="page" v-if="project">
    <div class="page-header">
      <div>
        <h2 class="page-title">
          <span class="mono">{{ project.key }}</span> {{ project.name }}
          <el-tag :type="project.status === 'active' ? 'success' : 'info'" size="small" style="margin-left: 8px">
            {{ project.status === 'active' ? '进行中' : '已归档' }}
          </el-tag>
        </h2>
        <div class="desc">{{ project.description || '暂无描述' }}</div>
      </div>
      <div v-if="userStore.isAdmin" style="display: flex; gap: 8px">
        <el-button
          v-if="project.status === 'active'"
          @click="toggleArchive('archived')"
        >归档项目</el-button>
        <el-button v-else type="primary" plain @click="toggleArchive('active')">恢复项目</el-button>
      </div>
    </div>

    <!-- 成员管理 -->
    <div class="section">
      <div class="section-header">
        <span class="section-title">成员 ({{ members.length }})</span>
        <template v-if="userStore.isAdmin">
          <el-select
            v-model="addUserId" filterable placeholder="选择用户" size="small" style="width: 200px"
          >
            <el-option
              v-for="u in nonMembers" :key="u.id" :label="(u.nickname || u.username) + ' (' + u.username + ')'" :value="u.id"
            />
          </el-select>
          <el-button type="primary" size="small" :disabled="!addUserId" @click="addMember">添加成员</el-button>
        </template>
      </div>
      <el-table :data="members" size="small" style="width: 100%">
        <el-table-column label="用户名" prop="user.username" width="160" />
        <el-table-column label="姓名" width="160">
          <template #default="{ row }">{{ row.user?.nickname || '-' }}</template>
        </el-table-column>
        <el-table-column label="角色" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.user?.role === 'admin'" size="small">管理员</el-tag>
            <span v-else>普通用户</span>
          </template>
        </el-table-column>
        <el-table-column label="加入时间" width="160">
          <template #default="{ row }">{{ shortTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column v-if="userStore.isAdmin" label="操作" width="90">
          <template #default="{ row }">
            <el-button link type="danger" size="small" @click="removeMember(row)">移除</el-button>
          </template>
        </el-table-column>
        <template #empty><el-empty description="暂无成员" :image-size="60" /></template>
      </el-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { projectApi, userApi } from '../../api'
import { useUserStore } from '../../stores/user'
import type { Project, ProjectMember, User } from '../../types'

const route = useRoute()
const userStore = useUserStore()

const project = ref<Project | null>(null)
const members = ref<ProjectMember[]>([])
const allUsers = ref<User[]>([])
const addUserId = ref<number | undefined>(undefined)

const nonMembers = computed(() =>
  allUsers.value.filter((u) => u.status === 'active' && !members.value.some((m) => m.user_id === u.id)),
)

async function load() {
  const id = Number(route.params.id)
  const data = await projectApi.get(id)
  project.value = data.project
  members.value = data.members
  if (userStore.isAdmin) {
    try {
      const page = await userApi.list({ page: 1, page_size: 200 })
      allUsers.value = page.items
    } catch {
      allUsers.value = []
    }
  }
}

async function addMember() {
  if (!addUserId.value) return
  await projectApi.addMember(Number(route.params.id), addUserId.value)
  ElMessage.success('已添加成员')
  addUserId.value = undefined
  load()
}

async function removeMember(m: ProjectMember) {
  try {
    await ElMessageBox.confirm(`确定将 ${m.user?.nickname || m.user?.username} 移出项目?`, '确认', { type: 'warning' })
  } catch {
    return
  }
  await projectApi.removeMember(Number(route.params.id), m.user_id)
  ElMessage.success('已移除')
  load()
}

async function toggleArchive(status: 'active' | 'archived') {
  const tip = status === 'archived' ? '归档后无法创建新 Bug,确定归档?' : '确定恢复该项目?'
  try {
    await ElMessageBox.confirm(tip, '确认', { type: 'warning' })
  } catch {
    return
  }
  project.value = await projectApi.update(Number(route.params.id), { status })
  ElMessage.success(status === 'archived' ? '已归档' : '已恢复')
}

function shortTime(t: string): string {
  return new Date(t).toLocaleDateString('zh-CN')
}

onMounted(load)
</script>

<style scoped>
.mono { font-family: 'SF Mono', Menlo, monospace; color: var(--primary); }
.desc { color: var(--text-secondary); font-size: 13px; margin-top: 4px; }
.section {
  background: #fff; border: 1px solid var(--border); border-radius: 8px;
  padding: 16px 20px; margin-top: 16px;
}
.section-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; gap: 8px; }
.section-title { font-weight: 600; }
</style>
