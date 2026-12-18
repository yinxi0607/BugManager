<template>
  <div class="page compact-table">
    <div class="page-header">
      <h2 class="page-title">Bug 列表</h2>
      <el-button type="primary" @click="router.push('/bugs/new')">+ 新建 Bug</el-button>
    </div>

    <!-- 筛选栏 -->
    <div class="filter-bar">
      <el-input
        v-model="filters.keyword" placeholder="搜索编号/标题/描述" clearable
        style="width: 220px" @keyup.enter="reloadWithReset" @clear="reloadWithReset"
      />
      <el-select v-model="filters.project_id" placeholder="项目" clearable style="width: 140px" @change="reloadWithReset">
        <el-option v-for="p in appStore.projects" :key="p.id" :label="p.key + ' ' + p.name" :value="p.id" />
      </el-select>
      <el-select v-model="filters.status" placeholder="状态" clearable style="width: 110px" :disabled="filters.unresolved" @change="onStatusChange">
        <el-option v-for="o in BUG_STATUS_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>
      <el-checkbox v-model="filters.unresolved" class="unresolved-check" @change="onUnresolvedChange">只看未解决</el-checkbox>
      <el-select v-model="filters.severity" placeholder="严重程度" clearable style="width: 110px" @change="reloadWithReset">
        <el-option v-for="o in BUG_SEVERITY_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>
      <el-select v-model="filters.priority" placeholder="优先级" clearable style="width: 90px" @change="reloadWithReset">
        <el-option v-for="o in BUG_PRIORITY_OPTIONS" :key="o.value" :label="o.value" :value="o.value" />
      </el-select>
      <el-select v-model="filters.bug_type" placeholder="类型" clearable style="width: 110px" @change="reloadWithReset">
        <el-option v-for="t in BUG_TYPES" :key="t" :label="t" :value="t" />
      </el-select>
      <el-select v-model="filters.assignee_id" placeholder="负责人" clearable filterable style="width: 120px" @change="reloadWithReset">
        <el-option v-for="u in memberOptions" :key="u.id" :label="u.nickname || u.username" :value="u.id" />
      </el-select>
      <el-select v-model="filters.sort" placeholder="排序" style="width: 110px" @change="reloadWithReset">
        <el-option label="编号" value="bug_no" />
        <el-option label="创建时间" value="created_at" />
        <el-option label="更新时间" value="updated_at" />
      </el-select>
      <el-select v-model="filters.order" style="width: 86px" @change="reloadWithReset">
        <el-option label="升序" value="asc" />
        <el-option label="降序" value="desc" />
      </el-select>
      <el-button link @click="resetFilters">重置</el-button>
    </div>

    <!-- 列表:卡片容器 -->
    <div class="table-card">
    <el-table
      v-loading="loading" :data="bugs" style="width: 100%"
      @row-click="goDetail" class="bug-table"
    >
      <el-table-column label="编号" width="100">
        <template #default="{ row }">
          <span class="bug-no">{{ row.bug_no }}</span>
        </template>
      </el-table-column>
      <el-table-column label="标题" min-width="260" show-overflow-tooltip>
        <template #default="{ row }">
          <span class="bug-title">{{ row.title }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="96">
        <template #default="{ row }">
          <span class="status-cell">
            <span :class="['status-dot', row.status as BugStatus]"></span>{{ BUG_STATUS[row.status as BugStatus] }}
          </span>
        </template>
      </el-table-column>
      <el-table-column label="严重程度" width="90">
        <template #default="{ row }">
          <el-tag :type="SEVERITY_TAG_TYPE[row.severity as BugSeverity]" size="small" effect="light">
            {{ BUG_SEVERITY[row.severity as BugSeverity] }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="优先级" width="80">
        <template #default="{ row }">
          <span :class="['prio-badge', 'prio-' + row.priority]">{{ row.priority }}</span>
        </template>
      </el-table-column>
      <el-table-column label="创建人" width="110">
        <template #default="{ row }">
          <div class="user-cell">
            <span class="avatar" :style="{ background: avatarColor(row.creator?.id) }">{{ initial(userName(row.creator)) }}</span>
            <span>{{ userName(row.creator) }}</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column label="负责人" width="110">
        <template #default="{ row }">
          <div v-if="row.assignee" class="user-cell">
            <span class="avatar" :style="{ background: avatarColor(row.assignee?.id) }">{{ initial(userName(row.assignee)) }}</span>
            <span>{{ userName(row.assignee) }}</span>
          </div>
          <span v-else class="unassigned">未指派</span>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" width="96">
        <template #default="{ row }"><span class="time-text">{{ shortTime(row.created_at) }}</span></template>
      </el-table-column>
      <el-table-column label="更新时间" width="96">
        <template #default="{ row }"><span class="time-text">{{ shortTime(row.updated_at) }}</span></template>
      </el-table-column>
      <template #empty>
        <el-empty description="暂无 Bug" :image-size="80" />
      </template>
    </el-table>
    </div>

    <div class="pagination-row">
      <el-pagination
        v-model:current-page="page" :page-size="pageSize" :total="total"
        layout="total, prev, pager, next" @current-change="load"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { bugApi, userApi } from '../../api'
import { useAppStore } from '../../stores/app'
import { useUserStore } from '../../stores/user'
import {
  BUG_STATUS, BUG_STATUS_OPTIONS, BUG_SEVERITY, BUG_SEVERITY_OPTIONS, BUG_PRIORITY_OPTIONS,
  SEVERITY_TAG_TYPE, STATUS_TAG_TYPE, BUG_TYPES,
} from '../../constants'
import type { Bug, BugStatus, BugSeverity, User, UserOption } from '../../types'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const userStore = useUserStore()

const bugs = ref<Bug[]>([])
const loading = ref(false)
const total = ref(0)
const page = ref(1)
const pageSize = 20
const memberOptions = ref<UserOption[]>([])

const filters = reactive({
  keyword: '',
  project_id: undefined as number | undefined,
  status: '' as string,
  severity: '' as string,
  priority: '' as string,
  bug_type: '',
  assignee_id: undefined as number | undefined,
  creator_id: undefined as number | undefined,
  unresolved: false,
  sort: 'bug_no' as 'bug_no' | 'created_at' | 'updated_at',
  order: 'desc' as 'asc' | 'desc',
})

// 从 URL query 初始化(侧边栏快捷视图)
function syncFromQuery() {
  filters.keyword = (route.query.keyword as string) || ''
  filters.status = (route.query.status as string) || ''
  filters.project_id = route.query.project_id ? Number(route.query.project_id) : undefined
  filters.assignee_id = route.query.assignee_id ? Number(route.query.assignee_id) : undefined
  filters.creator_id = route.query.creator_id ? Number(route.query.creator_id) : undefined
  filters.unresolved = route.query.unresolved === 'true'
  filters.sort = (route.query.sort as typeof filters.sort) || 'bug_no'
  filters.order = (route.query.order as typeof filters.order) || 'desc'
}

async function load() {
  loading.value = true
  try {
    const params: Record<string, unknown> = {
      page: page.value, page_size: pageSize, ...filters,
    }
    Object.keys(params).forEach((k) => {
      if (params[k] === '' || params[k] === undefined || params[k] === null || params[k] === false) delete params[k]
    })
    const data = await bugApi.list(params as never)
    bugs.value = data.items || []
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function resetFilters() {
  filters.keyword = ''
  filters.project_id = undefined
  filters.status = ''
  filters.severity = ''
  filters.priority = ''
  filters.bug_type = ''
  filters.assignee_id = undefined
  filters.creator_id = undefined
  filters.unresolved = false
  filters.sort = 'bug_no'
  filters.order = 'desc'
  page.value = 1
  router.replace({ path: '/bugs' })
  load()
}

// 只看未解决 与 状态筛选 互斥
function onUnresolvedChange(v: boolean | string | number) {
  if (v) filters.status = ''
  reloadWithReset()
}
function onStatusChange() {
  if (filters.status) filters.unresolved = false
  reloadWithReset()
}

// 筛选条件变化 → 回到第一页再查询
function reloadWithReset() {
  page.value = 1
  load()
}

function goDetail(row: Bug) {
  router.push(`/bugs/${row.id}`)
}

function userName(u?: User | UserOption): string {
  if (!u) return '-'
  return u.nickname || u.username
}

// 头像工具
const AVATAR_COLORS = ['#5e6ad2', '#2da44e', '#bf8700', '#cf222e', '#0969da', '#8250df', '#d1242f', '#1a7f37']
function avatarColor(id?: number): string {
  return AVATAR_COLORS[(id || 0) % AVATAR_COLORS.length]
}
function initial(name: string): string {
  return name && name !== '-' ? name.slice(0, 1).toUpperCase() : '?'
}

function shortTime(t: string): string {
  return new Date(t).toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit' })
}

async function loadUsers() {
  try {
    // 轻量选项接口,所有登录用户可用
    const data = await userApi.options()
    memberOptions.value = data || []
  } catch {
    memberOptions.value = []
  }
}

watch(() => route.query, () => {
  if (route.path === '/bugs') {
    page.value = 1
    syncFromQuery()
    load()
  }
})

onMounted(() => {
  appStore.loadProjects()
  loadUsers()
  syncFromQuery()
  load()
})
</script>

<style scoped>
.filter-bar {
  display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 14px; align-items: center;
}
.unresolved-check { margin-right: 4px; height: auto; }

/* 卡片式表格 */
.table-card {
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 12px;
  overflow: hidden;
  box-shadow: var(--shadow-sm);
}
.table-card :deep(.el-table) { border-radius: 12px; }
.table-card :deep(.el-table::before) { display: none; }

.bug-table { cursor: pointer; }
.bug-no {
  color: var(--text-secondary); font-family: var(--font-mono);
  font-size: 12px; font-weight: 600;
}
.bug-table :deep(.el-table__row:hover) .bug-no { color: var(--primary); }
.bug-title { font-weight: 500; }

/* 状态圆点 */
.status-cell { display: inline-flex; align-items: center; font-size: 13px; }

/* 优先级徽标 */
.prio-badge {
  display: inline-block; padding: 1px 8px; border-radius: 10px;
  font-size: 11.5px; font-weight: 700; font-family: var(--font-mono);
}
.prio-P0 { background: #ffebe9; color: #cf222e; }
.prio-P1 { background: #fff1e5; color: #bc4c00; }
.prio-P2 { background: #fff8e6; color: #9a6700; }
.prio-P3 { background: #f0f0f4; color: #57606a; }

/* 人员 */
.user-cell { display: flex; align-items: center; gap: 7px; }
.avatar {
  width: 22px; height: 22px; border-radius: 50%; flex-shrink: 0;
  color: #fff; font-size: 11px; font-weight: 600;
  display: inline-flex; align-items: center; justify-content: center;
}
.unassigned { color: var(--text-secondary); font-size: 12.5px; font-style: italic; }
.time-text { color: var(--text-secondary); font-size: 12.5px; }

.pagination-row { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
