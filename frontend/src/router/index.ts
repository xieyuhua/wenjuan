import { createRouter, createWebHashHistory } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { useAppStore } from '@/stores/app'

const FORM = 'form'
const BOOKING = 'booking'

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
        { path: '', name: 'workbench', component: () => import('@/views/Workbench.vue'), meta: { title: '工作台', tab: 'workbench' } },
        // 底部 Tab 只有「工作台 / 我的」，表单 / 记录 / 核销 / 预约都从工作台入口进入，
        // 这些页面仍显示底栏但高亮「工作台」（见 MobileLayout 的 SUB_PATHS）
        { path: 'forms', name: 'home', component: () => import('@/views/Home.vue'), meta: { title: '待办表单', tab: 'workbench', module: FORM } },
        { path: 'forms/:id', name: 'form-fill', component: () => import('@/views/FormFill.vue'), meta: { title: '填写表单', module: FORM } },
        { path: 'records', name: 'records', component: () => import('@/views/MyRecords.vue'), meta: { title: '我的记录', tab: 'workbench', module: FORM } },
        { path: 'records/:id', name: 'record-detail', component: () => import('@/views/RecordDetail.vue'), meta: { title: '记录详情', module: FORM } },
        { path: 'verify', name: 'verify-desk', component: () => import('@/views/VerifyDesk.vue'), meta: { title: '核销台', tab: 'workbench', module: FORM } },
        { path: 'booking', name: 'booking', component: () => import('@/views/Booking.vue'), meta: { title: '门店预约', tab: 'workbench', module: BOOKING } },
        { path: 'profile', name: 'profile', component: () => import('@/views/Profile.vue'), meta: { title: '我的', tab: 'profile' } }
      ]
    },
    {
      path: '/admin',
      component: () => import('@/layouts/AdminLayout.vue'),
      meta: { admin: true },
      children: [
        { path: '', redirect: '/admin/dashboard' },
        { path: 'dashboard', name: 'admin-dashboard', component: () => import('@/views/admin/Dashboard.vue'), meta: { title: '概览', module: FORM } },
        { path: 'forms', name: 'admin-forms', component: () => import('@/views/admin/FormList.vue'), meta: { title: '表单管理', module: FORM } },
        { path: 'forms/new', name: 'admin-form-new', component: () => import('@/views/admin/FormEdit.vue'), meta: { title: '新建表单', module: FORM } },
        { path: 'forms/:id/edit', name: 'admin-form-edit', component: () => import('@/views/admin/FormEdit.vue'), meta: { title: '编辑表单', module: FORM } },
        { path: 'submissions', name: 'admin-submissions', component: () => import('@/views/admin/SubmissionList.vue'), meta: { title: '提交记录', module: FORM } },
        { path: 'stores', name: 'admin-stores', component: () => import('@/views/admin/StoreList.vue'), meta: { title: '门店管理' } },
        { path: 'org', name: 'admin-org', component: () => import('@/views/admin/OrgStructure.vue'), meta: { title: '组织架构' } },
        { path: 'appearance', name: 'admin-appearance', component: () => import('@/views/admin/AppearanceWorkbench.vue'), meta: { title: '工作台装修' } },
        {
          path: 'appearance/form',
          name: 'admin-appearance-form',
          component: () => import('@/views/admin/AppearanceForm.vue'),
          meta: { title: '表单中心装修', module: FORM }
        },
        { path: 'workbench', name: 'admin-workbench', component: () => import('@/views/admin/WorkbenchAdmin.vue'), meta: { title: '工作台维护' } },
        { path: 'plugins', name: 'admin-plugins', component: () => import('@/views/admin/PluginsAdmin.vue'), meta: { title: '插件模块' } },
        { path: 'settings', name: 'admin-settings', component: () => import('@/views/admin/Settings.vue'), meta: { title: '系统设置' } },
        { path: 'booking/shifts', name: 'admin-booking-shifts', component: () => import('@/views/admin/BookingShifts.vue'), meta: { title: '排班管理', module: BOOKING } },
        { path: 'booking/orders', name: 'admin-booking-orders', component: () => import('@/views/admin/BookingOrders.vue'), meta: { title: '预约记录', module: BOOKING } },
        { path: 'logs', name: 'admin-logs', component: () => import('@/views/admin/Logs.vue'), meta: { title: '操作日志' } }
      ]
    },
    // 外部预约（免登录）：客户自己打开这个地址，填姓名 + 手机号即可预约 / 查自己的预约
    {
      path: '/booking/guest',
      name: 'guest-booking',
      component: () => import('@/views/GuestBooking.vue'),
      meta: { title: '门店预约', public: true }
    },
    { path: '/:pathMatch(.*)*', redirect: '/' }
  ],
  scrollBehavior: () => ({ top: 0 })
})

router.beforeEach(async (to) => {
  const user = useUserStore()
  const app = useAppStore()
  const isPublic = to.name === 'login' || to.name === 'auth-callback' || to.meta.public === true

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
    return { name: 'workbench' }
  }
  // 插件模块：没有该模块的使用权限时退回工作台。
  // 管理员 / 超管与后端 PluginService.Check 保持一致，不受模块启停与可见范围限制；
  // 否则停用模块后管理员会被前端挡在管理页外，而接口其实仍然可用。
  await app.loadModules()
  const mod = to.meta.module as string | undefined
  const adminExempt = user.profile?.role === 'super_admin' || user.profile?.role === 'admin'
  if (mod && !adminExempt && !app.hasModule(mod)) {
    ElMessage.error('你所在的部门 / 账号没有该模块的使用权限，请联系管理员开通')
    return to.meta.admin ? { name: 'admin-plugins' } : { name: 'workbench' }
  }
  if (to.meta.title) document.title = `${to.meta.title} - ${user.profile?.name || '表单中心'}`
  return true
})

// 发版后旧页面仍开着时，懒加载的 chunk 已被替换 → 动态 import 失败、内容区空白。
// 这里自动刷新一次拿到新的 index.html（用 sessionStorage 防死循环）。
router.onError((err: any) => {
  const msg = String(err?.message || err || '')
  if (!/dynamically imported module|Importing a module script failed|Loading chunk/i.test(msg)) return
  const key = 'fc_chunk_reload'
  if (sessionStorage.getItem(key)) return
  sessionStorage.setItem(key, '1')
  window.location.reload()
})

export default router
