<template>
  <div class="login-page">
    <div class="login-shell">
      <section class="login-aside">
        <div class="aside-badge">企业内部表单与核销平台</div>
        <h2>把登记、核销、导出<br />收进一套系统</h2>
        <ul class="aside-list">
          <li><el-icon><Document /></el-icon><span>表单后台自由装修，字段随业务调整</span></li>
          <li><el-icon><CircleCheck /></el-icon><span>提交 → 核销 → 归档，全流程留痕可追溯</span></li>
          <li><el-icon><OfficeBuilding /></el-icon><span>组织 / 门店 / 人员编码 Excel 批量导入</span></li>
        </ul>
      </section>

      <div class="login-card">
        <div class="brand">
          <img v-if="app.appearance.logoUrl" :src="app.appearance.logoUrl" class="logo" alt="logo" />
          <div v-else class="logo-fallback">{{ (app.siteName || '表')[0] }}</div>
          <h1>{{ app.siteName }}</h1>
          <p class="company">{{ app.companyName || '企业内部表单与核销平台' }}</p>
        </div>

        <div v-if="canWecom && canPwd" class="mode-switch">
          <button
            type="button"
            :class="['mode-item', { active: mode === 'wecom' }]"
            @click="switchMode('wecom')"
          >
            <el-icon><ChatDotSquare /></el-icon>
            企业微信登录
          </button>
          <button type="button" :class="['mode-item', { active: mode === 'pwd' }]" @click="switchMode('pwd')">
            <el-icon><User /></el-icon>
            账号登录
          </button>
        </div>

        <template v-if="mode === 'wecom' && canWecom">
          <el-button type="primary" size="large" class="w-full wecom-btn" :loading="loading" @click="wecomLogin">
            <el-icon class="mr6"><ChatDotSquare /></el-icon>
            企业微信一键登录
          </el-button>
          <p class="hint">
            {{ inWeCom ? '已识别企业微信环境，点击即可一键授权登录' : '请在企业微信中打开本页面，或点击上方按钮完成授权' }}
          </p>
        </template>

        <template v-if="mode === 'pwd' && canPwd">
          <el-form :model="form" class="pwd-form" @submit.prevent="pwdLogin">
            <el-form-item>
              <el-input v-model="form.username" size="large" placeholder="账号 / 工号" :prefix-icon="User" clearable />
            </el-form-item>
            <el-form-item>
              <el-input
                v-model="form.password"
                size="large"
                type="password"
                placeholder="密码"
                :prefix-icon="Lock"
                show-password
                @keyup.enter="pwdLogin"
              />
            </el-form-item>
            <el-button size="large" type="primary" class="w-full" :loading="loading" @click="pwdLogin">登录</el-button>
          </el-form>
          <p v-if="!canWecom" class="hint">请使用企业微信扫码或联系管理员开通账号</p>
        </template>
      </div>
    </div>

    <div class="footer">{{ app.appearance.footerText }}</div>

    <el-dialog v-model="mockVisible" title="选择模拟企业微信身份" width="86%" align-center>
      <p class="mock-hint">当前为本地开发模式（未配置企业微信企业 ID），点击任一身份模拟授权登录。</p>
      <div class="mock-list">
        <div v-for="u in app.mockLoginUsers" :key="u.userId" class="mock-item" @click="mockLogin(u.userId)">
          <div class="mock-avatar">{{ (u.name || u.userId)[0] }}</div>
          <div class="mock-info">
            <div class="n">{{ u.name }}</div>
            <div class="m">{{ u.role }} · {{ u.userId }}</div>
          </div>
          <el-icon><ArrowRight /></el-icon>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, Lock, ChatDotSquare, ArrowRight, Document, CircleCheck, OfficeBuilding } from '@element-plus/icons-vue'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import { authApi } from '@/api'

const app = useAppStore()
const user = useUserStore()
const router = useRouter()
const route = useRoute()

const loading = ref(false)
const mockVisible = ref(false)
const form = reactive({ username: '', password: '' })
const redirect = (route.query.redirect as string) || '/'

/** 是否运行在企业微信内置浏览器中（UA 含 wxwork） */
const inWeCom = /wxwork/i.test(navigator.userAgent)
const canWecom = computed(() => !!app.switches.wecomLogin)
const canPwd = computed(() => !!app.switches.passwordLogin)
/** 登录方式：企业微信环境默认一键登录，其他环境默认账号密码 */
const mode = ref<'wecom' | 'pwd'>('pwd')

function defaultMode(): 'wecom' | 'pwd' {
  if (!canWecom.value) return 'pwd'
  if (!canPwd.value) return 'wecom'
  return inWeCom ? 'wecom' : 'pwd'
}

function switchMode(m: 'wecom' | 'pwd') {
  if (loading.value) return
  mode.value = m
}

onMounted(async () => {
  await app.loadConfig()
  mode.value = defaultMode()
  if (route.query.error) ElMessage.error(String(route.query.error))
  if (user.isLogin) router.replace(redirect)
})

async function pwdLogin() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入账号和密码')
    return
  }
  loading.value = true
  try {
    await user.loginByPassword(form.username.trim(), form.password)
    ElMessage.success('登录成功')
    router.replace(redirect)
  } catch {
    /* 已提示 */
  } finally {
    loading.value = false
  }
}

async function wecomLogin() {
  if (app.mockLogin) {
    mockVisible.value = true
    return
  }
  loading.value = true
  try {
    const res = await authApi.wecomUrl(redirect)
    window.location.href = res.url
  } catch {
    loading.value = false
  }
}

async function mockLogin(userId: string) {
  loading.value = true
  try {
    await user.loginByMock(userId)
    mockVisible.value = false
    ElMessage.success('登录成功')
    router.replace(redirect)
  } catch {
    /* 已提示 */
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  min-height: 100dvh;
  width: 100%;
  max-width: 100%;
  /* 装饰光斑改为背景绘制，不再用绝对定位元素，避免超出视口产生左右滑动 */
  background:
    radial-gradient(circle at 100% -4%, rgba(255, 255, 255, 0.16) 0, rgba(255, 255, 255, 0.16) 118px, rgba(255, 255, 255, 0) 119px),
    linear-gradient(165deg, var(--theme-color) 0%, #6aa9ff 46%, #f4f6fb 46.2%, #f4f6fb 100%);
  padding: 56px 20px 24px;
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  overflow-x: clip;
  overscroll-behavior-x: none;
}

.login-shell {
  width: 100%;
  max-width: 980px;
  flex: 1 1 auto;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 56px;
}

/* 桌面端左侧介绍区：宽屏下不再只有一张小卡片悬在中间 */
.login-aside {
  display: none;
  flex: 1 1 auto;
  max-width: 420px;
  color: #fff;
}

.aside-badge {
  display: inline-block;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  letter-spacing: 0.5px;
  background: rgba(255, 255, 255, 0.18);
  margin-bottom: 16px;
}

.login-aside h2 {
  font-size: 30px;
  line-height: 1.35;
  margin: 0 0 20px;
  font-weight: 700;
  letter-spacing: 0.5px;
}

.aside-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.aside-list li {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  color: rgba(255, 255, 255, 0.92);
}

.aside-list .el-icon {
  width: 26px;
  height: 26px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.2);
  font-size: 15px;
  flex: 0 0 26px;
}

.login-card {
  position: relative;
  width: 100%;
  max-width: 420px;
  background: #fff;
  border-radius: 18px;
  padding: 26px 20px 18px;
  box-shadow: 0 18px 40px rgba(20, 60, 130, 0.14);
}

/* 桌面 / 平板横屏：左侧蓝色区放介绍，右侧浅色区放卡片，卡片固定 400px 居中 */
@media (min-width: 900px) {
  .login-page {
    padding: 40px 32px 24px;
    /* 竖向分栏：左 46% 品牌蓝（白字介绍），右浅底（白卡片），对比度稳定 */
    background:
      radial-gradient(circle at 8% 6%, rgba(255, 255, 255, 0.16) 0, rgba(255, 255, 255, 0.16) 150px, rgba(255, 255, 255, 0) 151px),
      linear-gradient(90deg, #1677ff 0%, #5c9dff 45.7%, #eef3fb 46%, #eef3fb 100%);
  }

  .login-shell {
    gap: 48px;
  }

  .login-aside {
    display: block;
    max-width: 360px;
  }

  .login-card {
    flex: 0 0 400px;
    max-width: 400px;
    padding: 32px 30px 24px;
  }

  .logo,
  .logo-fallback {
    width: 52px;
    height: 52px;
    font-size: 23px;
  }

  h1 {
    font-size: 20px;
  }
}

.brand {
  text-align: center;
  margin-bottom: 22px;
}

.logo,
.logo-fallback {
  width: 58px;
  height: 58px;
  border-radius: 16px;
  object-fit: cover;
  margin: 0 auto 12px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.logo-fallback {
  background: linear-gradient(135deg, var(--theme-color), #6aa9ff);
  color: #fff;
  font-size: 26px;
  font-weight: 700;
}

h1 {
  font-size: 19px;
  margin: 0 0 4px;
  font-weight: 700;
}

.company {
  margin: 0;
  font-size: 12px;
  color: var(--text-sub);
}

.w-full {
  width: 100%;
}

.mode-switch {
  display: flex;
  gap: 4px;
  padding: 4px;
  margin-bottom: 16px;
  background: #f2f4f8;
  border-radius: 12px;
}

.mode-item {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  height: 34px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--text-sub);
  font-size: 13px;
  cursor: pointer;
  transition: all 0.18s ease;
}

.mode-item .el-icon {
  font-size: 15px;
}

.mode-item:hover {
  color: var(--theme-color);
}

.mode-item.active {
  background: #fff;
  color: var(--theme-color);
  font-weight: 600;
  box-shadow: 0 2px 8px rgba(20, 60, 130, 0.1);
}

.wecom-btn {
  height: 46px;
  font-size: 15px;
  border-radius: 12px;
}

.mr6 {
  margin-right: 6px;
}

.hint {
  text-align: center;
  font-size: 12px;
  color: var(--text-light);
  margin: 10px 0 0;
}

.divider {
  position: relative;
  text-align: center;
  margin: 20px 0 14px;
  color: var(--text-light);
  font-size: 12px;
}

.divider::before,
.divider::after {
  content: '';
  position: absolute;
  top: 50%;
  width: 32%;
  height: 1px;
  background: #edf0f5;
}

.divider::before { left: 0; }
.divider::after { right: 0; }

.pwd-form :deep(.el-form-item) {
  margin-bottom: 14px;
}

.tips {
  margin-top: 16px;
  font-size: 11px;
  color: var(--text-light);
  text-align: center;
  line-height: 1.6;
}

.footer {
  margin-top: auto;
  padding-top: 26px;
  text-align: center;
  font-size: 11px;
  color: var(--text-light);
}

.mock-hint {
  font-size: 12px;
  color: var(--text-sub);
  margin: 0 0 12px;
  line-height: 1.6;
}

.mock-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.mock-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--border-color);
  border-radius: 12px;
  cursor: pointer;
}

.mock-item:active {
  background: #f6f9ff;
}

.mock-avatar {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: #e8f1ff;
  color: var(--theme-color);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
}

.mock-info {
  flex: 1;
}

.mock-info .n {
  font-size: 14px;
  font-weight: 500;
}

.mock-info .m {
  font-size: 11px;
  color: var(--text-light);
}

/* ---------- 小屏适配：窄屏收边距，矮屏收紧上边距，避免出现横向滚动 ---------- */
@media (max-width: 380px) {
  .login-page {
    padding: 34px 14px 20px;
  }

  .login-card {
    padding: 22px 16px 16px;
    border-radius: 16px;
  }

  .mode-item {
    font-size: 12px;
    gap: 4px;
  }

  .mode-item .el-icon {
    font-size: 14px;
  }
}

@media (max-height: 680px) {
  .login-page {
    padding-top: 26px;
  }

  .brand {
    margin-bottom: 16px;
  }

  .footer {
    padding-top: 18px;
  }
}
</style>
