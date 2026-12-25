import { createRouter, type RouterHistory } from 'vue-router'

import { useSession } from '@/stores/session'

declare module 'vue-router' {
  interface RouteMeta {
    /** Can be opened without a login. */
    public?: boolean
    title?: string
    /** For pages that are not built yet: the step in docs/PLAN.md. */
    step?: number
  }
}

const soon = () => import('@/views/SoonView.vue')

export function newRouter(history: RouterHistory) {
  const router = createRouter({
    history,
    routes: [
      { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { public: true, title: 'Log in' } },
      { path: '/register', name: 'register', component: () => import('@/views/RegisterView.vue'), meta: { public: true, title: 'Create an account' } },
      {
        path: '/',
        component: () => import('@/layouts/AppLayout.vue'),
        children: [
          { path: '', name: 'overview', component: () => import('@/views/OverviewView.vue'), meta: { title: 'Overview' } },
          { path: 'transactions', name: 'transactions', component: () => import('@/views/TransactionsView.vue'), meta: { title: 'Transactions' } },
          { path: 'accounts', name: 'accounts', component: () => import('@/views/AccountsView.vue'), meta: { title: 'Accounts' } },
          { path: 'budgets', name: 'budgets', component: () => import('@/views/BudgetsView.vue'), meta: { title: 'Budgets' } },
          { path: 'reports', name: 'reports', component: soon, meta: { title: 'Reports', step: 4 } },
          { path: 'recurring', name: 'recurring', component: soon, meta: { title: 'Recurring', step: 4 } },
          { path: 'settings', name: 'settings', component: () => import('@/views/SettingsView.vue'), meta: { title: 'Settings' } },
        ],
      },
      { path: '/:path(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue'), meta: { public: true, title: 'Page not found' } },
    ],
    scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
  })

  // Every page needs a login, unless it says otherwise. This is only for convenience: what really
  // protects the data is the check in each service.
  router.beforeEach(async (to) => {
    const session = useSession()
    await session.start()
    if (session.unavailable) return true // App.vue shows a message instead of the page
    if (!to.meta.public && !session.user) return { name: 'login', query: to.fullPath === '/' ? {} : { next: to.fullPath } }
    if (session.user && (to.name === 'login' || to.name === 'register')) return { name: 'overview' }
  })
  router.afterEach((to) => {
    document.title = to.meta.title ? `${to.meta.title} - Alir` : 'Alir'
  })
  return router
}

/** Where to go after a login. Only addresses of this app, so nobody can send a link that leads elsewhere. */
export function nextPage(next: unknown): string {
  return typeof next === 'string' && /^\/(?![/\\])/.test(next) ? next : '/'
}
