import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

import AuthLayout from '@/layouts/AuthLayout.vue'
import AppLayout from '@/layouts/AppLayout.vue'

import LoginView from '@/views/LoginView.vue'
import UsersView from '@/views/UsersView.vue'
import AccessRequestsView from '@/views/AccessRequestsView.vue'
import XrayClientsView from '@/views/XrayClientsView.vue'
import MyClientView from '@/views/MyClientView.vue'
import AuditView from '@/views/AuditView.vue'
import PoliciesView from '@/views/PoliciesView.vue'
import NotFoundView from '@/views/NotFoundView.vue'
import ForbiddenView from '@/views/ForbiddenView.vue'

declare module 'vue-router' {
  interface RouteMeta {
    requiresAuth?: boolean
    roles?: string[]
    guestOnly?: boolean
  }
}

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: () => {
      const auth = useAuthStore()
      return auth.isAuthenticated ? auth.defaultRoute() : '/login'
    },
  },
  {
    path: '/login',
    component: AuthLayout,
    children: [
      { path: '', name: 'login', component: LoginView, meta: { guestOnly: true } },
    ],
  },
  {
    path: '/',
    component: AppLayout,
    children: [
      {
        path: 'users',
        name: 'users',
        component: UsersView,
        meta: { requiresAuth: true, roles: ['admin'] },
      },
      {
        path: 'access-requests',
        name: 'access-requests',
        component: AccessRequestsView,
        meta: { requiresAuth: true },
      },
      {
        path: 'clients',
        name: 'clients',
        component: XrayClientsView,
        meta: { requiresAuth: true, roles: ['admin'] },
      },
      {
        path: 'my-client',
        name: 'my-client',
        component: MyClientView,
        meta: { requiresAuth: true },
      },
      {
        path: 'audit',
        name: 'audit',
        component: AuditView,
        meta: { requiresAuth: true, roles: ['admin', 'auditor'] },
      },
      {
        path: 'policies',
        name: 'policies',
        component: PoliciesView,
        meta: { requiresAuth: true, roles: ['admin', 'manager', 'auditor'] },
      },
      { path: 'forbidden', name: 'forbidden', component: ForbiddenView },
    ],
  },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundView },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to) => {
  const auth = useAuthStore()

  if (to.meta.guestOnly && auth.isAuthenticated) {
    return auth.defaultRoute()
  }
  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (to.meta.roles && to.meta.roles.length > 0) {
    if (!auth.role || !to.meta.roles.includes(auth.role)) {
      return '/forbidden'
    }
  }
  return true
})

export default router
