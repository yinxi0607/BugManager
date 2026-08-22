<template>
  <div class="layout">
    <!-- 侧边栏 -->
    <!-- 移动端遮罩 -->
    <div v-if="mobileOpen" class="mobile-mask" @click="mobileOpen = false"></div>
    <aside class="sidebar" :class="{ collapsed: collapsed, 'mobile-show': mobileOpen }">
      <div class="brand" @click="router.push('/bugs')">
        <div class="brand-logo">B</div>
        <span v-if="!collapsed" class="brand-text">Bug Manager</span>
      </div>

      <div class="new-bug-btn">
        <el-button type="primary" @click="router.push('/bugs/new')">
          <el-icon style="margin-right: 4px"><Plus /></el-icon>
          <span v-if="!collapsed">新建 Bug</span>
        </el-button>
      </div>

      <nav class="nav">
        <div class="nav-group">视图</div>
        <router-link class="nav-item" to="/dashboard" :class="{ active: route.path === '/dashboard' }">
          <el-icon><DataLine /></el-icon><span v-if="!collapsed">Dashboard</span>
        </router-link>
        <router-link class="nav-item" to="/bugs" :class="{ active: isActive('/bugs') }">
          <el-icon><Files /></el-icon><span v-if="!collapsed">所有 Bug</span>
        </router-link>
        <router-link class="nav-item" :to="{ path: '/bugs', query: { assignee_id: userStore.user?.id } }">
          <el-icon><User /></el-icon><span v-if="!collapsed">指派给我的</span>
        </router-link>
        <router-link class="nav-item" :to="{ path: '/bugs', query: { creator_id: userStore.user?.id } }">
          <el-icon><EditPen /></el-icon><span v-if="!collapsed">我创建的</span>
        </router-link>

        <div class="nav-group">状态</div>
        <router-link class="nav-item" :to="{ path: '/bugs', query: { status: 'OPEN,REOPENED' } }">
          <span class="dot dot-open"></span><span v-if="!collapsed">待处理</span>
        </router-link>
        <router-link class="nav-item" :to="{ path: '/bugs', query: { status: 'IN_PROGRESS' } }">
          <span class="dot dot-progress"></span><span v-if="!collapsed">处理中</span>
        </router-link>
        <router-link class="nav-item" :to="{ path: '/bugs', query: { status: 'RESOLVED' } }">
          <span class="dot dot-resolved"></span><span v-if="!collapsed">已解决</span>
        </router-link>
        <router-link class="nav-item" :to="{ path: '/bugs', query: { status: 'CLOSED' } }">
          <span class="dot dot-closed"></span><span v-if="!collapsed">已关闭</span>
        </router-link>

        <div class="nav-group">项目</div>
        <router-link
          v-for="p in appStore.projects" :key="p.id"
          class="nav-item"
          :to="{ path: '/bugs', query: { project_id: p.id } }"
        >
          <span class="proj-badge">{{ p.key.slice(0, 2).toUpperCase() }}</span>
          <span v-if="!collapsed">{{ p.name }}</span>
        </router-link>
        <router-link v-if="userStore.isAdmin" class="nav-item manage" to="/projects">
          <el-icon><Folder /></el-icon><span v-if="!collapsed">项目管理</span>
        </router-link>

        <template v-if="userStore.isAdmin">
          <div class="nav-group">管理</div>
          <router-link class="nav-item" to="/admin/users">
            <el-icon><Setting /></el-icon><span v-if="!collapsed">用户管理</span>
          </router-link>
        </template>
      </nav>

      <div class="sidebar-footer">
        <router-link class="nav-item" to="/profile">
          <el-icon><UserFilled /></el-icon>
          <span v-if="!collapsed">{{ displayName }}</span>
        </router-link>
        <el-icon class="collapse-btn" @click="collapsed = !collapsed">
          <Fold v-if="!collapsed" />
          <Expand v-else />
        </el-icon>
      </div>
    </aside>

    <!-- 主区域 -->
    <div class="main">
      <header class="topbar">
        <el-icon class="mobile-menu-btn" :size="20" @click="mobileOpen = true"><Menu /></el-icon>
        <div class="search-box">
          <el-input
            v-model="keyword"
            placeholder="搜索 Bug 编号 / 标题 / 描述,回车搜索"
            clearable
            @keyup.enter="doSearch"
          >
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
        </div>
        <div class="topbar-right">
          <el-popover placement="bottom-end" :width="380" trigger="click" @show="loadNotifications">
            <template #reference>
              <el-badge :value="unread" :hidden="unread === 0" :max="99">
                <el-icon :size="18"><Bell /></el-icon>
              </el-badge>
            </template>
            <div class="notif-panel">
              <div class="notif-header">
                <span>通知</span>
                <el-button link type="primary" size="small" @click="markAllRead">全部已读</el-button>
              </div>
              <div class="notif-list">
                <div v-if="notifications.length === 0" class="notif-empty">暂无通知</div>
                <div
                  v-for="n in notifications" :key="n.id"
                  class="notif-item" :class="{ unread: !n.read }"
                  @click="openNotification(n)"
                >
                  <div class="notif-content">{{ n.content }}</div>
                  <div class="notif-time">{{ formatTime(n.created_at) }}</div>
                </div>
              </div>
            </div>
          </el-popover>

          <el-dropdown @command="onUserCommand">
            <span class="user-chip">
              <el-avatar :size="26" style="background: #409eff">{{ (displayName || '?').slice(0, 1) }}</el-avatar>
              <span class="user-name">{{ displayName }}</span>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">个人设置</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Bell, Search, UserFilled, Fold, Expand, Menu, Plus, DataLine, Files, User, EditPen, Folder, Setting } from '@element-plus/icons-vue'
import { useUserStore } from '../stores/user'
import { useAppStore } from '../stores/app'
import { notificationApi } from '../api'
import type { Notification } from '../types'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const appStore = useAppStore()

const collapsed = ref(false)
const mobileOpen = ref(false)
const keyword = ref('')
const unread = ref(0)
const notifications = ref<Notification[]>([])
let pollTimer: number | undefined

const displayName = computed(() => userStore.user?.nickname || userStore.user?.username || '')

function isActive(path: string): boolean {
  return route.path === path && !route.query.status && !route.query.project_id && !route.query.assignee_id && !route.query.creator_id
}

function doSearch() {
  router.push({ path: '/bugs', query: keyword.value ? { keyword: keyword.value } : {} })
}

async function refreshUnread() {
  try {
    const d = await notificationApi.unreadCount()
    unread.value = d.unread_count
  } catch {
    // 忽略轮询错误
  }
}

async function loadNotifications() {
  try {
    const d = await notificationApi.list()
    notifications.value = d.items
    unread.value = d.unread_count
  } catch {
    // ignore
  }
}

async function markAllRead() {
  await notificationApi.markAllRead()
  await loadNotifications()
}

function openNotification(n: Notification) {
  if (!n.read) {
    notificationApi.markRead(n.id).then(refreshUnread).catch(() => {})
  }
  if (n.bug_id) {
    router.push(`/bugs/${n.bug_id}`)
  }
}

function onUserCommand(cmd: string) {
  if (cmd === 'logout') {
    userStore.logout()
    ElMessage.success('已退出登录')
    router.push('/login')
  } else if (cmd === 'profile') {
    router.push('/profile')
  }
}

function formatTime(t: string): string {
  return new Date(t).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

watch(() => route.fullPath, () => { mobileOpen.value = false })

onMounted(() => {
  appStore.loadProjects()
  refreshUnread()
  pollTimer = window.setInterval(refreshUnread, 30000)
})
onUnmounted(() => {
  if (pollTimer) window.clearInterval(pollTimer)
})
</script>

<style scoped>
.layout { display: flex; height: 100vh; overflow: hidden; }

/* ===== 深色侧边栏(Linear 风格) ===== */
.sidebar {
  width: 232px;
  background: linear-gradient(180deg, #101114 0%, #141519 100%);
  display: flex;
  flex-direction: column;
  transition: width 0.22s cubic-bezier(0.4, 0, 0.2, 1);
  flex-shrink: 0;
  position: relative;
}
.sidebar.collapsed { width: 60px; }

.brand {
  display: flex; align-items: center; gap: 10px;
  padding: 18px 16px 14px; cursor: pointer;
}
.brand-logo {
  width: 28px; height: 28px; border-radius: 8px; flex-shrink: 0;
  background: linear-gradient(135deg, #7c8cf8 0%, #5e6ad2 60%, #4b55b8 100%);
  color: #fff; font-weight: 800; font-size: 15px;
  display: flex; align-items: center; justify-content: center;
  box-shadow: 0 2px 8px rgba(94, 106, 210, 0.45);
}
.brand-text {
  color: #fff; font-weight: 700; font-size: 15px; letter-spacing: -0.2px;
  white-space: nowrap;
}

.new-bug-btn { padding: 2px 14px 12px; }
.new-bug-btn .el-button { width: 100%; border-radius: 8px; font-weight: 600; }

.nav { flex: 1; overflow-y: auto; overflow-x: hidden; padding: 2px 10px 10px; }
.nav::-webkit-scrollbar { width: 6px; }
.nav::-webkit-scrollbar-thumb { background: rgba(255,255,255,0.12); border-radius: 6px; }

.nav-group {
  font-size: 10.5px; color: #6f7078; text-transform: uppercase;
  padding: 14px 10px 5px; letter-spacing: 0.8px; font-weight: 600;
  white-space: nowrap;
}
.nav-item {
  display: flex; align-items: center; gap: 9px;
  padding: 6px 10px; border-radius: 7px; color: #a8a9b3;
  font-size: 13px; margin-bottom: 1px; text-decoration: none;
  transition: all 0.14s ease; white-space: nowrap; overflow: hidden;
}
.nav-item .el-icon { font-size: 15px; flex-shrink: 0; }
.nav-item:hover { background: rgba(255, 255, 255, 0.06); color: #fff; text-decoration: none; }
.nav-item.active { background: rgba(94, 106, 210, 0.22); color: #fff; font-weight: 600; }
.nav-item.active .el-icon { color: #8b96e8; }

/* 状态圆点 */
.dot {
  width: 8px; height: 8px; border-radius: 50%; flex-shrink: 0;
  margin: 0 3px; box-shadow: 0 0 0 3px rgba(255, 255, 255, 0.06);
}
.dot-open { background: #f0b429; }
.dot-progress { background: #6e79d8; }
.dot-resolved { background: #4cba5c; }
.dot-closed { background: #6b6e76; }

/* 项目徽标 */
.proj-badge {
  min-width: 26px; height: 20px; padding: 0 4px; border-radius: 5px; flex-shrink: 0;
  background: rgba(124, 140, 248, 0.16); color: #9aa5f2;
  font-size: 10px; font-weight: 700; letter-spacing: 0.3px;
  display: inline-flex; align-items: center; justify-content: center;
  font-family: var(--font-mono);
}

.sidebar-footer {
  border-top: 1px solid rgba(255, 255, 255, 0.07);
  padding: 10px;
  display: flex; align-items: center; justify-content: space-between;
}
.sidebar-footer .nav-item { flex: 1; margin: 0; }
.collapse-btn { cursor: pointer; color: #6f7078; padding: 6px; border-radius: 6px; transition: color 0.15s; }
.collapse-btn:hover { color: #fff; }

.main { flex: 1; display: flex; flex-direction: column; min-width: 0; }

/* ===== 毛玻璃顶栏 ===== */
.topbar {
  height: 54px;
  border-bottom: 1px solid var(--border);
  display: flex; align-items: center; justify-content: space-between;
  padding: 0 24px; gap: 16px;
  background: rgba(255, 255, 255, 0.82);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  position: sticky; top: 0; z-index: 20;
}
.search-box { max-width: 520px; flex: 1; }
.search-box :deep(.el-input__wrapper) { background: #f1f2f4; border-radius: 8px; }
.search-box :deep(.el-input__wrapper.is-focus) {
  background: #fff; box-shadow: 0 0 0 1px var(--primary) inset, 0 0 0 3px rgba(94,106,210,0.1);
}
.topbar-right { display: flex; align-items: center; gap: 14px; }
.topbar-right .el-icon { cursor: pointer; color: var(--text-secondary); transition: color 0.15s; }
.topbar-right .el-icon:hover { color: var(--text); }
.user-chip { display: flex; align-items: center; gap: 8px; cursor: pointer; padding: 4px 8px; border-radius: 8px; transition: background 0.15s; }
.user-chip:hover { background: #f1f2f4; }
.user-name { font-size: 13px; font-weight: 500; }

.content { flex: 1; overflow-y: auto; }

/* ===== 通知面板 ===== */
.notif-panel { margin: -12px; }
.notif-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 12px 16px; border-bottom: 1px solid var(--border);
  font-weight: 600; font-size: 14px;
}
.notif-list { max-height: 380px; overflow-y: auto; }
.notif-empty { padding: 28px; text-align: center; color: var(--text-secondary); font-size: 13px; }
.notif-item {
  padding: 11px 16px; cursor: pointer; transition: background 0.12s;
  border-bottom: 1px solid var(--border-light); position: relative;
}
.notif-item:hover { background: #f7f8fa; }
.notif-item.unread { background: #f5f6fe; }
.notif-item.unread::before {
  content: ''; position: absolute; left: 6px; top: 50%; transform: translateY(-50%);
  width: 5px; height: 5px; border-radius: 50%; background: var(--primary);
}
.notif-item.unread .notif-content { font-weight: 600; }
.notif-content { font-size: 13px; padding-left: 4px; }
.notif-time { font-size: 12px; color: var(--text-secondary); margin-top: 3px; padding-left: 4px; }

/* ===== 移动端 ===== */
.mobile-menu-btn { display: none; cursor: pointer; color: var(--text-secondary); }
.mobile-mask {
  display: none; position: fixed; inset: 0; background: rgba(0, 0, 0, 0.4);
  z-index: 40; backdrop-filter: blur(2px);
}
@media (max-width: 768px) {
  .mobile-menu-btn { display: block; }
  .sidebar {
    position: fixed; left: 0; top: 0; bottom: 0; z-index: 50;
    transform: translateX(-100%); transition: transform 0.24s cubic-bezier(0.4, 0, 0.2, 1);
    width: 232px !important; box-shadow: 8px 0 32px rgba(0, 0, 0, 0.3);
  }
  .sidebar.mobile-show { transform: translateX(0); }
  .sidebar .collapse-btn { display: none; }
  .mobile-mask { display: block; }
}
</style>
