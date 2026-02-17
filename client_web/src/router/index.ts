import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuth } from '../composables/useAuth'

const routes: RouteRecordRaw[] = [
  { path: '/', redirect: '/auth' },
  { 
    path: '/auth', 
    name: 'auth', 
    component: () => import('../pages/AuthPage.vue'),
    meta: { requiresGuest: true }
  },
  { 
    path: '/applets', 
    name: 'applets', 
    component: () => import('../pages/AppletsPage.vue'),
    meta: { requiresAuth: true }
  },
  { 
    path: '/services', 
    name: 'services', 
    component: () => import('../pages/ServicesPage.vue'),
    meta: { requiresAuth: true }
  },
  { 
    path: '/create', 
    name: 'create', 
    component: () => import('../pages/CreateAreaPage.vue'),
    meta: { requiresAuth: true }
  },
  { 
    path: '/areas/:id/edit',
    name: 'edit-area',
    component: () => import('../pages/EditAreaPage.vue'),
    meta: { requiresAuth: true }
  },
  { 
    path: '/connections', 
    name: 'connections', 
    component: () => import('../pages/ConnectionsPage.vue'),
    meta: { requiresAuth: false }
  },
  { 
    path: '/profile', 
    name: 'profile', 
    component: () => import('../pages/ProfilePage.vue'),
    meta: { requiresAuth: true }
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() { return { top: 0 } }
})

router.beforeEach((to, from, next) => {
  const { isAuthenticated } = useAuth()
  const hasToken = !!localStorage.getItem('token')
  const hasTokenInUrl = !!to.query.token && to.query.status === 'success'
  
  if (to.meta.requiresAuth && !isAuthenticated.value && !hasToken && !hasTokenInUrl) {
    return next('/auth')
  }

  if (to.meta.requiresGuest && isAuthenticated.value) {
    return next('/applets')
  }

  next()
})

export default router
