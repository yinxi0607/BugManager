<template>
  <div class="page" v-if="bug">
    <!-- 顶部 -->
    <div class="detail-header">
      <div class="back-link">
        <el-button link @click="router.back()">← 返回</el-button>
      </div>
      <h2 class="detail-title">
        <span class="bug-no">{{ bug.bug_no }}</span>
        <span class="title-text" @click="editTitle" title="点击编辑标题">{{ bug.title }}</span>
        <el-icon v-if="canEdit" class="edit-icon" @click="editTitle"><Edit /></el-icon>
      </h2>
      <div class="detail-tags">
        <span class="status-pill" :class="bug.status">
          <span class="status-dot" :class="bug.status"></span>{{ BUG_STATUS[bug.status] }}
        </span>
        <span :class="['sev-pill', 'sev-' + bug.severity]">{{ BUG_SEVERITY[bug.severity] }}</span>
        <span :class="['prio-badge', 'prio-' + bug.priority]">{{ bug.priority }}</span>
        <span v-if="bug.bug_type" class="type-pill">{{ bug.bug_type }}</span>
      </div>
    </div>

    <div class="detail-body">
      <!-- 左侧主体 -->
      <div class="detail-main">
        <!-- 描述 -->
        <div class="section">
          <div class="section-header">
            <span class="section-title">描述</span>
            <el-button v-if="canEdit" link size="small" @click="editingDesc = !editingDesc">
              {{ editingDesc ? '取消' : '编辑' }}
            </el-button>
          </div>
          <div v-if="!editingDesc" class="desc-content">
            <MarkdownView v-if="bug.description" :content="bug.description" />
            <div v-else class="empty-desc">暂无描述</div>
          </div>
          <div v-else class="desc-edit">
            <MarkdownEditor v-model="descDraft" :rows="12" :bug-id="bug.id" />
            <div class="desc-edit-actions">
              <el-button type="primary" size="small" :loading="saving" @click="saveDesc">保存</el-button>
              <el-button size="small" @click="editingDesc = false">取消</el-button>
            </div>
          </div>
        </div>

        <!-- 附件 -->
        <div class="section" v-if="attachments.length">
          <div class="section-header">
            <span class="section-title">附件 ({{ attachments.length }})</span>
          </div>
          <div class="attach-list">
            <div v-for="a in attachments" :key="a.id" class="attach-item">
              <img v-if="isImage(a) && imgUrls[a.id]" :src="imgUrls[a.id]" class="attach-thumb" @click="preview(a)" />
              <span v-else class="attach-icon">📄</span>
              <div class="attach-info">
                <a :href="imgUrls[a.id] || '#'" target="_blank" class="attach-name" @click.prevent="!imgUrls[a.id] && ElMessage.warning('附件加载中,请稍候')">{{ a.file_name }}</a>
                <span class="attach-meta">{{ formatSize(a.file_size) }} · {{ userName(a.uploader) }}</span>
              </div>
              <el-button
                v-if="userStore.isAdmin || a.uploaded_by === userStore.user?.id"
                link type="danger" size="small" @click="removeAttach(a)"
              >删除</el-button>
            </div>
          </div>
        </div>

        <!-- 评论 -->
        <div class="section">
          <div class="section-header">
            <span class="section-title">评论 ({{ comments.length }})</span>
          </div>
          <div v-if="comments.length === 0" class="empty-desc">暂无评论</div>
          <div v-for="c in comments" :key="c.id" class="comment-item">
            <el-avatar :size="28" class="c-avatar">{{ initial(userName(c.user)) }}</el-avatar>
            <div class="c-body">
              <div class="c-header">
                <span class="c-author">{{ userName(c.user) }}</span>
                <span class="c-time">{{ fullTime(c.created_at) }}</span>
              </div>
              <div class="c-content"><MarkdownView :content="c.content" /></div>
            </div>
          </div>

          <!-- 发评论 -->
          <div class="comment-form">
            <MarkdownEditor v-model="commentDraft" :rows="4" :bug-id="bug.id" />
            <div class="comment-actions">
              <el-button type="primary" size="small" :loading="commenting" @click="submitComment">
                评论(Ctrl+Enter)
              </el-button>
            </div>
          </div>
        </div>

        <!-- 操作历史 -->
        <div class="section">
          <div class="section-header"><span class="section-title">操作历史</span></div>
          <el-timeline v-if="history.length" style="padding-left: 4px">
            <el-timeline-item
              v-for="h in history" :key="h.id" :timestamp="fullTime(h.created_at)"
              placement="top" size="normal"
            >
              <div class="history-item">
                <b>{{ userName(h.user) }}</b>
                <template v-if="h.action === 'create'"> 创建了 Bug</template>
                <template v-else-if="h.action === 'comment'"> 添加了评论:{{ truncateText(h.new_value, 60) }}</template>
                <template v-else-if="h.action === 'attachment'"> 上传了附件 {{ h.new_value }}</template>
                <template v-else-if="h.action === 'attachment_delete'"> 删除了附件 {{ h.old_value }}</template>
                <template v-else>
                  修改了{{ h.field }}:
                  <span v-if="h.field === '描述'">见编辑记录</span>
                  <template v-else>{{ h.old_value || '空' }} → {{ h.new_value || '空' }}</template>
                </template>
              </div>
            </el-timeline-item>
          </el-timeline>
          <div v-else class="empty-desc">暂无历史</div>
        </div>
      </div>

      <!-- 右侧字段 -->
      <div class="detail-side">
        <div class="side-card">
          <!-- 状态 -->
          <div class="side-field">
            <div class="side-label">状态</div>
            <el-select :model-value="bug.status" size="small" style="width: 100%" @change="changeStatus">
              <el-option v-for="o in BUG_STATUS_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </div>

          <!-- 负责人 -->
          <div class="side-field">
            <div class="side-label">负责人</div>
            <el-select
              :model-value="bug.assignee_id ?? undefined" size="small" filterable clearable
              :disabled="!canEditFields" placeholder="未指派" style="width: 100%" @change="changeAssignee"
            >
              <el-option v-for="m in members" :key="m.user_id" :label="userName(m.user)" :value="m.user_id" />
              <template #empty>
                <div class="members-empty">
                  <div>该项目还没有成员</div>
                  <div class="members-empty-tip">只有项目成员可被指派,请到「项目管理 → 成员」中添加</div>
                </div>
              </template>
            </el-select>
          </div>

          <!-- 严重程度 -->
          <div class="side-field">
            <div class="side-label">严重程度</div>
            <el-select :model-value="bug.severity" size="small" :disabled="!canEditFields" style="width: 100%" @change="(v: string) => changeField('severity', v)">
              <el-option v-for="o in BUG_SEVERITY_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </div>

          <!-- 优先级 -->
          <div class="side-field">
            <div class="side-label">优先级</div>
            <el-select :model-value="bug.priority" size="small" :disabled="!canEditFields" style="width: 100%" @change="(v: string) => changeField('priority', v)">
              <el-option v-for="o in BUG_PRIORITY_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </div>

          <!-- Bug 类型 -->
          <div class="side-field">
            <div class="side-label">Bug 类型</div>
            <el-select
              :model-value="bug.bug_type || undefined" size="small" clearable
              :disabled="!canEditFields" placeholder="未设置" style="width: 100%" @change="(v: string) => changeField('bug_type', v ?? '')"
            >
              <el-option v-for="t in BUG_TYPES" :key="t" :label="t" :value="t" />
            </el-select>
          </div>

          <!-- 影响版本 -->
          <div class="side-field">
            <div class="side-label">影响版本</div>
            <el-input
              v-if="editingVersion" v-model="versionDraft" size="small"
              @keyup.enter="saveVersion" @blur="saveVersion" placeholder="输入版本号"
            />
            <div v-else class="side-value clickable" @click="startEditVersion">
              {{ bug.version || '未设置' }}
            </div>
          </div>

          <el-divider style="margin: 12px 0" />

          <div class="side-field">
            <div class="side-label">所属项目</div>
            <div class="side-value">{{ bug.project?.key }} {{ bug.project?.name }}</div>
          </div>
          <div class="side-field">
            <div class="side-label">创建人</div>
            <div class="side-value">{{ userName(bug.creator) }}</div>
          </div>
          <div class="side-field">
            <div class="side-label">创建时间</div>
            <div class="side-value">{{ fullTime(bug.created_at) }}</div>
          </div>
          <div class="side-field">
            <div class="side-label">更新时间</div>
            <div class="side-value">{{ fullTime(bug.updated_at) }}</div>
          </div>
          <div class="side-field" v-if="bug.resolved_at">
            <div class="side-label">解决时间</div>
            <div class="side-value">{{ fullTime(bug.resolved_at) }}</div>
          </div>

          <el-divider style="margin: 12px 0" />
          <el-upload
            :show-file-list="false" :before-upload="uploadAttach" multiple
            accept="image/*,.log,.txt,.zip,.gz,.pdf"
          >
            <el-button size="small" style="width: 100%">上传附件</el-button>
          </el-upload>
          <el-button
            v-if="userStore.isAdmin" type="danger" plain size="small"
            style="width: 100%; margin: 8px 0 0" @click="deleteBug"
          >删除 Bug</el-button>
        </div>
      </div>
    </div>
  </div>

  <!-- 加载中 -->
  <div v-else class="page" style="padding-top: 80px; text-align: center">
    <el-icon class="is-loading" :size="28"><Loading /></el-icon>
  </div>

  <!-- 图片预览 -->
  <el-dialog v-model="previewVisible" width="70%" top="5vh">
    <img :src="previewSrc" style="width: 100%" />
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Edit, Loading } from '@element-plus/icons-vue'
import { bugApi, commentApi, attachmentApi, projectApi } from '../../api'
import { useUserStore } from '../../stores/user'
import {
  BUG_STATUS, BUG_STATUS_OPTIONS, BUG_SEVERITY, BUG_SEVERITY_OPTIONS,
  BUG_PRIORITY_OPTIONS, SEVERITY_TAG_TYPE, STATUS_TAG_TYPE, BUG_TYPES, formatSize,
} from '../../constants'
import type { Bug, Comment, Attachment, BugHistory, ProjectMember, User, BugStatus, BugSeverity, BugPriority } from '../../types'
import MarkdownView from '../../components/MarkdownView.vue'
import MarkdownEditor from '../../components/MarkdownEditor.vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const bug = ref<Bug | null>(null)
const comments = ref<Comment[]>([])
const attachments = ref<Attachment[]>([])
const history = ref<BugHistory[]>([])
const members = ref<ProjectMember[]>([])

// 字段编辑权限:创建人 / 负责人 / 管理员(与后端 1311 规则一致);状态所有成员可改
const canEditFields = computed(() => {
  if (!bug.value) return false
  const uid = userStore.user?.id
  return !!userStore.isAdmin || bug.value.creator_id === uid || bug.value.assignee_id === uid
})

const editingDesc = ref(false)
const descDraft = ref('')
const saving = ref(false)
const commenting = ref(false)
const commentDraft = ref('')
const editingVersion = ref(false)
const versionDraft = ref('')
const previewVisible = ref(false)
const previewSrc = ref('')

const bugId = computed(() => Number(route.params.id))
const canEdit = computed(() => !!bug.value)

function userName(u?: User | null): string {
  if (!u) return '-'
  return u.nickname || u.username
}
function initial(name: string): string {
  return (name || '?').slice(0, 1)
}
function fullTime(t: string): string {
  return new Date(t).toLocaleString('zh-CN', {
    year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
  })
}
function truncateText(s: string, n: number): string {
  return s.length > n ? s.slice(0, n) + '...' : s
}
function isImage(a: Attachment): boolean {
  return a.content_type.startsWith('image/')
}

// 附件需要带 JWT,通过 fetch 拉 blob 后生成 URL
const imgUrls = ref<Record<number, string>>({})

async function loadAttachmentUrl(id: number): Promise<string> {
  if (imgUrls.value[id]) return imgUrls.value[id]
  const token = localStorage.getItem('token') || ''
  const resp = await fetch(`/api/v1/attachments/${id}`, { headers: { Authorization: `Bearer ${token}` } })
  if (!resp.ok) throw new Error('加载附件失败')
  const blob = await resp.blob()
  const url = URL.createObjectURL(blob)
  imgUrls.value = { ...imgUrls.value, [id]: url }
  return url
}

async function loadAll() {
  const data = await bugApi.get(bugId.value)
  bug.value = data
  const [cs, as, hs, ms] = await Promise.all([
    commentApi.list(bugId.value),
    attachmentApi.list(bugId.value),
    bugApi.history(bugId.value),
    projectApi.listMembers(data.project_id).catch(() => []),
  ])
  comments.value = cs
  attachments.value = as
  history.value = hs
  members.value = ms
  descDraft.value = data.description
  // 预加载附件(图片显示缩略图;其他文件点击下载)
  attachments.value.forEach((a) => { loadAttachmentUrl(a.id).catch(() => {}) })
}

// 修改字段
async function changeStatus(v: BugStatus) {
  if (!bug.value) return
  const old = bug.value.status
  bug.value.status = v
  try {
    bug.value = await bugApi.update(bugId.value, { status: v })
    ElMessage.success(`状态已修改为 ${BUG_STATUS[v]}`)
    history.value = await bugApi.history(bugId.value)
  } catch {
    bug.value!.status = old
  }
}

async function changeAssignee(v: number | undefined) {
  if (!bug.value) return
  try {
    bug.value = await bugApi.update(bugId.value, { assignee_id: v ?? 0 })
    ElMessage.success('负责人已更新')
    history.value = await bugApi.history(bugId.value)
  } catch {
    // ignore
  }
}

async function changeField(field: 'severity' | 'priority' | 'bug_type', v: BugSeverity | BugPriority | string) {
  if (!bug.value) return
  try {
    bug.value = await bugApi.update(bugId.value, { [field]: v } as never)
    ElMessage.success('已更新')
    history.value = await bugApi.history(bugId.value)
  } catch {
    // ignore
  }
}

function editTitle() {
  if (!bug.value) return
  ElMessageBox.prompt('修改标题', '编辑标题', {
    inputValue: bug.value.title,
    inputValidator: (v: string) => !!v?.trim() || '标题不能为空',
  }).then(async ({ value }) => {
    bug.value = await bugApi.update(bugId.value, { title: value.trim() })
    ElMessage.success('标题已更新')
    history.value = await bugApi.history(bugId.value)
  }).catch(() => {})
}

async function saveDesc() {
  if (!bug.value) return
  saving.value = true
  try {
    bug.value = await bugApi.update(bugId.value, { description: descDraft.value })
    editingDesc.value = false
    ElMessage.success('描述已更新')
    history.value = await bugApi.history(bugId.value)
  } finally {
    saving.value = false
  }
}

function startEditVersion() {
  versionDraft.value = bug.value?.version || ''
  editingVersion.value = true
}
async function saveVersion() {
  editingVersion.value = false
  if (!bug.value || versionDraft.value === bug.value.version) return
  bug.value = await bugApi.update(bugId.value, { version: versionDraft.value })
  ElMessage.success('影响版本已更新')
  history.value = await bugApi.history(bugId.value)
}

async function submitComment() {
  if (!commentDraft.value.trim()) {
    ElMessage.warning('请输入评论内容')
    return
  }
  commenting.value = true
  try {
    await commentApi.create(bugId.value, commentDraft.value.trim())
    commentDraft.value = ''
    comments.value = await commentApi.list(bugId.value)
    history.value = await bugApi.history(bugId.value)
    ElMessage.success('评论成功')
  } finally {
    commenting.value = false
  }
}

async function uploadAttach(file: File): Promise<boolean> {
  try {
    await attachmentApi.upload(file, file.name, bugId.value)
    attachments.value = await attachmentApi.list(bugId.value)
    history.value = await bugApi.history(bugId.value)
    ElMessage.success('附件上传成功')
  } catch {
    // ignore
  }
  return false
}

async function removeAttach(a: Attachment) {
  try {
    await ElMessageBox.confirm(`确定删除附件「${a.file_name}」?`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  await attachmentApi.remove(a.id)
  attachments.value = attachments.value.filter((x) => x.id !== a.id)
  history.value = await bugApi.history(bugId.value)
  ElMessage.success('已删除')
}

async function deleteBug() {
  try {
    await ElMessageBox.confirm(`确定删除 Bug ${bug.value?.bug_no}?此操作不可恢复!`, '危险操作', {
      type: 'error', confirmButtonText: '删除', confirmButtonClass: 'el-button--danger',
    })
  } catch {
    return
  }
  await bugApi.remove(bugId.value)
  ElMessage.success('已删除')
  router.push('/bugs')
}

function preview(a: Attachment) {
  loadAttachmentUrl(a.id).then((url) => {
    previewSrc.value = url
    previewVisible.value = true
  })
}

function onKey(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter' && commentDraft.value.trim()) {
    submitComment()
  }
}

onMounted(() => {
  document.addEventListener('keydown', onKey)
  loadAll().catch(() => {})
})

// 从通知/链接跳转到另一个 Bug 时重新加载
watch(() => route.params.id, (newId, oldId) => {
  if (newId && newId !== oldId) {
    bug.value = null
    comments.value = []
    attachments.value = []
    history.value = []
    Object.values(imgUrls.value).forEach((url) => URL.revokeObjectURL(url))
    imgUrls.value = {}
    loadAll().catch(() => {})
  }
})
onUnmounted(() => {
  document.removeEventListener('keydown', onKey)
  Object.values(imgUrls.value).forEach((url) => URL.revokeObjectURL(url))
})
</script>

<style scoped>
/* ===== 顶部 ===== */
.detail-header { margin-bottom: 20px; }
.back-link { margin-bottom: 10px; }
.back-link .el-button { color: var(--text-secondary); font-size: 13px; }
.back-link .el-button:hover { color: var(--primary); }

.detail-title {
  display: flex; align-items: center; gap: 12px;
  font-size: 21px; font-weight: 650; margin: 0 0 10px;
  letter-spacing: -0.3px; flex-wrap: wrap;
}
.detail-title .bug-no {
  color: var(--text-secondary); font-family: var(--font-mono);
  font-size: 16px; font-weight: 600;
}
.title-text { cursor: pointer; border-radius: 4px; padding: 2px 4px; margin-left: -4px; transition: background 0.15s; }
.title-text:hover { background: var(--primary-light); }
.edit-icon { color: var(--text-secondary); cursor: pointer; font-size: 15px; }
.edit-icon:hover { color: var(--primary); }

.detail-tags { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }

/* 状态药丸 */
.status-pill {
  display: inline-flex; align-items: center; padding: 3px 10px;
  border-radius: 14px; font-size: 12px; font-weight: 600;
}
.status-pill.OPEN, .status-pill.REOPENED { background: #fff8e6; color: #9a6700; }
.status-pill.IN_PROGRESS { background: var(--primary-light); color: var(--primary); }
.status-pill.RESOLVED { background: #dafbe1; color: #1a7f37; }
.status-pill.CLOSED { background: #f0f0f4; color: #57606a; }

/* 严重程度药丸 */
.sev-pill { display: inline-block; padding: 3px 10px; border-radius: 14px; font-size: 12px; font-weight: 600; }
.sev-BLOCKER { background: #ffebe9; color: #cf222e; }
.sev-CRITICAL { background: #fff1e5; color: #bc4c00; }
.sev-MAJOR { background: #fff8e6; color: #9a6700; }
.sev-MINOR { background: #f0f0f4; color: #57606a; }

.prio-badge {
  display: inline-block; padding: 2px 9px; border-radius: 12px;
  font-size: 11.5px; font-weight: 700; font-family: var(--font-mono);
}
.prio-P0 { background: #ffebe9; color: #cf222e; }
.prio-P1 { background: #fff1e5; color: #bc4c00; }
.prio-P2 { background: #fff8e6; color: #9a6700; }
.prio-P3 { background: #f0f0f4; color: #57606a; }

.type-pill {
  display: inline-block; padding: 3px 10px; border-radius: 14px;
  background: #f0f0f4; color: #57606a; font-size: 12px; font-weight: 500;
}

/* ===== 布局 ===== */
.detail-body { display: flex; gap: 20px; align-items: flex-start; }
.detail-main { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 16px; }

/* 左侧 section 卡片 */
.section {
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 18px 20px;
  box-shadow: var(--shadow-sm);
}
.section-header {
  display: flex; justify-content: space-between; align-items: center;
  margin-bottom: 12px;
}
.section-title { font-weight: 650; font-size: 14px; }

.empty-desc {
  color: var(--text-secondary); font-size: 13px;
  padding: 16px; text-align: center;
  background: #fafafa; border-radius: 8px; border: 1px dashed var(--border);
}

.desc-edit-actions { display: flex; gap: 8px; margin-top: 10px; justify-content: flex-end; }

.members-empty { padding: 10px 4px; text-align: center; font-size: 13px; color: var(--text-secondary); }
.members-empty-tip { font-size: 12px; margin-top: 4px; opacity: 0.75; line-height: 1.5; }

/* 附件 */
.attach-list { display: flex; flex-direction: column; gap: 8px; }
.attach-item {
  display: flex; align-items: center; gap: 12px;
  padding: 9px 12px; background: #fafafa;
  border: 1px solid var(--border-light); border-radius: 8px;
  transition: all 0.14s;
}
.attach-item:hover { border-color: var(--primary); background: #fdfdfe; }
.attach-thumb {
  width: 48px; height: 48px; object-fit: cover; border-radius: 6px;
  border: 1px solid var(--border); cursor: zoom-in;
}
.attach-icon { font-size: 22px; width: 48px; text-align: center; }
.attach-info { flex: 1; min-width: 0; }
.attach-name {
  font-size: 13px; font-weight: 500; color: var(--text);
  display: block; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
}
.attach-name:hover { color: var(--primary); }
.attach-meta { font-size: 12px; color: var(--text-secondary); }

/* 评论 */
.comment-item {
  display: flex; gap: 12px; padding: 14px 0;
  border-bottom: 1px solid var(--border-light);
}
.comment-item:first-of-type { border-top: 1px solid var(--border-light); }
.c-avatar { flex-shrink: 0; font-weight: 600; }
.c-body { flex: 1; min-width: 0; }
.c-header { display: flex; align-items: baseline; gap: 10px; margin-bottom: 5px; }
.c-author { font-weight: 600; font-size: 13.5px; }
.c-time { font-size: 12px; color: var(--text-secondary); }
.c-content { font-size: 13.5px; }

.comment-form { margin-top: 16px; }
.comment-actions { display: flex; justify-content: flex-end; margin-top: 8px; }

/* 历史 */
.history-item { font-size: 13px; color: var(--text-secondary); line-height: 1.6; }

/* ===== 右侧属性栏 ===== */
.detail-side { width: 280px; flex-shrink: 0; position: sticky; top: 74px; }
.side-card {
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 6px 16px;
  box-shadow: var(--shadow-sm);
}
.side-field {
  padding: 11px 0;
  border-bottom: 1px solid var(--border-light);
}
.side-field:last-child { border-bottom: none; }
.side-label {
  font-size: 11px; color: var(--text-secondary); font-weight: 600;
  text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 6px;
}

/* 响应式:侧栏移到下方 */
@media (max-width: 900px) {
  .detail-body { flex-direction: column; }
  .detail-side { width: 100%; position: static; }
}
</style>
