import request from './request'
import type {
  User, UserOption, Project, ProjectMember, Bug, Comment, Attachment, BugHistory,
  Notification, Page, DashboardData, BugStatus, BugSeverity, BugPriority,
  ApiKey, ApiKeySecret,
} from '../types'

// ---------- 认证 ----------
export const authApi = {
  login: (data: { username: string; password: string }) =>
    request.post<{ token: string; user: User }>('/auth/login', data),
  me: () => request.get<User>('/users/me'),
  changePassword: (data: { old_password: string; new_password: string }) =>
    request.put('/users/me/password', data),
}

// ---------- 用户(管理员) ----------
export const userApi = {
  options: () => request.get<UserOption[]>('/users/options'),
  list: (params: { page: number; page_size: number; keyword?: string }) =>
    request.get<Page<User>>('/admin/users', { params }),
  create: (data: { username: string; password: string; nickname?: string; email?: string; role?: string }) =>
    request.post<User>('/admin/users', data),
  update: (id: number, data: Partial<{ nickname: string; email: string; role: string; status: string; new_password: string }>) =>
    request.put<User>(`/admin/users/${id}`, data),
}

// ---------- 项目 ----------
export const projectApi = {
  list: (includeArchived = false) =>
    request.get<Project[]>('/projects', { params: { include_archived: includeArchived } }),
  get: (id: number) =>
    request.get<{ project: Project; members: ProjectMember[] }>(`/projects/${id}`),
  create: (data: { name: string; key: string; description?: string }) =>
    request.post<Project>('/projects', data),
  update: (id: number, data: Partial<{ name: string; description: string; status: string }>) =>
    request.put<Project>(`/projects/${id}`, data),
  listMembers: (id: number) => request.get<ProjectMember[]>(`/projects/${id}/members`),
  addMember: (id: number, userId: number) =>
    request.post(`/projects/${id}/members`, { user_id: userId }),
  removeMember: (id: number, userId: number) =>
    request.delete(`/projects/${id}/members`, { params: { user_id: userId } }),
}

// ---------- Bug ----------
export interface BugListParams {
  project_id?: number
  status?: BugStatus | ''
  severity?: BugSeverity | ''
  priority?: BugPriority | ''
  bug_type?: string
  assignee_id?: number | ''
  creator_id?: number | ''
  keyword?: string
  unresolved?: boolean
  sort?: 'bug_no' | 'created_at' | 'updated_at'
  order?: 'asc' | 'desc'
  page?: number
  page_size?: number
}

export const bugApi = {
  list: (params: BugListParams) => request.get<Page<Bug>>('/bugs', { params }),
  get: (id: number) => request.get<Bug>(`/bugs/${id}`),
  create: (data: {
    project_id: number
    title: string
    severity: BugSeverity
    description?: string
    priority?: BugPriority
    bug_type?: string
    version?: string
    assignee_id?: number | null
  }) => request.post<Bug>('/bugs', data),
  update: (id: number, data: Partial<{
    title: string; description: string; status: BugStatus; severity: BugSeverity;
    priority: BugPriority; bug_type: string; version: string; assignee_id: number | null;
  }>) => request.put<Bug>(`/bugs/${id}`, data),
  remove: (id: number) => request.delete(`/bugs/${id}`),
  history: (id: number) => request.get<BugHistory[]>(`/bugs/${id}/history`),
  dashboard: () => request.get<DashboardData>('/dashboard'),
}

// ---------- 评论 ----------
export const commentApi = {
  list: (bugId: number) => request.get<Comment[]>(`/bugs/${bugId}/comments`),
  create: (bugId: number, content: string) =>
    request.post<Comment>(`/bugs/${bugId}/comments`, { content }),
}

// ---------- 附件 ----------
export const attachmentApi = {
  upload: (file: File | Blob, fileName: string, bugId?: number) => {
    const form = new FormData()
    form.append('file', file, fileName)
    return request.post<Attachment>('/attachments', form, {
      params: bugId ? { bug_id: bugId } : undefined,
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
  list: (bugId: number) => request.get<Attachment[]>(`/bugs/${bugId}/attachments`),
  remove: (id: number) => request.delete(`/attachments/${id}`),
}

// 附件下载地址(带 token 需要通过 xhr,预览直接用 url)
export function attachmentUrl(id: number): string {
  return `/api/v1/attachments/${id}`
}

// ---------- 通知 ----------
export const notificationApi = {
  list: (unreadOnly = false) =>
    request.get<{ items: Notification[]; unread_count: number }>('/notifications', {
      params: { unread_only: unreadOnly },
    }),
  unreadCount: () => request.get<{ unread_count: number }>('/notifications/unread_count'),
  markRead: (id: number) => request.put(`/notifications/${id}/read`),
  markAllRead: () => request.put('/notifications/read-all'),
}

// ---------- API 密钥(AK/SK) ----------
export const apiKeyApi = {
  list: () => request.get<ApiKey[]>('/apikeys'),
  create: (name: string) => request.post<ApiKeySecret>('/apikeys', { name }),
  setStatus: (id: number, status: 'active' | 'disabled') =>
    request.put<ApiKey>(`/apikeys/${id}/status`, { status }),
  remove: (id: number) => request.delete(`/apikeys/${id}`),
}
