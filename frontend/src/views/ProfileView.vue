<template>
  <div class="page">
    <div class="page-header"><h2 class="page-title">个人设置</h2></div>

    <div class="profile-card">
      <div class="info-row">
        <span class="label">用户名</span><span>{{ userStore.user?.username }}</span>
      </div>
      <div class="info-row">
        <span class="label">姓名</span><span>{{ userStore.user?.nickname || '-' }}</span>
      </div>
      <div class="info-row">
        <span class="label">角色</span>
        <span>{{ userStore.user?.role === 'admin' ? '管理员' : '普通用户' }}</span>
      </div>

      <el-divider />

      <h3 style="font-size: 15px; margin: 0 0 14px">修改密码</h3>
      <el-form label-position="top" style="max-width: 360px">
        <el-form-item label="原密码" required>
          <el-input v-model="pwdForm.old_password" type="password" show-password />
        </el-form-item>
        <el-form-item label="新密码" required>
          <el-input v-model="pwdForm.new_password" type="password" show-password placeholder="至少 6 位" />
        </el-form-item>
        <el-form-item label="确认新密码" required>
          <el-input v-model="confirm" type="password" show-password />
        </el-form-item>
        <el-button type="primary" :loading="saving" @click="onChangePwd">修改密码</el-button>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { authApi } from '../api'
import { useUserStore } from '../stores/user'

const userStore = useUserStore()
const saving = ref(false)
const confirm = ref('')
const pwdForm = reactive({ old_password: '', new_password: '' })

async function onChangePwd() {
  if (!pwdForm.old_password || pwdForm.new_password.length < 6) {
    ElMessage.warning('请填写原密码和至少 6 位新密码')
    return
  }
  if (pwdForm.new_password !== confirm.value) {
    ElMessage.warning('两次输入的新密码不一致')
    return
  }
  saving.value = true
  try {
    await authApi.changePassword(pwdForm)
    ElMessage.success('密码修改成功,请重新登录')
    userStore.logout()
    window.location.href = '/login'
  } catch {
    // ignore
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.profile-card {
  max-width: 640px;
  background: #fff; border: 1px solid var(--border); border-radius: 8px; padding: 24px 28px;
}
.info-row { display: flex; gap: 16px; padding: 6px 0; font-size: 14px; }
.info-row .label { width: 70px; color: var(--text-secondary); }
</style>
