import type { BugStatus, BugSeverity, BugPriority } from '../types'

// Bug 状态
export const BUG_STATUS: Record<BugStatus, string> = {
  OPEN: '待处理',
  IN_PROGRESS: '处理中',
  RESOLVED: '已解决',
  CLOSED: '已关闭',
  REOPENED: '重新打开',
}

export const BUG_STATUS_OPTIONS = Object.entries(BUG_STATUS).map(([value, label]) => ({ value, label }))

// 严重程度
export const BUG_SEVERITY: Record<BugSeverity, string> = {
  BLOCKER: '阻塞',
  CRITICAL: '严重',
  MAJOR: '一般',
  MINOR: '轻微',
}

export const BUG_SEVERITY_OPTIONS = Object.entries(BUG_SEVERITY).map(([value, label]) => ({ value, label }))

// 严重程度标签颜色(克制配色)
export const SEVERITY_TAG_TYPE: Record<BugSeverity, string> = {
  BLOCKER: 'danger',
  CRITICAL: 'danger',
  MAJOR: 'warning',
  MINOR: 'info',
}

// 优先级
export const BUG_PRIORITY: Record<BugPriority, string> = {
  P0: 'P0 紧急',
  P1: 'P1 高',
  P2: 'P2 中',
  P3: 'P3 低',
}

export const BUG_PRIORITY_OPTIONS = Object.entries(BUG_PRIORITY).map(([value, label]) => ({ value, label }))

// 状态标签颜色
export const STATUS_TAG_TYPE: Record<BugStatus, string> = {
  OPEN: 'info',
  IN_PROGRESS: 'primary',
  RESOLVED: 'success',
  CLOSED: '',
  REOPENED: 'warning',
}

// Bug 类型
export const BUG_TYPES = ['功能问题', '界面问题', '性能问题', '数据问题', '兼容性问题', '安全问题', '其他']

// Bug 描述模板
export const BUG_TEMPLATE = `## 问题描述

描述出现的问题。

## 重现步骤

1.
2.
3.

## 预期结果

应该发生什么。

## 实际结果

实际发生了什么。

## 补充信息

其他信息。
`

// 格式化文件大小
export function formatSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / 1024 / 1024).toFixed(1) + ' MB'
}
