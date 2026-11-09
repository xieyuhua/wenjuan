<template>
  <div class="page profile">
    <div class="hero" :style="heroStyle">
      <div class="avatar-wrap">
        <el-avatar :size="62" :src="user.profile?.avatar || ''">
          {{ (user.profile?.name || 'U')[0] }}
        </el-avatar>
      </div>
      <h3>{{ user.profile?.name || '未登录' }}</h3>
      <div class="role">
        <span class="chip chip-info">{{ user.profile?.roleName }}</span>
        <span class="chip chip-closed">{{ user.profile?.position || '员工' }}</span>
      </div>
      <div class="dept">{{ user.profile?.deptFullName || '-' }}</div>
    </div>

    <div class="page-pad">
      <div class="card info">
        <div class="row">
          <span class="k">登录账号</span><span class="v">{{ user.profile?.username }}</span>
        </div>
        <div class="row">
          <span class="k">工号</span><span class="v">{{ user.profile?.employeeNo || '-' }}</span>
        </div>
        <div class="row">
          <span class="k">手机号</span><span class="v">{{ user.profile?.mobile || '-' }}</span>
        </div>
        <div class="row">
          <span class="k">所属部门</span><span class="v">{{ user.profile?.deptName || '-' }}</span>
        </div>
      </div>

      <div class="card menu">
        <div v-if="user.isAdmin" class="menu-item" @click="router.push('/admin/dashboard')">
          <el-icon><Setting /></el-icon>
          <span>进入管理后台</span>
          <el-icon class="arrow"><ArrowRight /></el-icon>
        </div>
        <div class="menu-item" @click="pwdVisible = true">
          <el-icon><Lock /></el-icon>
          <span>修改密码</span>
          <el-icon class="arrow"><ArrowRight /></el-icon>
        </div>
        <div class="menu-item" @click="router.push('/records')">
          <el-icon><Tickets /></el-icon>
          <span>我的提交记录</span>
          <el-icon class="arrow"><ArrowRight /></el-icon>
        </div>
      </div>

      <el-button class="logout" size="large" @click="logout">退出登录</el-button>

      <div class="footer">{{ app.appearance.footerText }} · v1.0</div>
    </div>

    <el-dialog v-model="pwdVisible" title="修改密码" width="88%" align-center>
      <el-form label-position="top">
        <el-form-item label="原密码">
          <el-input v-model="pwd.oldPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="pwd.newPassword" type="password" show-password placeholder="至少 6 位" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pwdVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="changePwd">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Setting, Lock, Tickets, ArrowRight } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { useAppStore } from '@/stores/app'
import { authApi } from '@/api'
import { hexMix } from '@/utils/form'

const user = useUserStore()
const app = useAppStore()
const router = useRouter()

const pwdVisible = ref(false)
const saving = ref(false)
const pwd = reactive({ oldPassword: '', newPassword: '' })

const heroStyle = computed(() => ({
  background: `linear-gradient(160deg, ${app.appearance.themeColor} 0%, ${hexMix(
    app.appearance.themeColor,
    0.3
  )} 100%)`
}))

async function changePwd() {
  if (!pwd.oldPassword || !pwd.newPassword) {
    ElMessage.warning('请填写完整')
    return
  }
  if (pwd.newPassword.length < 6) {
    ElMessage.warning('新密码至少 6 位')
    return
  }
  saving.value = true
  try {
    await authApi.changePassword(pwd.oldPassword, pwd.newPassword)
    ElMessage.success('密码修改成功，请重新登录')
    pwdVisible.value = false
    user.logout()
    router.replace('/login')
  } catch {
    /* 已提示 */
  } finally {
    saving.value = false
  }
}

async function logout() {
  await ElMessageBox.confirm('确定退出登录吗？', '提示', { type: 'warning' }).catch(() => null)
  user.logout()
  router.replace('/login')
}
</script>

<style scoped>
.hero {
  color: #fff;
  padding: 30px 16px 46px;
  text-align: center;
  border-radius: 0 0 24px 24px;
}

.avatar-wrap {
  display: flex;
  justify-content: center;
  margin-bottom: 10px;
}

.hero h3 {
  margin: 0 0 8px;
  font-size: 18px;
}

.role {
  display: flex;
  justify-content: center;
  gap: 6px;
  margin-bottom: 8px;
}

.role .chip {
  background: rgba(255, 255, 255, 0.22);
  color: #fff;
}

.dept {
  font-size: 12px;
  opacity: 0.86;
}

.page-pad {
  margin-top: -28px;
  position: relative;
  z-index: 2;
}

.info {
  padding: 4px 14px;
}

.row {
  display: flex;
  justify-content: space-between;
  padding: 13px 0;
  border-bottom: 1px solid var(--border-color);
  font-size: 13px;
}

.row:last-child {
  border-bottom: none;
}

.row .k {
  color: var(--text-sub);
}

.menu {
  margin-top: 12px;
  padding: 0 14px;
}

.menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 0;
  border-bottom: 1px solid var(--border-color);
  font-size: 14px;
  cursor: pointer;
}

.menu-item:last-child {
  border-bottom: none;
}

.menu-item span {
  flex: 1;
}

.arrow {
  color: var(--text-light);
}

.logout {
  width: 100%;
  margin-top: 20px;
  border-radius: 12px;
  color: #e5484d;
}

.footer {
  text-align: center;
  font-size: 11px;
  color: var(--text-light);
  padding: 22px 0 10px;
}
</style>
