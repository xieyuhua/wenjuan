<template>
  <div class="appearance-page">
    <el-card shadow="never" class="panel">
      <template #header>
        <div class="head">
          <b>装修设置</b>
          <span class="text-light">工作台 / 员工端整体外观，修改后立即生效；属于平台级设置，与插件模块开关无关</span>
          <div class="spacer"></div>
          <el-button type="primary" :loading="saving" @click="save">保存并生效</el-button>
        </div>
      </template>

      <el-form label-position="top">
        <el-row :gutter="16">
          <el-col :span="24">
            <div class="sec-title">
              <b>工作台</b>
              <span class="text-light">站点名称、Logo、主题色、页脚——工作台头部与登录页共用</span>
            </div>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="站点名称">
              <el-input v-model="form.siteName" maxlength="30" />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="页脚文案">
              <el-input v-model="form.footerText" maxlength="60" />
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
              <el-color-picker v-model="form.bgColor" />
            </el-form-item>
          </el-col>

          <el-col :md="12" :xs="24">
            <el-form-item label="站点 Logo">
              <div class="upload-row">
                <div class="logo-preview">
                  <img v-if="form.logoUrl" :src="form.logoUrl" alt="logo" />
                  <span v-else>{{ (form.siteName || '表')[0] }}</span>
                </div>
                <el-upload :show-file-list="false" :http-request="(o:any) => upload(o, 'logoUrl')" accept="image/*">
                  <el-button size="small">上传 Logo</el-button>
                </el-upload>
                <el-button v-if="form.logoUrl" size="small" text @click="form.logoUrl = ''">清除</el-button>
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <div class="sec-title">
              <b>待办表单</b>
              <span class="text-light">员工端「待办表单」列表页：标题、Banner、公告、卡片样式</span>
            </div>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="标题">
              <el-input v-model="form.homeTitle" maxlength="20" />
            </el-form-item>
          </el-col>
          <el-col :md="12" :xs="24">
            <el-form-item label="副标题">
              <el-input v-model="form.homeSubtitle" maxlength="40" />
            </el-form-item>
          </el-col>

          <el-col :md="12" :xs="24">
            <el-form-item label="首页 Banner 图">
              <div class="upload-row">
                <div class="banner-preview">
                  <img v-if="form.bannerUrl" :src="form.bannerUrl" alt="banner" />
                  <span v-else class="text-light">未设置</span>
                </div>
                <el-upload :show-file-list="false" :http-request="(o:any) => upload(o, 'bannerUrl')" accept="image/*">
                  <el-button size="small">上传 Banner</el-button>
                </el-upload>
                <el-button v-if="form.bannerUrl" size="small" text @click="form.bannerUrl = ''">清除</el-button>
              </div>
            </el-form-item>
          </el-col>

          <el-col :span="24">
            <el-form-item label="首页公告">
              <el-input v-model="form.notice" type="textarea" :rows="2" maxlength="200" show-word-limit />
            </el-form-item>
          </el-col>

          <el-col :md="8" :xs="24">
            <el-form-item label="卡片列数">
              <el-radio-group v-model="form.cardColumns">
                <el-radio-button :value="1">1 列</el-radio-button>
                <el-radio-button :value="2">2 列</el-radio-button>
                <el-radio-button :value="3">3 列</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :md="8" :xs="24">
            <el-form-item label="卡片圆角">
              <el-slider v-model="form.cardRadius" :min="0" :max="24" show-input />
            </el-form-item>
          </el-col>
          <el-col :md="8" :xs="24">
            <el-form-item label="显示开关">
              <div class="flex" style="gap: 14px">
                <el-checkbox v-model="form.showNotice">首页公告</el-checkbox>
                <el-checkbox v-model="form.showSearch">搜索框</el-checkbox>
              </div>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
    </el-card>

    <el-card shadow="never" class="panel preview">
      <template #header><b>效果预览</b></template>
      <div class="phone">
        <div class="p-hero" :style="heroStyle">
          <div class="p-brand">
            <img v-if="form.logoUrl" :src="form.logoUrl" class="p-logo" alt="logo" />
            <div v-else class="p-logo-fallback">{{ (form.siteName || '表')[0] }}</div>
            <span>{{ form.siteName }}</span>
          </div>
          <h3>{{ form.homeTitle }}</h3>
          <p>{{ form.homeSubtitle }}</p>
        </div>
        <div class="p-body">
          <div v-if="form.bannerUrl" class="p-banner"><img :src="form.bannerUrl" alt="banner" /></div>
          <div v-if="form.showNotice && form.notice" class="p-notice">{{ form.notice }}</div>
          <div class="p-grid" :style="{ gridTemplateColumns: `repeat(${form.cardColumns}, 1fr)` }">
            <div v-for="i in 4" :key="i" class="p-card" :style="{ borderRadius: form.cardRadius + 'px' }">
              <div class="p-icon" :style="{ background: softColor }">{{ i }}</div>
              <div class="p-line"></div>
              <div class="p-line short"></div>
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
  bannerUrl: '',
  notice: '',
  footerText: '',
  cardColumns: 2,
  cardRadius: 16,
  bgColor: '#f4f6fb',
  showNotice: true,
  showSearch: true,
  homeTitle: '',
  homeSubtitle: ''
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
    const res = await adminApi.updateAppearance({ ...form })
    app.setAppearance(res)
    ElMessage.success('装修配置已生效')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await app.loadConfig(true)
  Object.assign(form, JSON.parse(JSON.stringify(app.appearance)))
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
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.head .spacer {
  flex: 1;
}

.sec-title {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin: 4px 0 14px;
  padding-bottom: 8px;
  border-bottom: 1px dashed #e8ebf1;
}

.sec-title b {
  font-size: 14px;
  color: #1f2937;
}

.sec-title .text-light {
  font-size: 12px;
}

.sec-title + .el-col,
.sec-title {
  margin-top: 10px;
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

.banner-preview {
  width: 110px;
  height: 42px;
  border-radius: 8px;
  background: #f4f6fb;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  font-size: 11px;
}

.banner-preview img {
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
  padding: 16px 14px 34px;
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
  font-size: 19px;
}

.p-hero p {
  margin: 0;
  font-size: 11px;
  opacity: 0.85;
}

.p-body {
  margin-top: -20px;
  background: #f6f8fc;
  padding: 10px 12px 18px;
  border-radius: 16px 16px 0 0;
  min-height: 300px;
}

.p-banner {
  border-radius: 10px;
  overflow: hidden;
  margin-bottom: 10px;
}

.p-banner img {
  width: 100%;
  display: block;
}

.p-notice {
  background: #fffaf0;
  border: 1px solid #fde9c8;
  color: #92400e;
  font-size: 10px;
  border-radius: 8px;
  padding: 7px 9px;
  margin-bottom: 10px;
  line-height: 1.5;
}

.p-grid {
  display: grid;
  gap: 8px;
}

.p-card {
  background: #fff;
  padding: 9px;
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
  margin-bottom: 8px;
  font-weight: 700;
}

.p-line {
  height: 7px;
  border-radius: 4px;
  background: #eef1f6;
  margin-bottom: 5px;
}

.p-line.short {
  width: 60%;
}

.p-footer {
  text-align: center;
  font-size: 9px;
  color: #9ca3af;
  padding-top: 16px;
}
</style>
