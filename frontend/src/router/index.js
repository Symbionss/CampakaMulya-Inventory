import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import PublicHomeView from '@/views/PublicHomeView.vue'
import LoginView from '@/views/LoginView.vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import AdminDashboardView from '@/views/admin/AdminDashboardView.vue'
import AdminItemsView from '@/views/admin/AdminItemsView.vue'
import AdminStockInView from '@/views/admin/AdminStockInView.vue'
import AdminStockOutView from '@/views/admin/AdminStockOutView.vue'
import AdminBorrowingsView from '@/views/admin/AdminBorrowingsView.vue'
import AdminReportsView from '@/views/admin/AdminReportsView.vue'
import AdminAnalyticsView from '@/views/admin/AdminAnalyticsView.vue'
import AdminSettingsView from '@/views/admin/AdminSettingsView.vue'

const routes = [
  {
    path: '/',
    name: 'public-home',
    component: PublicHomeView,
    meta: { title: 'Portal Inventaris Desa Campaka Mulya' },
  },
  {
    path: '/login',
    name: 'login',
    component: LoginView,
    meta: { title: 'Login Admin — Inventaris Desa Campaka Mulya', guestOnly: true },
  },
  {
    path: '/admin',
    component: AdminLayout,
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        name: 'admin-dashboard',
        component: AdminDashboardView,
        meta: { title: 'Dashboard Ringkas — Admin Desa Campaka Mulya', pageTitle: 'Dashboard Ringkas' },
      },
      {
        path: 'items',
        name: 'admin-items',
        component: AdminItemsView,
        meta: { title: 'Data Barang — Admin Desa Campaka Mulya', pageTitle: 'Data Barang' },
      },
      {
        path: 'stock-in',
        name: 'admin-stock-in',
        component: AdminStockInView,
        meta: { title: 'Barang Masuk — Admin Desa Campaka Mulya', pageTitle: 'Barang Masuk' },
      },
      {
        path: 'stock-out',
        name: 'admin-stock-out',
        component: AdminStockOutView,
        meta: { title: 'Barang Keluar — Admin Desa Campaka Mulya', pageTitle: 'Barang Keluar' },
      },
      {
        path: 'borrowings',
        name: 'admin-borrowings',
        component: AdminBorrowingsView,
        meta: {
          title: 'Kelola Peminjaman & Pengembalian — Admin Desa Campaka Mulya',
          pageTitle: 'Kelola Peminjaman & Pengembalian',
        },
      },
      {
        path: 'reports',
        name: 'admin-reports',
        component: AdminReportsView,
        meta: { title: 'Laporan — Admin Desa Campaka Mulya', pageTitle: 'Laporan Inventaris' },
      },
      {
        path: 'analytics',
        name: 'admin-analytics',
        component: AdminAnalyticsView,
        meta: { title: 'Analitik Grafik — Admin Desa Campaka Mulya', pageTitle: 'Analitik Grafik' },
      },
      {
        path: 'settings',
        name: 'admin-settings',
        component: AdminSettingsView,
        meta: { title: 'Pengaturan — Admin Desa Campaka Mulya', pageTitle: 'Pengaturan QRIS & WhatsApp' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/',
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()

  if (to.matched.some((r) => r.meta.requiresAuth)) {
    // Jangan hanya percaya token di browser: cek dulu ke server.
    const valid = await auth.verifySession()
    if (!valid) {
      return { name: 'login', query: { redirect: to.fullPath } }
    }
  }

  if (to.meta.guestOnly && auth.isAuthenticated && (await auth.verifySession())) {
    return { name: 'admin-dashboard' }
  }

  if (to.meta.title) {
    document.title = to.meta.title
  }

  return true
})

export default router
