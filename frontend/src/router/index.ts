import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '../stores/user'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('../views/LoginView.vue'),
      meta: { public: true },
    },
    {
      path: '/',
      component: () => import('../layouts/MainLayout.vue'),
      children: [
        { path: '', redirect: '/bugs' },
        { path: 'bugs', name: 'bug-list', component: () => import('../views/bug/BugListView.vue') },
        { path: 'bugs/new', name: 'bug-create', component: () => import('../views/bug/BugCreateView.vue') },
        { path: 'bugs/:id', name: 'bug-detail', component: () => import('../views/bug/BugDetailView.vue') },
        { path: 'projects', name: 'projects', component: () => import('../views/admin/ProjectListView.vue') },
        { path: 'projects/:id', name: 'project-detail', component: () => import('../views/admin/ProjectDetailView.vue') },
        { path: 'admin/users', name: 'admin-users', component: () => import('../views/admin/UserListView.vue') },
        { path: 'profile', name: 'profile', component: () => import('../views/ProfileView.vue') },
        { path: 'dashboard', name: 'dashboard', component: () => import('../views/DashboardView.vue') },
      ],
    },
    { path: '/:pathMatch(.*)*', redirect: '/bugs' },
  ],
})

router.beforeEach((to) => {
  const userStore = useUserStore()
  if (!to.meta.public && !userStore.isLoggedIn) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
})

export default router
