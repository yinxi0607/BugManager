<!-- 登录页:现代渐变 + 玻璃拟态 -->
<template>
  <div class="login-wrap">
    <div class="bg-deco bg-deco-1"></div>
    <div class="bg-deco bg-deco-2"></div>
    <div class="bg-deco bg-deco-3"></div>

    <div class="login-card">
      <div class="login-logo">
        <div class="logo-mark">B</div>
      </div>
      <div class="login-title">Bug Manager</div>
      <div class="login-sub">轻量级缺陷管理系统 · 简单 快速 高效</div>

      <el-form :model="form" @submit.prevent="onLogin" size="large">
        <el-form-item>
          <el-input v-model="form.username" placeholder="用户名" autofocus>
            <template #prefix><el-icon><User /></el-icon></template>
          </el-input>
        </el-form-item>
        <el-form-item>
          <el-input v-model="form.password" type="password" placeholder="密码" show-password @keyup.enter="onLogin">
            <template #prefix><el-icon><Lock /></el-icon></template>
          </el-input>
        </el-form-item>
        <el-button type="primary" class="login-btn" :loading="loading" @click="onLogin">登 录</el-button>
      </el-form>

      <div class="login-footer">内部研发团队使用</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import { authApi } from '../api'
import { useUserStore } from '../stores/user'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const loading = ref(false)
const form = reactive({ username: '', password: '' })

async function onLogin() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const data = await authApi.login({ username: form.username, password: form.password })
    userStore.setAuth(data.token, data.user)
    ElMessage.success('登录成功')
    const redirect = (route.query.redirect as string) || '/bugs'
    router.push(redirect)
    // 使用默认密码登录时提示修改
    if (form.username === 'admin' && form.password === 'admin123') {
      ElMessageBox.confirm(
        '您正在使用默认密码,存在安全风险,建议立即修改!',
        '安全提示',
        { confirmButtonText: '去修改密码', cancelButtonText: '稍后', type: 'warning' },
      ).then(() => router.push('/profile')).catch(() => {})
    }
  } catch {
    // 拦截器已提示
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-wrap {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f4f5f7;
  position: relative;
  overflow: hidden;
}

/* 背景光斑装饰 */
.bg-deco {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.5;
  animation: float 14s ease-in-out infinite;
}
.bg-deco-1 {
  width: 480px; height: 480px;
  background: #c7cdf8;
  top: -120px; right: -80px;
}
.bg-deco-2 {
  width: 420px; height: 420px;
  background: #b9e4d4;
  bottom: -140px; left: -100px;
  animation-delay: -5s;
}
.bg-deco-3 {
  width: 300px; height: 300px;
  background: #f3d1b5;
  top: 40%; left: 30%;
  opacity: 0.35;
  animation-delay: -9s;
}
@keyframes float {
  0%, 100% { transform: translate(0, 0) scale(1); }
  50% { transform: translate(24px, -30px) scale(1.06); }
}

.login-card {
  width: 380px;
  padding: 44px 40px 32px;
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border: 1px solid rgba(255, 255, 255, 0.7);
  border-radius: 20px;
  box-shadow:
    0 8px 32px rgba(16, 17, 20, 0.08),
    0 2px 8px rgba(16, 17, 20, 0.04);
  position: relative;
  z-index: 1;
  animation: cardIn 0.5s cubic-bezier(0.16, 1, 0.3, 1);
}
@keyframes cardIn {
  from { opacity: 0; transform: translateY(16px) scale(0.98); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}

.login-logo { display: flex; justify-content: center; margin-bottom: 14px; }
.logo-mark {
  width: 52px; height: 52px; border-radius: 14px;
  background: linear-gradient(135deg, #7c8cf8 0%, #5e6ad2 55%, #4b55b8 100%);
  color: #fff; font-weight: 800; font-size: 26px;
  display: flex; align-items: center; justify-content: center;
  box-shadow: 0 6px 20px rgba(94, 106, 210, 0.4);
}

.login-title {
  font-size: 22px; font-weight: 700; text-align: center;
  letter-spacing: -0.3px; margin-bottom: 6px;
}
.login-sub {
  color: var(--text-secondary); text-align: center;
  font-size: 13px; margin-bottom: 30px;
}

.login-btn {
  width: 100%; margin-top: 6px; height: 42px;
  font-size: 15px; font-weight: 600; border-radius: 10px;
  background: linear-gradient(135deg, #6e79d8, #5e6ad2);
  border: none;
}
.login-btn:hover {
  background: linear-gradient(135deg, #7d87de, #6a75d6);
  transform: translateY(-1px);
  box-shadow: 0 6px 18px rgba(94, 106, 210, 0.45);
}

.login-footer {
  text-align: center; font-size: 12px;
  color: var(--text-secondary); margin-top: 26px; opacity: 0.7;
}
</style>
