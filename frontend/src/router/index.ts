import { createRouter, createWebHashHistory } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/login', name: 'login', component: () => import('@/views/Login.vue'), meta: { title: '登录' } },
    {
      path: '/auth/callback',
      name: 'auth-callback',
      component: () => import('@/views/AuthCallback.vue'),
      meta: { title: '登录中' }
    },
    {
      path: '/',
      component: () => import('@/layouts/MobileLayout.vue'),
      children: [
        { path: '', name: 'home', component: () => import('@/views/Home.vue'), meta: { title: '待办表单', tab: 'home' } },
        { path: 'forms/:id', name: 'form-fill', component: () => import('@/views/FormFill.vue'), meta: { title: '填写表单' } },
        { path: 'records', name: 'records', component: () => import('@/views/MyRecords.vue'), meta: { title: '我的记录', tab: 'records' } },
        { path: 'records/:id', name: 'record-detail', component: () => import('@/views/RecordDetail.vue'), meta: { title: '记录详情' } },
        { path: 'verify', name: 'verify-desk', component: () => import('@/views/VerifyDesk.vue'), meta: { title: '核销台', tab: 'verify' } },
        { path: 'profile', name: 'profile', component: () => import('@/views/Profile.vue'), meta: { title: '我的', tab: 'profile' } }
      ]
    },
    {
      path: '/admin',
      component: () => import('@/layouts/AdminLayout.vue'),
      meta: { admin: true },
      children: [
        { path: '', redirect: '/admin/dashboard' },
        { path: 'dashboard', name: 'admin-dashboard', component: () => import('@/views/admin/Dashboard.vue'), meta: { title: '概览' } },
        { path: 'forms', name: 'admin-forms', component: () => import('@/views/admin/FormList.vue'), meta: { title: '表单管理' } },
        { path: 'forms/new', name: 'admin-form-new', component: () => import('@/views/admin/FormEdit.vue'), meta: { title: '新建表单' } },
        { path: 'forms/:id/edit', name: 'admin-form-edit', component: () => import('@/views/admin/FormEdit.vue'), meta: { title: '编辑表单' } },
        { path: 'submissions', name: 'admin-submissions', component: () => import('@/views/admin/SubmissionList.vue'), meta: { title: '提交记录' } },
        { path: 'stores', name: 'admin-stores', component: () => import('@/views/admin/StoreList.vue'), meta: { title: '门店管理' } },
        { path: 'org', name: 'admin-org', component: () => import('@/views/admin/OrgStructure.vue'), meta: { title: '组织架构' } },
        { path: 'appearance', name: 'admin-appearance', component: () => import('@/views/admin/Appearance.vue'), meta: { title: '装修设置' } },
        { path: 'settings', name: 'admin-settings', component: () => import('@/views/admin/Settings.vue'), meta: { title: '系统设置' } },
        { path: 'logs', name: 'admin-logs', component: () => import('@/views/admin/Logs.vue'), meta: { title: '操作日志' } }
      ]
    },
    { path: '/:pathMatch(.*)*', redirect: '/' }
  ],
  scrollBehavior: () => ({ top: 0 })
})

router.beforeEach(async (to) => {
  const user = useUserStore()
  const isPublic = to.name === 'login' || to.name === 'auth-callback'

  if (isPublic) return true

  if (!user.isLogin) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (!user.profile) {
    await user.fetchProfile()
    if (!user.isLogin) return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.admin && !user.isAdmin) {
    ElMessage.error('需要管理员权限')
    return { name: 'home' }
  }
  if (to.meta.title) document.title = `${to.meta.title} - ${user.profile?.name || '表单中心'}`
  return true
})

export default router
