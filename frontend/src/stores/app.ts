import { defineStore } from 'pinia'
import type { Project } from '../types'
import { projectApi } from '../api'

// 全局项目列表(侧边栏/筛选共用)
export const useAppStore = defineStore('app', {
  state: () => ({
    projects: [] as Project[],
    loaded: false,
  }),
  actions: {
    async loadProjects(force = false) {
      if (this.loaded && !force) return
      try {
        this.projects = await projectApi.list()
        this.loaded = true
      } catch {
        // 错误已在拦截器提示
      }
    },
  },
})
