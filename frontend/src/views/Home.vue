<template>
  <div class="page home">
    <header class="hero" :style="heroStyle">
      <div class="hero-top">
        <div class="brand">
          <img v-if="app.appearance.logoUrl" :src="app.appearance.logoUrl" class="logo" alt="logo" />
          <div v-else class="logo-fallback">{{ (app.siteName || '表')[0] }}</div>
          <div class="brand-text">
            <div class="bn">{{ app.siteName }}</div>
            <div class="bs">{{ user.profile?.deptName || app.companyName }}</div>
          </div>
        </div>
        <div class="avatar" @click="router.push('/profile')">
          <el-avatar :size="32" :src="user.profile?.avatar || ''">
            {{ (user.profile?.name || 'U')[0] }}
          </el-avatar>
        </div>
      </div>

      <div class="hero-main">
        <h2>{{ app.appearance.homeTitle }}</h2>
        <p>{{ app.appearance.homeSubtitle }}</p>
        <div class="stats">
          <div class="stat">
            <b>{{ stat.pending }}</b>
            <span>待填写</span>
          </div>
          <div class="stat">
            <b>{{ stat.submitted }}</b>
            <span>已提交</span>
          </div>
          <div class="stat">
            <b>{{ stat.verifyPending }}</b>
            <span>待核销</span>
          </div>
        </div>
      </div>
    </header>

    <div class="page-pad body">
      <div v-if="app.appearance.bannerUrl" class="banner card">
        <img :src="app.appearance.bannerUrl" alt="banner" />
      </div>

      <div v-if="app.appearance.showNotice && app.appearance.notice" class="notice">
        <el-icon color="#d97706" :size="15"><Bell /></el-icon>
        <span>{{ app.appearance.notice }}</span>
      </div>

      <div v-if="app.appearance.showSearch" class="search">
        <el-input v-model="keyword" placeholder="搜索表单名称" :prefix-icon="Search" clearable />
      </div>

      <div v-loading="loading" class="grid" :style="gridStyle">
        <div
          v-for="f in filtered"
          :key="f.id"
          class="fcard"
          :class="{ closed: !f.canSubmit }"
          @click="openForm(f)"
        >
          <div class="icon-wrap" :style="{ background: f.iconBg || '#e8f1ff' }">
            <img v-if="f.iconUrl" :src="f.iconUrl" alt="icon" />
            <span v-else class="icon-char">{{ (f.title || '表')[0] }}</span>
          </div>
          <span v-if="f.badge" class="badge" :style="{ background: f.themeColor || 'var(--theme-color)' }">
            {{ f.badge }}
          </span>
          <div class="ftitle">{{ f.title }}</div>
          <div class="fsub">{{ f.subtitle || (f.type === 'verify' ? '登记后由管理员核销' : '信息收集表单') }}</div>
          <div class="ffoot">
            <span class="chip" :class="stateClass(f)">{{ f.stateText }}</span>
            <span v-if="f.mySubCount" class="times">已填 {{ f.mySubCount }} 次</span>
          </div>
        </div>
      </div>

      <div v-if="!loading && filtered.length === 0" class="empty-box">
        <div class="icon">🗂️</div>
        <div>{{ keyword ? '没有匹配的表单' : '暂无待办表单' }}</div>
      </div>

      <div v-if="!app.switches.formCenter" class="empty-box">
        <div class="icon">🔒</div>
        <div>表单中心已关闭，请联系管理员</div>
      </div>

      <div class="footer">{{ app.appearance.footerText }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Search, Bell } from '@element-plus/icons-vue'
import { formApi } from '@/api'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import type { FormItem } from '@/types'
import { hexMix } from '@/utils/form'

const app = useAppStore()
const user = useUserStore()
const router = useRouter()

const cards = ref<FormItem[]>([])
const loading = ref(false)
const keyword = ref('')

const heroStyle = computed(() => ({
  background: `linear-gradient(160deg, ${app.appearance.themeColor} 0%, ${hexMix(
    app.appearance.themeColor,
    0.28
  )} 100%)`
}))

const gridStyle = computed(() => ({
  gridTemplateColumns: `repeat(${app.appearance.cardColumns || 2}, minmax(0, 1fr))`
}))

const filtered = computed(() => {
  const kw = keyword.value.trim()
  if (!kw) return cards.value
  return cards.value.filter((f) => (f.title + (f.subtitle || '')).includes(kw))
})

const stat = computed(() => {
  const pending = cards.value.filter((f) => f.canSubmit && !f.submitted).length
  const submitted = cards.value.filter((f) => f.submitted).length
  const verifyPending = cards.value.reduce((sum, f) => sum + (f.pendingCount || 0), 0)
  return { pending, submitted, verifyPending }
})

function stateClass(f: FormItem) {
  if (f.stateText === '待填写') return 'chip-info'
  if (f.stateText === '已提交') return 'chip-done'
  if (f.stateText === '可再次提交') return 'chip-info'
  if (f.stateText === '已截止' || f.stateText === '已停用') return 'chip-closed'
  return 'chip-pending'
}

function openForm(f: FormItem) {
  router.push(`/forms/${f.id}`)
}

async function load() {
  if (!app.loaded) await app.loadConfig()
  loading.value = true
  try {
    const res = await formApi.cards()
    cards.value = res.list || []
  } catch {
    cards.value = []
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.hero {
  color: #fff;
  padding: 16px 16px 56px;
  border-radius: 0 0 24px 24px;
  position: relative;
  overflow: hidden;
}

.hero::after {
  content: '';
  position: absolute;
  right: -40px;
  top: -40px;
  width: 150px;
  height: 150px;
  background: rgba(255, 255, 255, 0.12);
  border-radius: 50%;
}

.hero-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  position: relative;
  z-index: 1;
}

.brand {
  display: flex;
  align-items: center;
  gap: 9px;
}

.logo,
.logo-fallback {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  object-fit: cover;
}

.logo-fallback {
  background: rgba(255, 255, 255, 0.22);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
}

.brand-text .bn {
  font-size: 13px;
  font-weight: 600;
  line-height: 1.25;
}

.brand-text .bs {
  font-size: 10px;
  opacity: 0.8;
}

.avatar {
  cursor: pointer;
}

.hero-main {
  margin-top: 22px;
  position: relative;
  z-index: 1;
}

.hero-main h2 {
  font-size: 23px;
  margin: 0 0 6px;
  font-weight: 700;
  letter-spacing: 0.5px;
}

.hero-main p {
  margin: 0;
  font-size: 12px;
  opacity: 0.86;
}

.stats {
  display: flex;
  gap: 10px;
  margin-top: 16px;
}

.stat {
  flex: 1;
  background: rgba(255, 255, 255, 0.18);
  border: 1px solid rgba(255, 255, 255, 0.16);
  border-radius: 12px;
  padding: 8px 6px;
  text-align: center;
}

.stat b {
  display: block;
  font-size: 18px;
  line-height: 1.2;
}

.stat span {
  font-size: 10px;
  opacity: 0.88;
}

.body {
  margin-top: -40px;
  position: relative;
  z-index: 2;
}

.banner {
  overflow: hidden;
  margin-bottom: 12px;
}

.banner img {
  width: 100%;
  display: block;
}

.notice {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  background: #fffaf0;
  border: 1px solid #fde9c8;
  color: #92400e;
  border-radius: 10px;
  padding: 9px 11px;
  font-size: 12px;
  line-height: 1.5;
  margin-bottom: 12px;
}

.search {
  margin-bottom: 14px;
}

.search :deep(.el-input__wrapper) {
  border-radius: 12px;
  box-shadow: 0 4px 14px rgba(23, 43, 77, 0.06);
  padding: 6px 12px;
}

.grid {
  display: grid;
  gap: 12px;
}

.fcard {
  position: relative;
  background: #fff;
  border-radius: var(--card-radius);
  padding: 13px 12px 11px;
  box-shadow: 0 6px 18px rgba(23, 43, 77, 0.07);
  cursor: pointer;
  transition: transform 0.15s ease, box-shadow 0.15s ease;
  overflow: hidden;
}

.fcard:active {
  transform: scale(0.975);
  box-shadow: 0 3px 10px rgba(23, 43, 77, 0.1);
}

.fcard.closed {
  opacity: 0.72;
}

.icon-wrap {
  width: 46px;
  height: 46px;
  border-radius: 13px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  margin-bottom: 10px;
}

.icon-wrap img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.icon-char {
  font-size: 20px;
  font-weight: 700;
  color: var(--theme-color);
}

.badge {
  position: absolute;
  top: 10px;
  right: 10px;
  color: #fff;
  font-size: 9px;
  line-height: 1;
  padding: 3px 6px;
  border-radius: 8px;
  opacity: 0.92;
}

.ftitle {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.35;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  min-height: 38px;
}

.fsub {
  font-size: 11px;
  color: var(--text-light);
  margin-top: 4px;
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
  height: 16px;
}

.ffoot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 9px;
}

.times {
  font-size: 10px;
  color: var(--text-light);
}

.footer {
  text-align: center;
  font-size: 11px;
  color: var(--text-light);
  padding: 26px 0 8px;
}
</style>
