<template>
  <div class="page compact-table">
    <div class="page-header">
      <h2 class="page-title">用户管理</h2>
      <el-button type="primary" @click="showCreate = true">+ 新建用户</el-button>
    </div>

    <el-input
      v-model="keyword" placeholder="搜索用户名/姓名" clearable style="width: 240px; margin-bottom: 12px"
      @keyup.enter="load" @clear="load"
    />

    <el-table v-loading="loading" :data="users" style="width: 100%">
      <el-table-column label="ID" prop="id" width="60" />
      <el-table-column label="用户名" prop="username" width="140" />
      <el-table-column label="姓名" width="140">
        <template #default="{ row }">{{ row.nickname || '-' }}</template>
      </el-table-column>
      <el-table-column label="邮箱" prop="email" min-width="180" />
      <el-table-column label="角色" width="90">
        <template #default="{ row }">
          <el-tag v-if="row.role === 'admin'" size="small" type="warning">管理员</el-tag>
          <el-tag v-else size="small" type="info">用户</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'danger'" size="small" effect="plain">
            {{ row.status === 'active' ? '正常' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" size="small" @click="openEdit(row)">编辑</el-button>
          <el-button link type="warning" size="small" @click="resetPwd(row)">重置密码</el-button>
          <el-button
            v-if="row.status === 'active' && row.id !== userStore.user?.id"
            link type="danger" size="small" @click="toggleStatus(row, 'disabled')"
          >禁用</el-button>
          <el-button
            v-if="row.status === 'disabled'"
            link type="success" size="small" @click="toggleStatus(row, 'active')"
          >启用</el-button>
        </template>
      </el-table-column>
      <template #empty><el-empty description="暂无用户" :image-size="80" /></template>
    </el-table>

    <div style="display: flex; justify-content: flex-end; margin-top: 12px">
      <el-pagination
        v-model:current-page="page" :page-size="pageSize" :total="total"
        layout="total, prev, pager, next" @current-change="load"
      />
    </div>

    <!-- 新建用户 -->
    <el-dialog v-model="showCreate" title="新建用户" width="440">
      <el-form label-position="top">
        <el-form-item label="用户名" required>
          <el-input v-model="createForm.username" placeholder="字母/数字/下划线,2-64 位" />
        </el-form-item>
        <el-form-item label="姓名(昵称)">
          <el-input v-model="createForm.nickname" placeholder="如:张三" maxlength="64" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="createForm.email" placeholder="可选" />
        </el-form-item>
        <el-form-item label="初始密码" required>
          <el-input v-model="createForm.password" placeholder="至少 6 位" show-password />
        </el-form-item>
        <el-form-item label="角色">
          <el-radio-group v-model="createForm.role">
            <el-radio value="user">普通用户</el-radio>
            <el-radio value="admin">管理员</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreate = false">取消</el-button>
        <el-button type="primary" :loading="creating" @click="onCreate">创建</el-button>
      </template>
    </el-dialog>

    <!-- 编辑用户 -->
    <el-dialog v-model="showEdit" title="编辑用户" width="440">
      <el-form label-position="top" v-if="editForm">
        <el-form-item label="姓名(昵称)">
          <el-input v-model="editForm.nickname" maxlength="64" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="editForm.email" />
        </el-form-item>
        <el-form-item label="角色">
          <el-radio-group v-model="editForm.role">
            <el-radio value="user">普通用户</el-radio>
            <el-radio value="admin">管理员</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEdit = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="onSave">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { userApi } from '../../api'
import { useUserStore } from '../../stores/user'
import type { User } from '../../types'

const userStore = useUserStore()
const users = ref<User[]>([])
const loading = ref(false)
const total = ref(0)
const page = ref(1)
const pageSize = 20
const keyword = ref('')

const showCreate = ref(false)
const creating = ref(false)
const createForm = reactive({ username: '', nickname: '', email: '', password: '', role: 'user' })

const showEdit = ref(false)
const saving = ref(false)
const editUserId = ref(0)
const editForm = reactive({ nickname: '', email: '', role: 'user' })

async function load() {
  loading.value = true
  try {
    const data = await userApi.list({ page: page.value, page_size: pageSize, keyword: keyword.value || undefined })
    users.value = data.items
    total.value = data.total
  } finally {
    loading.value = false
  }
}

async function onCreate() {
  if (!createForm.username.trim() || createForm.password.length < 6) {
    ElMessage.warning('请填写用户名和至少 6 位密码')
    return
  }
  creating.value = true
  try {
    await userApi.create({
      username: createForm.username.trim(),
      password: createForm.password,
      nickname: createForm.nickname.trim() || undefined,
      email: createForm.email.trim() || undefined,
      role: createForm.role,
    })
    ElMessage.success('用户创建成功')
    showCreate.value = false
    Object.assign(createForm, { username: '', nickname: '', email: '', password: '', role: 'user' })
    load()
  } catch {
    // ignore
  } finally {
    creating.value = false
  }
}

function openEdit(u: User) {
  editUserId.value = u.id
  editForm.nickname = u.nickname
  editForm.email = u.email
  editForm.role = u.role
  showEdit.value = true
}

async function onSave() {
  saving.value = true
  try {
    await userApi.update(editUserId.value, {
      nickname: editForm.nickname,
      email: editForm.email,
      role: editForm.role,
    })
    ElMessage.success('已保存')
    showEdit.value = false
    load()
  } catch {
    // ignore
  } finally {
    saving.value = false
  }
}

async function resetPwd(u: User) {
  try {
    const { value } = await ElMessageBox.prompt(`为用户 ${u.username} 设置新密码:`, '重置密码', {
      inputType: 'password',
      inputValidator: (v: string) => (v && v.length >= 6) || '密码至少 6 位',
    })
    await userApi.update(u.id, { new_password: value })
    ElMessage.success('密码已重置')
  } catch {
    // 取消
  }
}

async function toggleStatus(u: User, status: 'active' | 'disabled') {
  try {
    await ElMessageBox.confirm(
      `确定${status === 'disabled' ? '禁用' : '启用'}用户 ${u.username}?`,
      '确认', { type: 'warning' },
    )
  } catch {
    return
  }
  await userApi.update(u.id, { status })
  ElMessage.success('操作成功')
  load()
}

onMounted(load)
</script>
