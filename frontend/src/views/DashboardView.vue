<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h2 class="page-title">Dashboard</h2>
        <div class="page-subtitle">团队缺陷一览</div>
      </div>
    </div>

    <div v-if="data" class="dash">
      <!-- 简洁统计条 -->
      <div class="stats-row">
        <div class="stat stat-warn" @click="router.push({ path: '/bugs', query: { status: 'OPEN,REOPENED' } })">
          <div class="stat-icon">⚡</div>
          <div class="stat-num">{{ data.open_count }}</div>
          <div class="stat-label">待处理</div>
        </div>
        <div class="stat stat-primary" @click="router.push({ path: '/bugs', query: { status: 'IN_PROGRESS' } })">
          <div class="stat-icon">🔄</div>
          <div class="stat-num">{{ data.progress_count }}</div>
          <div class="stat-label">处理中</div>
        </div>
        <div class="stat stat-success" @click="router.push({ path: '/bugs', query: { status: 'RESOLVED' } })">
          <div class="stat-icon">✅</div>
          <div class="stat-num">{{ data.resolved_count }}</div>
          <div class="stat-label">已解决</div>
        </div>
        <div class="stat stat-today" @click="router.push('/bugs')">
          <div class="stat-icon">📅</div>
          <div class="stat-num">{{ data.today_count }}</div>
          <div class="stat-label">今日新增</div>
        </div>
      </div>

      <div class="dash-cols">
        <!-- 最新 Bug -->
        <div class="dash-card">
          <div class="card-title">最新 Bug</div>
          <div v-if="data.latest.length === 0" class="empty">暂无数据</div>
          <div v-for="b in data.latest" :key="b.id" class="bug-line" @click="router.push(`/bugs/${b.id}`)">
            <span class="no">{{ b.bug_no }}</span>
            <span class="t">{{ b.title }}</span>
            <span class="st"><span :class="['status-dot', b.status as BugStatus]"></span>{{ BUG_STATUS[b.status as BugStatus] }}</span>
          </div>
        </div>

        <!-- 我的 Bug -->
        <div class="dash-card">
          <div class="card-title">我的 Bug</div>
          <div v-if="data.mine.length === 0" class="empty">暂无数据</div>
          <div v-for="b in data.mine" :key="b.id" class="bug-line" @click="router.push(`/bugs/${b.id}`)">
            <span class="no">{{ b.bug_no }}</span>
            <span class="t">{{ b.title }}</span>
            <span class="st"><span :class="['status-dot', b.status as BugStatus]"></span>{{ BUG_STATUS[b.status as BugStatus] }}</span>
          </div>
        </div>
      </div>
    </div>

    <div v-else style="text-align: center; padding: 80px 0">
      <el-icon class="is-loading" :size="28"><Loading /></el-icon>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Loading } from '@element-plus/icons-vue'
import { bugApi } from '../api'
import { BUG_STATUS } from '../constants'
import type { DashboardData, BugStatus } from '../types'

const router = useRouter()
const data = ref<DashboardData | null>(null)

onMounted(async () => {
  data.value = await bugApi.dashboard()
})
</script>

<style scoped>
/* 统计磁贴 */
.stats-row {
  display: grid; grid-template-columns: repeat(4, 1fr); gap: 14px; margin-bottom: 20px;
}
.stat {
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 18px 20px 16px;
  cursor: pointer;
  transition: all 0.18s ease;
  box-shadow: var(--shadow-sm);
  position: relative;
  overflow: hidden;
}
.stat::after {
  content: ''; position: absolute; inset: 0 0 auto 0; height: 3px;
  opacity: 0; transition: opacity 0.18s;
}
.stat:hover { transform: translateY(-2px); box-shadow: var(--shadow-md); }
.stat:hover::after { opacity: 1; }

.stat-warn::after { background: linear-gradient(90deg, #f0b429, #ffd88a); }
.stat-primary::after { background: linear-gradient(90deg, #5e6ad2, #9aa5f2); }
.stat-success::after { background: linear-gradient(90deg, #2da44e, #7ee2a0); }
.stat-today::after { background: linear-gradient(90deg, #0969da, #7cc3ff); }

.stat-icon { font-size: 18px; margin-bottom: 6px; opacity: 0.85; }
.stat-num { font-size: 30px; font-weight: 750; letter-spacing: -0.8px; line-height: 1.1; }
.stat-warn .stat-num { color: #b08300; }
.stat-primary .stat-num { color: var(--primary); }
.stat-success .stat-num { color: #1a7f37; }
.stat-today .stat-num { color: #0969da; }
.stat-label { font-size: 12.5px; color: var(--text-secondary); margin-top: 4px; font-weight: 500; }

/* 双列卡片 */
.dash-cols {
  display: grid; grid-template-columns: 1fr 1fr; gap: 16px;
}
.dash-card {
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 4px 6px;
  box-shadow: var(--shadow-sm);
}
.card-title {
  font-weight: 650; font-size: 14px; padding: 12px 14px 8px;
}
.bug-line {
  display: flex; align-items: center; gap: 10px;
  padding: 9px 14px; border-radius: 8px; cursor: pointer;
  transition: background 0.12s;
}
.bug-line:hover { background: #f6f6f9; }
.bug-line .no {
  font-family: var(--font-mono); font-size: 12px; font-weight: 600;
  color: var(--text-secondary); flex-shrink: 0;
}
.bug-line:hover .no { color: var(--primary); }
.bug-line .t { flex: 1; min-width: 0; font-size: 13.5px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.bug-line .st { display: inline-flex; align-items: center; font-size: 12px; color: var(--text-secondary); flex-shrink: 0; }

.empty {
  padding: 26px; text-align: center; color: var(--text-secondary); font-size: 13px;
}

@media (max-width: 768px) {
  .stats-row { grid-template-columns: repeat(2, 1fr); }
  .dash-cols { grid-template-columns: 1fr; }
}
</style>
