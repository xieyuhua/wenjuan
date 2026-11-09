<template>
  <div class="callback">
    <el-icon class="is-loading" :size="28"><Loading /></el-icon>
    <p>正在登录，请稍候…</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { setToken } from '@/api/http'

const route = useRoute()
const router = useRouter()
const user = useUserStore()

onMounted(async () => {
  const token = (route.query.token as string) || ''
  const redirect = (route.query.redirect as string) || '/'
  if (!token) {
    ElMessage.error('登录信息缺失，请重新授权')
    router.replace('/login')
    return
  }
  setToken(token)
  user.token = token
  await user.fetchProfile()
  router.replace(redirect.startsWith('/') ? redirect : '/')
})
</script>

<style scoped>
.callback {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: var(--text-sub);
  font-size: 13px;
}
</style>
