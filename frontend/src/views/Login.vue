<template>
  <div class="login-page">
    <div class="bg-deco"></div>
    <div class="login-card">
      <div class="brand">
        <img v-if="app.appearance.logoUrl" :src="app.appearance.logoUrl" class="logo" alt="logo" />
        <div v-else class="logo-fallback">{{ (app.siteName || '表')[0] }}</div>
        <h1>{{ app.siteName }}</h1>
        <p class="company">{{ app.companyName || '企业内部表单与核销平台' }}</p>
      </div>

      <template v-if="app.switches.wecomLogin">
        <el-button type="primary" size="large" class="w-full wecom-btn" :loading="loading" @click="wecomLogin">
          <el-icon class="mr6"><ChatDotSquare /></el-icon>
          企业微信一键登录
        </el-button>
        <p class="hint">在企业微信中打开将自动完成授权</p>
      </template>

      <template v-if="app.switches.passwordLogin">
        <div v-if="app.switches.wecomLogin" class="divider"><span>或使用账号密码</span></div>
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
          <el-button size="large" class="w-full" :loading="loading" @click="pwdLogin">登录</el-button>
        </el-form>
      </template>

      <div class="tips">
        <span v-if="app.env === 'dev'">演示账号：admin / 123456（超管）、zhangsan / 123456（员工）</span>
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
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, Lock, ChatDotSquare, ArrowRight } from '@element-plus/icons-vue'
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

onMounted(async () => {
  await app.loadConfig()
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
  background: linear-gradient(165deg, var(--theme-color) 0%, #6aa9ff 46%, #f4f6fb 46.2%, #f4f6fb 100%);
  padding: 56px 20px 24px;
  position: relative;
  display: flex;
  flex-direction: column;
}

.bg-deco {
  position: absolute;
  top: -60px;
  right: -50px;
  width: 200px;
  height: 200px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.14);
}

.login-card {
  position: relative;
  background: #fff;
  border-radius: 18px;
  padding: 26px 20px 18px;
  box-shadow: 0 18px 40px rgba(20, 60, 130, 0.14);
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
</style>
