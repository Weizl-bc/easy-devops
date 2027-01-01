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
      meta: { public: true, titleKey: 'nav.login' },
    },
    {
      path: '/',
      component: AppLayout,
      children: [
        {
          path: '',
          name: 'dashboard',
          component: () => import('../views/DashboardView.vue'),
          meta: { titleKey: 'nav.dashboard' },
        },
        {
          path: 'nodes',
          name: 'nodes',
          component: () => import('../views/NodesView.vue'),
          meta: { titleKey: 'nav.nodes' },
        },
        {
          path: 'jobs',
          name: 'jobs',
          component: () => import('../views/JobsView.vue'),
          meta: { titleKey: 'nav.jobs' },
        },
        {
          path: 'jobs/new',
          name: 'job-new',
          component: () => import('../views/JobEditorView.vue'),
          meta: { titleKey: 'nav.jobNew' },
        },
        {
          path: 'jobs/:id/edit',
          name: 'job-edit',
          component: () => import('../views/JobEditorView.vue'),
          meta: { titleKey: 'nav.jobEdit' },
        },
        {
          path: 'executions',
          name: 'executions',
          component: () => import('../views/ExecutionsView.vue'),
          meta: { titleKey: 'nav.executions' },
        },
        {
          path: 'executions/:id',
          name: 'execution-detail',
          component: () => import('../views/ExecutionDetailView.vue'),
          meta: { titleKey: 'nav.executionDetail' },
        },
        {
          path: 'artifacts',
          name: 'artifacts',
          component: () => import('../views/ArtifactsView.vue'),
          meta: { titleKey: 'nav.artifacts' },
        },
        {
          path: 'settings',
          name: 'settings',
          component: () => import('../views/SettingsView.vue'),
          meta: { titleKey: 'nav.settings' },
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
