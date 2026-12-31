import { createRouter, createWebHistory } from 'vue-router'
import { getToken } from '../api'
import AppLayout from '../components/AppLayout.vue'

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
      component: AppLayout,
      children: [
        {
          path: '',
          name: 'dashboard',
          component: () => import('../views/DashboardView.vue'),
          meta: { title: '仪表盘' },
        },
        {
          path: 'nodes',
          name: 'nodes',
          component: () => import('../views/NodesView.vue'),
          meta: { title: '节点管理' },
        },
        {
          path: 'jobs',
          name: 'jobs',
          component: () => import('../views/JobsView.vue'),
          meta: { title: '部署任务' },
        },
        {
          path: 'jobs/new',
          name: 'job-new',
          component: () => import('../views/JobEditorView.vue'),
          meta: { title: '新建任务' },
        },
        {
          path: 'jobs/:id/edit',
          name: 'job-edit',
          component: () => import('../views/JobEditorView.vue'),
          meta: { title: '编辑任务' },
        },
        {
          path: 'executions',
          name: 'executions',
          component: () => import('../views/ExecutionsView.vue'),
          meta: { title: '触发记录' },
        },
        {
          path: 'executions/:id',
          name: 'execution-detail',
          component: () => import('../views/ExecutionDetailView.vue'),
          meta: { title: '执行详情' },
        },
        {
          path: 'artifacts',
          name: 'artifacts',
          component: () => import('../views/ArtifactsView.vue'),
          meta: { title: '离线产物分发' },
        },
        {
          path: 'settings',
          name: 'settings',
          component: () => import('../views/SettingsView.vue'),
          meta: { title: '系统设置' },
        },
      ],
    },
  ],
})

router.beforeEach((to) => {
  if (to.meta.public) return true
  if (!getToken()) {
    return { name: 'login' }
  }
  return true
})

export default router
