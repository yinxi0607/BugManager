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

    <div class="profile-card" style="margin-top: 16px">
      <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px">
        <h3 style="font-size: 15px; margin: 0">API 密钥(AK/SK)</h3>
        <el-button type="primary" size="small" @click="openCreate">创建密钥</el-button>
      </div>
      <p class="hint-text">
        用于通过开放 API 操作 Bug(增删改查、修改状态、添加评论等),签名认证,权限与当前账户一致。
        <el-link type="primary" :underline="false" @click="docsVisible = !docsVisible">
          {{ docsVisible ? '收起使用说明' : '查看使用说明' }}
        </el-link>
      </p>

      <el-collapse-transition>
        <div v-show="docsVisible" class="docs-box">
          <p><b>1. 请求头</b></p>
          <p><code>X-Access-Key</code> / <code>X-Timestamp</code>(Unix 秒)/ <code>X-Sign</code>(签名)</p>
          <p><b>2. 签名算法</b>(HMAC-SHA256)</p>
          <pre>canonical = AK + "\n" + timestamp + "\n" + METHOD + "\n" + 请求URI(含查询串) + "\n" + sha256hex(请求体)
X-Sign    = hex(HMAC-SHA256(SK, canonical))</pre>
          <p><b>3. Python 调用示例</b></p>
          <pre>import hashlib, hmac, json, time, requests

AK, SK, BASE = "你的AK", "你的SK", "http://localhost:8080"

def signed(method, uri, body=None):
    ts = str(int(time.time()))
    raw = b"" if body is None else json.dumps(body).encode()
    canonical = "\n".join([AK, ts, method, uri, hashlib.sha256(raw).hexdigest()])
    sign = hmac.new(SK.encode(), canonical.encode(), hashlib.sha256).hexdigest()
    headers = {"X-Access-Key": AK, "X-Timestamp": ts, "X-Sign": sign}
    r = requests.request(method, BASE + uri, headers=headers, json=body)
    return r.json()

signed("GET",  "/api/v1/bugs?page=1")                                  # Bug 列表
signed("POST", "/api/v1/bugs", {                                       # 提交 Bug
    "project_id": 1, "title": "接口提交的 Bug", "severity": "MAJOR"})
signed("PUT",  "/api/v1/bugs/1", {"status": "RESOLVED"})               # 修改状态
signed("POST", "/api/v1/bugs/1/comments", {"content": "已修复"})        # 添加评论</pre>
        </div>
      </el-collapse-transition>

      <el-table :data="keys" v-loading="loadingKeys" size="small" style="margin-top: 12px">
        <el-table-column prop="name" label="名称" min-width="140" show-overflow-tooltip>
          <template #default="{ row }">{{ row.name || '未命名' }}</template>
        </el-table-column>
        <el-table-column prop="access_key" label="Access Key" min-width="180">
          <template #default="{ row }">
            <span class="mono">{{ row.access_key }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">
              {{ row.status === 'active' ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="最后使用" width="160">
          <template #default="{ row }">{{ fmtTime(row.last_used_at) || '从未使用' }}</template>
        </el-table-column>
        <el-table-column label="创建时间" width="160">
          <template #default="{ row }">{{ fmtTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button
              link type="primary" size="small"
              @click="onToggleStatus(row)"
            >{{ row.status === 'active' ? '禁用' : '启用' }}</el-button>
            <el-popconfirm title="删除后使用该密钥的调用将立即失效,确定删除?" width="240" @confirm="onDelete(row)">
              <template #reference>
                <el-button link type="danger" size="small">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 创建密钥 -->
    <el-dialog v-model="createVisible" title="创建 API 密钥" width="420px">
      <el-form label-position="top">
        <el-form-item label="密钥名称(便于识别用途,可留空)">
          <el-input v-model="newName" placeholder="如:CI 流水线、脚本机器人" maxlength="64" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="creating" @click="onCreate">创建</el-button>
      </template>
    </el-dialog>

    <!-- 一次性展示 SK -->
    <el-dialog v-model="secretVisible" title="密钥创建成功" width="520px" :close-on-click-modal="false">
      <el-alert type="warning" :closable="false" show-icon
        title="Secret Key 仅此一次展示,请立即复制保存。关闭后无法再次查看,只能删除重建。" />
      <div class="secret-row">
        <span class="label">Access Key</span>
        <span class="mono">{{ createdKey?.access_key }}</span>
        <el-button link type="primary" size="small" @click="copy(createdKey?.access_key)">复制</el-button>
      </div>
      <div class="secret-row">
        <span class="label">Secret Key</span>
        <span class="mono">{{ createdKey?.secret_key }}</span>
        <el-button link type="primary" size="small" @click="copy(createdKey?.secret_key)">复制</el-button>
      </div>
      <template #footer>
        <el-button type="primary" @click="secretVisible = false">我已保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { apiKeyApi, authApi } from '../api'
import type { ApiKey, ApiKeySecret } from '../types'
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

// ---------- API 密钥(AK/SK) ----------
const keys = ref<ApiKey[]>([])
const loadingKeys = ref(false)
const docsVisible = ref(false)
const createVisible = ref(false)
const creating = ref(false)
const newName = ref('')
const secretVisible = ref(false)
const createdKey = ref<ApiKeySecret | null>(null)

function fmtTime(v?: string | null): string {
  if (!v) return ''
  return new Date(v).toLocaleString('zh-CN', { hour12: false })
}

async function loadKeys() {
  loadingKeys.value = true
  try {
    keys.value = await apiKeyApi.list()
  } catch {
    // ignore
  } finally {
    loadingKeys.value = false
  }
}

function openCreate() {
  newName.value = ''
  createVisible.value = true
}

async function onCreate() {
  creating.value = true
  try {
    createdKey.value = await apiKeyApi.create(newName.value.trim())
    createVisible.value = false
    secretVisible.value = true
    await loadKeys()
  } catch {
    // ignore
  } finally {
    creating.value = false
  }
}

async function onToggleStatus(row: ApiKey) {
  const next = row.status === 'active' ? 'disabled' : 'active'
  try {
    await apiKeyApi.setStatus(row.id, next)
    ElMessage.success(next === 'active' ? '已启用' : '已禁用')
    await loadKeys()
  } catch {
    // ignore
  }
}

async function onDelete(row: ApiKey) {
  try {
    await apiKeyApi.remove(row.id)
    ElMessage.success('已删除')
    await loadKeys()
  } catch {
    // ignore
  }
}

async function copy(text?: string) {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制')
  } catch {
    ElMessage.warning('复制失败,请手动选择复制')
  }
}

onMounted(loadKeys)
</script>

<style scoped>
.profile-card {
  max-width: 860px;
  background: #fff; border: 1px solid var(--border); border-radius: 8px; padding: 24px 28px;
}
.info-row { display: flex; gap: 16px; padding: 6px 0; font-size: 14px; }
.info-row .label { width: 70px; color: var(--text-secondary); }
.hint-text { font-size: 13px; color: var(--text-secondary); margin: 0 0 4px; line-height: 1.7; }
.mono { font-family: 'SF Mono', Menlo, Consolas, monospace; font-size: 13px; }
.docs-box {
  background: #f7f8fa; border: 1px solid var(--border); border-radius: 6px;
  padding: 12px 16px; margin: 8px 0 4px; font-size: 13px;
}
.docs-box p { margin: 6px 0; }
.docs-box pre {
  background: #282c34; color: #abb2bf; border-radius: 6px; padding: 10px 12px;
  font-size: 12px; line-height: 1.6; overflow-x: auto; margin: 6px 0;
}
.secret-row { display: flex; align-items: center; gap: 10px; padding: 8px 0; }
.secret-row .label { width: 90px; color: var(--text-secondary); font-size: 13px; }
</style>
