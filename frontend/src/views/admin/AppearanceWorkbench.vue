<template>
  <div class="appearance-page">
    <el-card shadow="never" class="panel">
      <template #header>
        <div class="head">
          <div class="head-main">
            <b>工作台装修</b>
            <span class="text-light">站点名称、Logo、主题色、背景色、页脚；工作台头部、登录页与后台侧栏共用</span>
          </div>
          <div class="spacer"></div>
          <el-button type="primary" :loading="saving" @click="save">保存并生效</el-button>
        </div>
      </template>

      <el-form label-position="top">
        <el-row :gutter="16">
          <el-col :md="12" :xs="24">
            <el-form-item label="站点名称">
              <el-input v-model="form.siteName" maxlength="30" placeholder="企业内部表单中心" />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="页脚文案">
              <el-input v-model="form.footerText" maxlength="60" placeholder="企业内部使用 · 请勿外传" />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="主题色">
              <div class="color-row">
                <el-color-picker v-model="form.themeColor" />
                <div class="presets">
                  <span
                    v-for="c in presets"
                    :key="c"
                    class="preset"
                    :style="{ background: c }"
                    @click="form.themeColor = c"
                  ></span>
                </div>
              </div>
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="页面背景色">
              <div class="color-row">
                <el-color-picker v-model="form.bgColor" />
                <span class="text-light">工作台、列表页的底色</span>
              </div>
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="站点 Logo">
              <div class="upload-row">
                <div class="logo-preview">
                  <img v-if="form.logoUrl" :src="form.logoUrl" alt="logo" />
                  <span v-else>{{ (form.siteName || '表')[0] }}</span>
                </div>
                <el-upload :show-file-list="false" :http-request="(o: any) => upload(o, 'logoUrl')" accept="image/*">
                  <el-button size="small">上传 Logo</el-button>
                </el-upload>
                <el-button v-if="form.logoUrl" size="small" text @click="form.logoUrl = ''">清除</el-button>
              </div>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
    </el-card>

    <el-card shadow="never" class="panel preview">
      <template #header><b>工作台预览</b></template>
      <div class="phone">
        <div class="p-hero" :style="heroStyle">
          <div class="p-brand">
            <img v-if="form.logoUrl" :src="form.logoUrl" class="p-logo" alt="logo" />
            <div v-else class="p-logo-fallback">{{ (form.siteName || '表')[0] }}</div>
            <span>{{ form.siteName }}</span>
          </div>
          <h3>下午好，张三</h3>
          <p>今天有 2 个待办表单</p>
        </div>
        <div class="p-body" :style="{ background: form.bgColor }">
          <div class="p-search">搜索应用、分类或地址</div>
          <div class="p-cat">常用工具</div>
          <div class="p-grid">
            <div v-for="i in 4" :key="i" class="p-tile">
              <div class="p-icon" :style="{ background: softColor }">{{ i }}</div>
              <div class="p-line"></div>
            </div>
          </div>
          <div class="p-footer">{{ form.footerText }}</div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { adminApi, formApi } from '@/api'
import { useAppStore } from '@/stores/app'
import { hexMix } from '@/utils/form'

const app = useAppStore()
const saving = ref(false)
const presets = ['#1677ff', '#0f9d58', '#7c3aed', '#e5484d', '#d97706', '#0891b2', '#1f2937']

const form = reactive<any>({
  siteName: '',
  logoUrl: '',
  themeColor: '#1677ff',
  bgColor: '#f4f6fb',
  footerText: ''
})

const heroStyle = computed(() => ({
  background: `linear-gradient(160deg, ${form.themeColor} 0%, ${hexMix(form.themeColor, 0.3)} 100%)`
}))

const softColor = computed(() => hexMix(form.themeColor || '#1677ff', 0.86))

async function upload(opt: any, field: string) {
  const res = await formApi.upload(opt.file)
  form[field] = res.url
}

async function save() {
  saving.value = true
  try {
    // 只提交本页负责的字段，其余沿用现有配置
    const res = await adminApi.updateAppearance({ ...JSON.parse(JSON.stringify(app.appearance)), ...form })
    app.setAppearance(res)
    ElMessage.success('工作台装修已生效')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await app.loadConfig(true)
  const a = JSON.parse(JSON.stringify(app.appearance))
  form.siteName = a.siteName || ''
  form.logoUrl = a.logoUrl || ''
  form.themeColor = a.themeColor || '#1677ff'
  form.bgColor = a.bgColor || '#f4f6fb'
  form.footerText = a.footerText || ''
})
</script>

<style scoped>
.appearance-page {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 330px;
  gap: 14px;
  align-items: start;
}

@media (max-width: 1000px) {
  .appearance-page {
    grid-template-columns: 1fr;
  }
  .preview {
    display: none;
  }
}

.head {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.head-main {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.head .spacer {
  flex: 1;
}

.color-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.presets {
  display: flex;
  gap: 6px;
}

.preset {
  width: 20px;
  height: 20px;
  border-radius: 50%;
  cursor: pointer;
  border: 2px solid #fff;
  box-shadow: 0 0 0 1px #e5e9f0;
}

.upload-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.logo-preview {
  width: 42px;
  height: 42px;
  border-radius: 11px;
  background: linear-gradient(135deg, var(--theme-color), #6aa9ff);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  font-weight: 700;
}

.logo-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.phone {
  width: 300px;
  max-width: 100%;
  margin: 0 auto;
  border-radius: 26px;
  border: 8px solid #1f2937;
  overflow: hidden;
  background: #fff;
}

.p-hero {
  color: #fff;
  padding: 16px 14px 30px;
}

.p-brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  font-weight: 600;
}

.p-logo,
.p-logo-fallback {
  width: 26px;
  height: 26px;
  border-radius: 8px;
  object-fit: cover;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.24);
  font-size: 13px;
}

.p-hero h3 {
  margin: 16px 0 4px;
  font-size: 18px;
}

.p-hero p {
  margin: 0;
  font-size: 11px;
  opacity: 0.85;
}

.p-body {
  padding: 10px 12px 18px;
  min-height: 300px;
}

.p-search {
  background: #fff;
  border-radius: 10px;
  padding: 8px 10px;
  font-size: 11px;
  color: #9ca3af;
  margin-bottom: 10px;
}

.p-cat {
  font-size: 12px;
  font-weight: 600;
  color: #374151;
  margin-bottom: 8px;
}

.p-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
}

.p-tile {
  background: #fff;
  border-radius: 12px;
  padding: 9px 6px;
  box-shadow: 0 4px 12px rgba(23, 43, 77, 0.06);
}

.p-icon {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  color: var(--theme-color);
  margin: 0 auto 8px;
  font-weight: 700;
}

.p-line {
  height: 6px;
  border-radius: 4px;
  background: #eef1f6;
}

.p-footer {
  text-align: center;
  font-size: 9px;
  color: #9ca3af;
  padding-top: 16px;
}
</style>
