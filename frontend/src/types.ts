// 统一类型定义
export interface UserOption {
  id: number
  username: string
  nickname: string
}

export interface User {
  id: number
  username: string
  nickname: string
  email: string
  role: 'admin' | 'user'
  status: 'active' | 'disabled'
  created_at: string
  updated_at: string
}

export interface Project {
  id: number
  name: string
  key: string
  description: string
  status: 'active' | 'archived'
  created_by: number
  creator?: User
  created_at: string
  updated_at: string
}

export interface ProjectMember {
  id: number
  project_id: number
  user_id: number
  user?: User
  created_at: string
}

export type BugStatus = 'OPEN' | 'IN_PROGRESS' | 'RESOLVED' | 'CLOSED' | 'REOPENED'
export type BugSeverity = 'BLOCKER' | 'CRITICAL' | 'MAJOR' | 'MINOR'
export type BugPriority = 'P0' | 'P1' | 'P2' | 'P3'

export interface Bug {
  id: number
  project_id: number
  bug_no: string
  title: string
  description: string
  status: BugStatus
  severity: BugSeverity
  priority: BugPriority
  bug_type: string
  version: string
  creator_id: number
  assignee_id: number | null
  resolver_id: number | null
  resolved_at: string | null
  closed_at: string | null
  created_at: string
  updated_at: string
  project?: Project
  creator?: User
  assignee?: User | null
  resolver?: User | null
}

export interface Comment {
  id: number
  bug_id: number
  user_id: number
  content: string
  deleted: boolean
  user?: User
  created_at: string
  updated_at: string
}

export interface Attachment {
  id: number
  bug_id: number
  comment_id: number
  file_name: string
  file_path: string
  file_size: number
  content_type: string
  uploaded_by: number
  uploader?: User
  created_at: string
}

export interface BugHistory {
  id: number
  bug_id: number
  user_id: number
  action: 'create' | 'update' | 'comment' | 'attachment' | 'attachment_delete'
  field: string
  old_value: string
  new_value: string
  created_at: string
  user?: User
}

export interface Notification {
  id: number
  user_id: number
  bug_id: number
  bug_no: string
  bug_title: string
  content: string
  read: boolean
  created_at: string
}

export interface Page<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface ApiKey {
  id: number
  user_id: number
  access_key: string
  name: string
  status: 'active' | 'disabled'
  last_used_at: string | null
  created_at: string
  updated_at: string
}

// 创建成功时的一次性完整密钥(SK 之后不再展示)
export interface ApiKeySecret {
  id: number
  access_key: string
  secret_key: string
  name: string
  status: 'active' | 'disabled'
}

export interface DashboardData {
  open_count: number
  progress_count: number
  resolved_count: number
  today_count: number
  latest: Bug[]
  mine: Bug[]
}
