<template>
  <div class="wb-page">
    <header class="wb-head">
      <div class="head-top">
        <div class="brand">
          <img v-if="app.appearance.logoUrl" :src="app.appearance.logoUrl" class="logo" alt="logo" />
          <div v-else class="logo-fallback">{{ (app.appearance.siteName || '工')[0] }}</div>
          <div class="brand-text">
            <div class="site">{{ app.appearance.siteName }}</div>
            <div class="greet">{{ greeting }}，{{ user.displayName }}</div>
          </div>
        </div>
        <button class="sort-btn" :class="{ active: editing }" @click="toggleSort">
          <el-icon><component :is="editing ? Select : Rank" /></el-icon>
          <span>{{ editing ? '完成' : '排序' }}</span>
        </button>
      </div>

      <el-input
        v-model="keyword"
        class="search"
        placeholder="搜索应用、入口、地址"
        clearable
        :prefix-icon="Search"
      />
      <p v-if="editing" class="sort-tip">拖动图标调整顺序，点 ★ 收藏到「我的常用」（保存在本机）</p>
    </header>

    <main class="wb-body">
      <div v-if="loading" class="loading">加载中…</div>

      <template v-else>
        <!-- 搜索结果：平铺 -->
        <section v-if="keyword.trim()" class="group">
          <div class="g-head">
            <span class="g-name">搜索结果</span>
            <span class="g-count">{{ searchedApps.length }} 个</span>
          </div>
          <div v-if="!searchedApps.length" class="empty-box">没有匹配的入口</div>
          <div v-else class="grid">
            <div v-for="a in searchedApps" :key="a.id" class="tile" @click="openApp(a)">
              <AppIcon :app="a" />
              <span class="t-name">{{ a.name }}</span>
            </div>
          </div>
        </section>

        <template v-else>
          <!-- 我的常用（收藏，本机保存） -->
          <section v-if="favApps.length" class="group">
            <div class="g-head">
              <span class="g-name"><i class="g-emoji">⭐</i>我的常用</span>
              <span class="g-count">{{ favApps.length }} 个</span>
            </div>
            <div class="grid">
              <div
                v-for="a in favApps"
                :key="'fav-' + a.id"
                class="tile"
                :class="{ dragging: dragId === a.id }"
                @click="openApp(a)"
                @pointerdown="onTileDown($event, a, -1, -1)"
              >
                <AppIcon :app="a" />
                <span class="t-name">{{ a.name }}</span>
                <i v-if="editing" class="star on" @click.stop="toggleFav(a.id)">★</i>
              </div>
            </div>
          </section>

          <!-- 分类分组 -->
          <section v-for="(g, gi) in groups" :key="g.id" class="group">
            <div class="g-head">
              <span class="g-name"><i class="g-emoji">{{ g.icon || '📁' }}</i>{{ g.name }}</span>
              <span class="g-count">{{ g.apps.length }} 个</span>
            </div>
            <div v-if="!g.apps.length" class="empty-box">该分类下还没有入口</div>
            <div v-else class="grid" :data-cat="g.id">
              <div
                v-for="(a, ai) in g.apps"
                :key="a.id"
                class="tile"
                :class="{ dragging: dragId === a.id }"
                @click="openApp(a)"
                @pointerdown="onTileDown($event, a, gi, ai)"
              >
                <AppIcon :app="a" />
                <span class="t-name">{{ a.name }}</span>
                <i v-if="editing" class="star" :class="{ on: isFav(a.id) }" @click.stop="toggleFav(a.id)">★</i>
              </div>
            </div>
          </section>

          <div v-if="!groups.length" class="empty-box">
            还没有配置工作台入口，请管理员在「工作台维护」里添加
          </div>
        </template>
      </template>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search, Rank, Select } from '@element-plus/icons-vue'
import { workbenchApi } from '@/api'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import type { WorkbenchApp, WorkbenchGroup } from '@/types'

const router = useRouter()
const app = useAppStore()
const user = useUserStore()

/** 图标：图片地址渲染 img，否则当 emoji / 文字 */
const AppIcon = (props: { app: WorkbenchApp }) =>
  h('div', { class: 't-icon', style: { background: props.app.color || '#1677ff' } }, [
    /^(https?:)?\//.test(props.app.icon || '')
      ? h('img', { src: props.app.icon, alt: '' })
      : h('span', props.app.icon || (props.app.name || '?')[0])
  ])

const loading = ref(true)
const groups = ref<WorkbenchGroup[]>([])
const keyword = ref('')
const editing = ref(false)

/** ---- 个人偏好（本机 localStorage，按账号隔离）---- */
const userKey = computed(() => String(user.profile?.id || user.profile?.username || 'guest'))
const orderKey = computed(() => `fc_wb_order:${userKey.value}`)
const favKey = computed(() => `fc_wb_fav:${userKey.value}`)

const orderMap = ref<Record<string, number[]>>({})
const favIds = ref<number[]>([])

function loadPref() {
  try {
    orderMap.value = JSON.parse(localStorage.getItem(orderKey.value) || '{}') || {}
  } catch {
    orderMap.value = {}
  }
  try {
    const favs = JSON.parse(localStorage.getItem(favKey.value) || '[]')
    favIds.value = Array.isArray(favs) ? favs.map((x: any) => Number(x)).filter(Boolean) : []
  } catch {
    favIds.value = []
  }
}

function saveOrder() {
  localStorage.setItem(orderKey.value, JSON.stringify(orderMap.value))
}

function saveFav() {
  localStorage.setItem(favKey.value, JSON.stringify(favIds.value))
}

function applyOrder() {
  groups.value.forEach((g) => {
    const ids = orderMap.value[String(g.id)]
    if (!ids || !ids.length) return
    const idx = new Map<number, number>()
    ids.forEach((id, i) => idx.set(Number(id), i))
    g.apps.sort((a, b) => {
      const ia = idx.has(a.id) ? (idx.get(a.id) as number) : 9999 + a.sort
      const ib = idx.has(b.id) ? (idx.get(b.id) as number) : 9999 + b.sort
      return ia - ib
    })
  })
}

const allApps = computed(() => groups.value.flatMap((g) => g.apps))

const searchedApps = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return []
  return allApps.value.filter((a) =>
    [a.name, a.categoryName, a.url, a.remark].some((v) => (v || '').toLowerCase().includes(kw))
  )
})

const favApps = computed(() => favIds.value.map((id) => allApps.value.find((a) => a.id === id)).filter(Boolean) as WorkbenchApp[])

function isFav(id: number) {
  return favIds.value.includes(id)
}

function toggleFav(id: number) {
  favIds.value = isFav(id) ? favIds.value.filter((x) => x !== id) : [id, ...favIds.value]
  saveFav()
}

const greeting = computed(() => {
  const hour = new Date().getHours()
  if (hour < 6) return '夜深了'
  if (hour < 11) return '早上好'
  if (hour < 14) return '中午好'
  if (hour < 18) return '下午好'
  return '晚上好'
})

async function load() {
  loading.value = true
  try {
    const res = await workbenchApi.boards()
    groups.value = res.groups || []
    applyOrder()
  } catch (e: any) {
    ElMessage.error(e?.message || '工作台加载失败')
  } finally {
    loading.value = false
  }
}

function toggleSort() {
  editing.value = !editing.value
  if (editing.value) ElMessage.info('已进入排序模式，拖动图标即可调整顺序')
}

/** 打开入口：站内地址走路由，站外按配置新窗口/本窗口打开（后端已追加授权参数） */
async function openApp(a: WorkbenchApp) {
  if (editing.value) return
  let target = a.url
  let openType = a.openType
  try {
    const res = await workbenchApi.open(a.id)
    if (res?.url) target = res.url
    if (res?.openType) openType = res.openType
  } catch (e: any) {
    ElMessage.error(e?.message || '打开失败')
    return
  }
  if (target.startsWith('/')) {
    const path = target.replace(/^\/#/, '') || '/'
    router.push(path)
    return
  }
  if (openType === 'self') {
    window.location.href = target
  } else {
    window.open(target, '_blank', 'noopener')
  }
}

/** ---- 拖动排序（排序模式下生效，触摸/鼠标通用） ---- */
const dragId = ref<number | null>(null)
let dragCtx: { gi: number; ai: number } | null = null

function onTileDown(e: PointerEvent, a: WorkbenchApp, gi: number, ai: number) {
  if (!editing.value || gi < 0) return // 「我的常用」不参与拖动
  dragId.value = a.id
  dragCtx = { gi, ai }
  window.addEventListener('pointermove', onMove)
  window.addEventListener('pointerup', onUp, { once: true })
  e.preventDefault()
}

function onMove(e: PointerEvent) {
  if (!dragCtx) return
  const el = document.elementFromPoint(e.clientX, e.clientY) as HTMLElement | null
  const tile = el?.closest('.tile') as HTMLElement | null
  if (!tile) return
  const grid = tile.closest('.grid') as HTMLElement | null
  if (!grid) return
  const target = grid.querySelectorAll('.tile')
  const overIndex = Array.prototype.indexOf.call(target, tile)
  if (overIndex < 0) return
  const g = groups.value[dragCtx.gi]
  if (!g) return
  const from = dragCtx.ai
  if (overIndex === from || overIndex >= g.apps.length) return
  const [moved] = g.apps.splice(from, 1)
  g.apps.splice(overIndex, 0, moved)
  dragCtx.ai = overIndex
}

function onUp() {
  window.removeEventListener('pointermove', onMove)
  if (dragCtx) {
    const g = groups.value[dragCtx.gi]
    if (g) orderMap.value[String(g.id)] = g.apps.map((x) => x.id)
    saveOrder()
    ElMessage.success('顺序已保存（仅本机）')
  }
  dragId.value = null
  dragCtx = null
}

onMounted(async () => {
  loadPref()
  await app.loadConfig()
  await load()
})
</script>

<style scoped>
.wb-page {
  min-height: 100vh;
  background: var(--page-bg, #f4f6fb);
}

.wb-head {
  padding: 18px 16px 16px;
  background: linear-gradient(160deg, var(--theme-color) 0%, #4b8cf7 62%, #6aa9ff 100%);
  color: #fff;
  border-radius: 0 0 18px 18px;
}

.head-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.logo,
.logo-fallback {
  width: 40px;
  height: 40px;
  border-radius: 11px;
  object-fit: cover;
  flex: none;
}

.logo-fallback {
  background: rgba(255, 255, 255, 0.22);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 18px;
}

.brand-text {
  min-width: 0;
}

.site {
  font-size: 12px;
  opacity: 0.85;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.greet {
  font-size: 17px;
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sort-btn {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 6px 12px;
  border-radius: 999px;
  border: none;
  background: rgba(255, 255, 255, 0.2);
  color: #fff;
  font-size: 12px;
  cursor: pointer;
}

.sort-btn.active {
  background: #fff;
  color: var(--theme-color);
  font-weight: 600;
}

.search {
  margin-top: 14px;
}

.search :deep(.el-input__wrapper) {
  border-radius: 10px;
  box-shadow: none;
  background: rgba(255, 255, 255, 0.94);
}

.sort-tip {
  margin: 10px 0 0;
  font-size: 11.5px;
  opacity: 0.9;
}

.wb-body {
  padding: 14px 12px 24px;
}

.loading {
  padding: 40px 0;
  text-align: center;
  color: var(--text-light);
  font-size: 13px;
}

.group {
  background: #fff;
  border-radius: 14px;
  padding: 12px 12px 14px;
  margin-bottom: 12px;
  box-shadow: 0 2px 10px rgba(20, 60, 130, 0.04);
}

.g-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.g-name {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text-main);
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.g-emoji {
  font-style: normal;
  font-size: 14px;
}

.g-count {
  font-size: 11px;
  color: var(--text-light);
}

.grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px 4px;
}

@media (max-width: 360px) {
  .grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

.tile {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 8px 4px 6px;
  border-radius: 12px;
  cursor: pointer;
  transition: transform 0.12s, background 0.12s;
  touch-action: manipulation;
  user-select: none;
}

.tile:active {
  transform: scale(0.96);
  background: #f5f7fb;
}

.tile.dragging {
  opacity: 0.55;
  background: #eef3ff;
  transform: scale(1.04);
  z-index: 2;
}

.t-icon {
  width: 46px;
  height: 46px;
  border-radius: 13px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 21px;
  overflow: hidden;
  box-shadow: 0 3px 8px rgba(20, 60, 130, 0.14);
}

.t-icon img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.t-name {
  font-size: 11.5px;
  color: var(--text-main);
  text-align: center;
  line-height: 1.25;
  max-width: 100%;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  word-break: break-all;
}

.star {
  position: absolute;
  top: 0;
  right: 2px;
  font-size: 13px;
  font-style: normal;
  color: #d4d4d8;
  line-height: 1;
  padding: 2px;
}

.star.on {
  color: #f59e0b;
}
</style>
