<template>
  <div class="form-edit">
    <div class="topbar">
      <el-button text @click="router.back()">
        <el-icon><ArrowLeft /></el-icon>返回
      </el-button>
      <div class="title">{{ isEdit ? '编辑表单' : '新建表单' }}</div>
      <div class="spacer"></div>
      <el-button @click="previewVisible = true">手机预览</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存表单</el-button>
    </div>

    <div class="layout">
      <div class="col-main">
        <el-card shadow="never" class="block">
          <template #header><b>基础信息</b></template>
          <el-form label-position="top">
            <el-row :gutter="14">
              <el-col :md="12" :xs="24">
                <el-form-item label="表单名称" required>
                  <el-input v-model="form.title" maxlength="128" placeholder="例如：门店物料登记核销表" />
                </el-form-item>
              </el-col>
              <el-col :md="12" :xs="24">
                <el-form-item label="表单类型" required>
                  <el-radio-group v-model="form.type" @change="onTypeChange">
                    <el-radio-button value="collect">信息收集表</el-radio-button>
                    <el-radio-button value="verify">登记核销表</el-radio-button>
                  </el-radio-group>
                </el-form-item>
              </el-col>
              <el-col :md="12" :xs="24">
                <el-form-item label="卡片副标题">
                  <el-input v-model="form.subtitle" maxlength="255" placeholder="一句话说明，显示在卡片上" />
                </el-form-item>
              </el-col>
              <el-col :md="12" :xs="24">
                <el-form-item label="卡片角标（选填）">
                  <el-input v-model="form.badge" maxlength="8" placeholder="如：必填 / 新 / 每周" />
                </el-form-item>
              </el-col>
              <el-col :span="24">
                <el-form-item label="表单说明">
                  <el-input
                    v-model="form.description"
                    type="textarea"
                    :rows="2"
                    maxlength="1000"
                    show-word-limit
                    placeholder="填写页顶部的说明文案"
                  />
                </el-form-item>
              </el-col>
              <el-col :md="12" :xs="24">
                <el-form-item label="卡片图标">
                  <div class="icon-row">
                    <div class="icon-preview" :style="{ background: form.iconBg }">
                      <img v-if="form.iconUrl" :src="form.iconUrl" alt="icon" />
                      <span v-else>{{ (form.title || '表')[0] }}</span>
                    </div>
                    <el-upload :show-file-list="false" :http-request="uploadIcon" accept="image/*">
                      <el-button size="small">上传图标</el-button>
                    </el-upload>
                    <el-button v-if="form.iconUrl" size="small" text @click="form.iconUrl = ''">清除</el-button>
                    <el-color-picker v-model="form.iconBg" size="small" />
                  </div>
                </el-form-item>
              </el-col>
              <el-col :md="12" :xs="24">
                <el-form-item label="表单主题色 / 详情头图">
                  <div class="icon-row">
                    <el-color-picker v-model="form.themeColor" size="small" />
                    <el-upload :show-file-list="false" :http-request="uploadCover" accept="image/*">
                      <el-button size="small">上传头图</el-button>
                    </el-upload>
                    <el-button v-if="form.coverUrl" size="small" text @click="form.coverUrl = ''">清除</el-button>
                  </div>
                </el-form-item>
              </el-col>
            </el-row>
          </el-form>
        </el-card>

        <el-card shadow="never" class="block">
          <template #header><b>功能开关</b></template>
          <el-form label-position="top" class="switch-form">
            <!-- 基础开关：统一的自适应卡片网格 -->
            <div class="sw-section">
              <div class="sw-section-title">基础开关</div>
              <div class="sw-grid">
                <div class="switch-item">
                  <div class="s-info">
                    <div class="s-label">启用表单</div>
                    <div class="s-desc">关闭后员工端不再显示</div>
                  </div>
                  <el-switch :model-value="form.status === 1" @change="(v: boolean) => (form.status = v ? 1 : 0)" />
                </div>
                <div class="switch-item">
                  <div class="s-info">
                    <div class="s-label">需要核销</div>
                    <div class="s-desc">提交后需核销才生效</div>
                  </div>
                  <el-switch v-model="form.needVerify" :disabled="form.type === 'verify'" />
                </div>
                <div class="switch-item">
                  <div class="s-info">
                    <div class="s-label">允许重复提交</div>
                    <div class="s-desc">关闭则每人仅限 1 次</div>
                  </div>
                  <el-switch v-model="form.allowMultiple" />
                </div>
                <div class="switch-item">
                  <div class="s-info">
                    <div class="s-label">员工可查看本人记录</div>
                    <div class="s-desc">我的记录中可见</div>
                  </div>
                  <el-switch v-model="form.allowSelfView" />
                </div>
                <div class="switch-item">
                  <div class="s-info">
                    <div class="s-label">允许后台导出</div>
                    <div class="s-desc">管理员在后台导出该表单数据</div>
                  </div>
                  <el-switch v-model="form.allowExport" />
                </div>
                <div class="switch-item">
                  <div class="s-info">
                    <div class="s-label">必须选择门店</div>
                    <div class="s-desc">未选门店无法提交</div>
                  </div>
                  <el-switch v-model="form.requireStore" />
                </div>
                <div class="switch-item">
                  <div class="s-info">
                    <div class="s-label">仅管理员可提交</div>
                    <div class="s-desc">适用于内部登记场景</div>
                  </div>
                  <el-switch v-model="form.adminOnly" />
                </div>
              </div>
            </div>

            <!-- 提交与核销 -->
            <div class="sw-section">
              <div class="sw-section-title">提交与核销</div>
              <el-row :gutter="14">
                <el-col :md="8" :xs="24">
                  <el-form-item label="核销权限">
                    <el-select v-model="form.verifyMode" style="width: 100%" placeholder="跟随系统设置">
                      <el-option label="跟随系统设置" value="" />
                      <el-option label="仅后台可核销" value="admin" />
                      <el-option label="本人可核销" value="self" />
                      <el-option label="本人 / 同部门同事可核销" value="peer" />
                      <el-option label="本部门及下级可核销" value="dept" />
                      <el-option label="该表单全部可核销" value="all" />
                    </el-select>
                    <div class="s-desc" style="margin-top: 6px">与系统设置同时生效，只能更严格</div>
                  </el-form-item>
                </el-col>
                <el-col :md="8" :xs="24">
                  <el-form-item label="每人最多提交次数（0=不限）">
                    <el-input-number v-model="form.maxSubmitPerUser" :min="0" :max="999" style="width: 100%" />
                  </el-form-item>
                </el-col>
                <el-col :md="8" :xs="24">
                  <el-form-item label="排序（越小越靠前）">
                    <el-input-number v-model="form.sort" :min="0" :max="999" style="width: 100%" />
                  </el-form-item>
                </el-col>
              </el-row>
            </div>

            <!-- 可见范围 -->
            <div class="sw-section">
              <div class="sw-section-title">可见范围</div>
              <el-form-item label="可见部门（空=全员可见）">
                <el-tree-select
                  v-model="form.scopeDeptIds"
                  :data="deptTree"
                  multiple
                  show-checkbox
                  check-strictly
                  :render-after-expand="false"
                  :props="{ label: 'name', children: 'children' }"
                  node-key="id"
                  placeholder="全部部门可见"
                  style="width: 100%"
                />
              </el-form-item>
            </div>

            <!-- 有效时间 -->
            <div class="sw-section">
              <div class="sw-section-title">有效时间</div>
              <el-row :gutter="14">
                <el-col :md="12" :xs="24">
                  <el-form-item label="开始时间（选填）">
                    <el-date-picker
                      v-model="form.startAt"
                      type="datetime"
                      value-format="YYYY-MM-DD HH:mm:ss"
                      placeholder="不填表示立即开放"
                      style="width: 100%"
                    />
                  </el-form-item>
                </el-col>
                <el-col :md="12" :xs="24">
                  <el-form-item label="截止时间（选填）">
                    <el-date-picker
                      v-model="form.endAt"
                      type="datetime"
                      value-format="YYYY-MM-DD HH:mm:ss"
                      placeholder="不填表示长期有效"
                      style="width: 100%"
                    />
                  </el-form-item>
                </el-col>
              </el-row>
            </div>

            <!-- 员工端记录导出权限 -->
            <div class="sw-section last">
              <div class="sw-section-title">员工端记录导出权限</div>
              <div class="export-block">
                <div class="export-head">
                  <div class="s-info">
                    <div class="s-label">谁可以在「我的记录」查看并导出该表单全部提交记录</div>
                    <div class="s-desc">导出时一个表单一个 Sheet；管理员与超管不受限制</div>
                  </div>
                  <el-radio-group v-model="form.recordExportMode" class="export-mode-group">
                    <el-radio-button value="all">全部成员</el-radio-button>
                    <el-radio-button value="employee">仅指定工号</el-radio-button>
                    <el-radio-button value="dept">指定部门</el-radio-button>
                    <el-radio-button value="off">关闭</el-radio-button>
                  </el-radio-group>
                </div>
                <div v-if="form.recordExportMode === 'dept' || form.recordExportMode === 'employee'" class="export-config">
                  <el-tree-select
                    v-if="form.recordExportMode === 'dept'"
                    v-model="form.recordExportDeptIds"
                    :data="deptTree"
                    multiple
                    show-checkbox
                    check-strictly
                    :render-after-expand="false"
                    :props="{ label: 'name', children: 'children' }"
                    node-key="id"
                    placeholder="选择可查看/导出的部门（含下级部门）"
                    style="width: 100%"
                  />
                  <el-select
                    v-model="form.recordExportEmpNos"
                    multiple
                    filterable
                    allow-create
                    default-first-option
                    :reserve-keyword="false"
                    :placeholder="form.recordExportMode === 'dept' ? '额外指定工号（选填，回车添加）' : '输入工号后回车，可填多个'"
                    style="width: 100%"
                  >
                    <el-option v-for="no in form.recordExportEmpNos" :key="no" :label="no" :value="no" />
                  </el-select>
                </div>
              </div>
            </div>
          </el-form>
        </el-card>

        <el-card shadow="never" class="block">
          <template #header>
            <div class="field-head">
              <b>字段设计</b>
              <span class="text-light">共 {{ form.fields.length }} 个字段</span>
              <div class="spacer"></div>
              <el-button type="primary" plain size="small" :icon="Plus" @click="addField">添加字段</el-button>
            </div>
          </template>

          <div v-if="form.fields.length === 0" class="empty-box">
            还没有字段，点击「添加字段」开始设计表单
          </div>

          <div v-for="(f, idx) in form.fields" :key="f.key" class="field-row">
            <div class="idx">{{ idx + 1 }}</div>
            <div class="finfo">
              <div class="fname">
                {{ f.label }}
                <span v-if="f.required" class="req">*</span>
                <el-tag size="small" effect="plain" class="type-tag">{{ FIELD_TYPE_LABELS[f.type] || f.type }}</el-tag>
                <el-tag v-if="f.width === 'half'" size="small" type="info" effect="plain">半行</el-tag>
                <el-tag v-if="f.showInList" size="small" type="success" effect="plain">列表展示</el-tag>
              </div>
              <div class="fkey">标识：{{ f.key }}</div>
            </div>
            <div class="fops">
              <el-button link :disabled="idx === 0" @click="move(idx, -1)"><el-icon><Top /></el-icon></el-button>
              <el-button link :disabled="idx === form.fields.length - 1" @click="move(idx, 1)">
                <el-icon><Bottom /></el-icon>
              </el-button>
              <el-button link type="primary" @click="editField(idx)">编辑</el-button>
              <el-button link type="danger" @click="removeField(idx)">删除</el-button>
            </div>
          </div>
        </el-card>
      </div>

      <div class="col-side">
        <div class="preview-card">
          <div class="preview-head">
            <span>实时预览</span>
          </div>
          <div class="mini-phone">
            <div class="mini-head" :style="{ background: form.themeColor || 'var(--theme-color)' }">
              <div class="mini-icon" :style="{ background: form.iconBg }">
                <img v-if="form.iconUrl" :src="form.iconUrl" alt="icon" />
                <span v-else>{{ (form.title || '表')[0] }}</span>
              </div>
              <div>
                <div class="mini-title">{{ form.title || '表单名称' }}</div>
                <div class="mini-sub">{{ form.subtitle || '卡片副标题' }}</div>
              </div>
            </div>
            <div class="mini-body">
              <div v-if="form.description" class="mini-desc">{{ form.description }}</div>
              <FieldsRenderer :fields="form.fields" v-model="previewModel" readonly />
            </div>
          </div>
        </div>
      </div>
    </div>

    <el-dialog v-model="fieldDialog" :title="fieldIndex === -1 ? '添加字段' : '编辑字段'" width="560px" align-center>
      <el-form label-position="top">
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="字段名称" required>
              <el-input v-model="editing.label" maxlength="64" placeholder="如：所属门店" @blur="autoKey" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="字段标识" required>
              <el-input v-model="editing.key" maxlength="64" placeholder="英文标识，如 store" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="字段类型" required>
              <el-select v-model="editing.type" style="width: 100%">
                <el-option v-for="(label, val) in FIELD_TYPE_LABELS" :key="val" :label="label" :value="val" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="占位提示">
              <el-input v-model="editing.placeholder" maxlength="64" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="布局宽度">
              <el-radio-group v-model="editing.width">
                <el-radio-button value="full">整行</el-radio-button>
                <el-radio-button value="half">半行</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="字段说明">
              <el-input v-model="editing.tip" maxlength="100" placeholder="显示在字段下方" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="必填 / 列表展示">
              <div class="flex" style="gap: 14px">
                <el-checkbox v-model="editing.required">必填</el-checkbox>
                <el-checkbox v-model="editing.showInList">记录列表展示</el-checkbox>
              </div>
            </el-form-item>
          </el-col>
          <el-col v-if="isOptionType(editing.type)" :span="24">
            <el-form-item label="选项（每行一个）">
              <div class="options">
                <div v-for="(o, i) in editing.options" :key="i" class="opt-row">
                  <el-input v-model="o.label" placeholder="选项名称" @blur="o.value = o.value || o.label" />
                  <el-button link type="danger" @click="editing.options.splice(i, 1)">
                    <el-icon><Delete /></el-icon>
                  </el-button>
                </div>
                <div class="opt-actions">
                  <el-button size="small" plain :icon="Plus" @click="editing.options.push({ label: '', value: '' })">
                    添加选项
                  </el-button>
                  <el-button size="small" plain :icon="DocumentAdd" @click="openBulk">批量添加</el-button>
                  <span class="opt-tip">支持批量粘贴：一行一个（可用「名称=值」指定值）</span>
                </div>
              </div>
            </el-form-item>
          </el-col>
          <el-col v-if="editing.type === 'number' || editing.type === 'rate'" :span="12">
            <el-form-item label="最小值 / 最大值">
              <div class="flex" style="gap: 8px">
                <el-input-number v-model="editing.rules.min" :max="99999" style="width: 100%" placeholder="最小" />
                <el-input-number v-model="editing.rules.max" :max="99999" style="width: 100%" placeholder="最大" />
              </div>
            </el-form-item>
          </el-col>
          <el-col v-if="['text', 'textarea', 'employee'].includes(editing.type)" :span="12">
            <el-form-item label="长度限制（最少/最多字符）">
              <div class="flex" style="gap: 8px">
                <el-input-number v-model="editing.rules.minLen" :min="0" :max="9999" style="width: 100%" />
                <el-input-number v-model="editing.rules.maxLen" :min="0" :max="9999" style="width: 100%" />
              </div>
            </el-form-item>
          </el-col>
          <el-col v-if="editing.type === 'image'" :span="12">
            <el-form-item label="最多上传张数">
              <el-input-number v-model="editing.rules.maxCount" :min="1" :max="20" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="fieldDialog = false">取消</el-button>
        <el-button type="primary" @click="confirmField">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="bulkVisible" title="批量添加选项" width="480px" align-center>
      <p class="bulk-hint">
        一行一个选项，例如：<br />
        <code>红色</code>、<code>蓝色</code>（值默认取名称）<br />
        需要自定义值时用等号：<code>红色=red</code>
      </p>
      <el-input
        v-model="bulkText"
        type="textarea"
        :rows="8"
        placeholder="红色&#10;蓝色=blue&#10;绿色"
      />
      <div class="bulk-count">识别到 {{ bulkParsed.length }} 个选项</div>
      <template #footer>
        <el-button @click="bulkVisible = false">取消</el-button>
        <el-button @click="applyBulk(false)">追加</el-button>
        <el-button type="primary" @click="applyBulk(true)">覆盖当前选项</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="previewVisible" title="手机端预览" width="380px" align-center>
      <div class="mini-phone" style="margin: 0 auto">
        <div class="mini-head" :style="{ background: form.themeColor || 'var(--theme-color)' }">
          <div class="mini-icon" :style="{ background: form.iconBg }">
            <img v-if="form.iconUrl" :src="form.iconUrl" alt="icon" />
            <span v-else>{{ (form.title || '表')[0] }}</span>
          </div>
          <div>
            <div class="mini-title">{{ form.title || '表单名称' }}</div>
            <div class="mini-sub">{{ form.subtitle || '卡片副标题' }}</div>
          </div>
        </div>
        <div class="mini-body">
          <div v-if="form.description" class="mini-desc">{{ form.description }}</div>
          <FieldsRenderer :fields="form.fields" v-model="previewModel" readonly />
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Plus, Delete, Top, Bottom, DocumentAdd } from '@element-plus/icons-vue'
import FieldsRenderer from '@/components/FieldsRenderer.vue'
import { adminApi, formApi } from '@/api'
import { FIELD_TYPE_LABELS, isOptionType, initModel } from '@/utils/form'
import type { FormField } from '@/types'

const route = useRoute()
const router = useRouter()
const isEdit = computed(() => !!route.params.id)

const saving = ref(false)
const fieldDialog = ref(false)
const previewVisible = ref(false)
const fieldIndex = ref(-1)
const deptTree = ref<any[]>([])
const previewModel = ref<Record<string, any>>({})

const form = reactive<any>({
  title: '',
  subtitle: '',
  type: 'collect',
  description: '',
  iconUrl: '',
  iconBg: '#e8f1ff',
  coverUrl: '',
  themeColor: '',
  badge: '',
  cardStyle: 'card',
  fields: [] as FormField[],
  status: 1,
  needVerify: false,
  verifyMode: '',
  allowMultiple: true,
  maxSubmitPerUser: 0,
  allowSelfView: true,
  allowExport: true,
  recordExportMode: 'all',
  recordExportEmpNos: [] as string[],
  recordExportDeptIds: [] as number[],
  requireStore: true,
  adminOnly: false,
  scopeDeptIds: [] as number[],
  startAt: '',
  endAt: '',
  sort: 0
})

const editing = reactive<any>({
  label: '',
  key: '',
  type: 'text',
  required: false,
  placeholder: '',
  tip: '',
  width: 'full',
  showInList: true,
  options: [] as any[],
  rules: {} as any
})

function onTypeChange(v: string) {
  if (v === 'verify') {
    form.needVerify = true
    form.requireStore = true
    if (form.allowMultiple) form.allowMultiple = false
  }
}

async function uploadIcon(opt: any) {
  const res = await formApi.upload(opt.file)
  form.iconUrl = res.url
}

async function uploadCover(opt: any) {
  const res = await formApi.upload(opt.file)
  form.coverUrl = res.url
}

function addField() {
  fieldIndex.value = -1
  Object.assign(editing, {
    label: '',
    key: '',
    type: 'text',
    required: false,
    placeholder: '',
    tip: '',
    width: 'full',
    showInList: true,
    options: [],
    rules: {}
  })
  fieldDialog.value = true
}

function editField(idx: number) {
  fieldIndex.value = idx
  const f = form.fields[idx]
  Object.assign(editing, JSON.parse(JSON.stringify(f)))
  if (!editing.options) editing.options = []
  if (!editing.rules) editing.rules = {}
  fieldDialog.value = true
}

function autoKey() {
  if (editing.key) return
  const zh = editing.label || ''
  editing.key = zh ? 'f_' + Math.random().toString(36).slice(2, 6) : 'f_' + (form.fields.length + 1)
}

function confirmField() {
  if (!editing.label) {
    ElMessage.warning('请填写字段名称')
    return
  }
  if (!editing.key) autoKey()
  if (!/^[a-zA-Z][a-zA-Z0-9_]*$/.test(editing.key)) {
    ElMessage.warning('字段标识需以字母开头，只能包含字母、数字、下划线')
    return
  }
  if (isOptionType(editing.type) && (!editing.options || editing.options.length === 0)) {
    ElMessage.warning('选项类字段至少需要一个选项')
    return
  }
  if (isOptionType(editing.type)) {
    editing.options = editing.options
      .filter((o: any) => o.label)
      .map((o: any) => ({ label: o.label, value: o.value || o.label }))
  }
  const dup = form.fields.find((f, i) => f.key === editing.key && i !== fieldIndex.value)
  if (dup) {
    ElMessage.warning('字段标识已存在')
    return
  }
  const payload = JSON.parse(JSON.stringify(editing))
  payload.sort = fieldIndex.value === -1 ? form.fields.length + 1 : form.fields[fieldIndex.value].sort
  if (fieldIndex.value === -1) form.fields.push(payload)
  else form.fields[fieldIndex.value] = payload
  previewModel.value = initModel(form.fields)
  fieldDialog.value = false
}

/* ---------------- 批量添加选项 ---------------- */
const bulkVisible = ref(false)
const bulkText = ref('')

// 解析粘贴内容：一行一个选项；支持「名称=值」，自动去掉行首序号/项目符号
const bulkParsed = computed<{ label: string; value: string }[]>(() => {
  const out: { label: string; value: string }[] = []
  const seen = new Set<string>()
  for (const raw of bulkText.value.split(/\r?\n/)) {
    let line = raw.trim()
    if (!line) continue
    line = line.replace(/^(\d+[.、)]|[-*·•])\s*/, '').trim()
    if (!line) continue
    const m = line.match(/^(.*?)\s*[=:：]\s*(.+)$/)
    const label = (m ? m[1] : line).trim()
    const value = (m ? m[2] : line).trim()
    if (!label) continue
    const dedupeKey = value || label
    if (seen.has(dedupeKey)) continue
    seen.add(dedupeKey)
    out.push({ label, value: value || label })
  }
  return out
})

function openBulk() {
  bulkText.value = ''
  bulkVisible.value = true
}

function applyBulk(replace: boolean) {
  const list = bulkParsed.value
  if (!list.length) {
    ElMessage.warning('没有识别到选项，请一行写一个')
    return
  }
  if (replace) {
    editing.options = list
  } else {
    const exists = new Set((editing.options || []).map((o: any) => (o.value || o.label || '').trim()))
    const merged = [...(editing.options || [])]
    for (const it of list) {
      if (exists.has(it.value)) continue
      exists.add(it.value)
      merged.push(it)
    }
    editing.options = merged
  }
  bulkVisible.value = false
  ElMessage.success(`已${replace ? '覆盖为' : '追加'} ${list.length} 个选项`)
}

function removeField(idx: number) {
  form.fields.splice(idx, 1)
}function move(idx: number, dir: number) {
  const target = idx + dir
  if (target < 0 || target >= form.fields.length) return
  const arr = form.fields
  ;[arr[idx], arr[target]] = [arr[target], arr[idx]]
  arr.forEach((f: any, i: number) => (f.sort = i + 1))
}

async function loadDepts() {
  try {
    const res = await adminApi.orgTree()
    deptTree.value = res.list || []
  } catch {
    deptTree.value = []
  }
}

async function loadForm() {
  if (!isEdit.value) return
  const res = await adminApi.formDetail(route.params.id as string)
  Object.assign(form, {
    ...res,
    fields: res.fields || [],
    scopeDeptIds: res.scopeDeptIds || [],
    recordExportMode: res.recordExportMode || 'all',
    recordExportEmpNos: res.recordExportEmpNos || [],
    recordExportDeptIds: res.recordExportDeptIds || [],
    startAt: res.startAt || '',
    endAt: res.endAt || ''
  })
  previewModel.value = initModel(form.fields)
}

async function save() {
  if (!form.title) {
    ElMessage.warning('请填写表单名称')
    return
  }
  if (form.type === 'verify') form.needVerify = true
  if (form.recordExportMode === 'employee' && !form.recordExportEmpNos.length) {
    ElMessage.warning('记录导出权限选择「仅指定工号」时，请至少填写一个工号')
    return
  }
  if (form.recordExportMode === 'dept' && !form.recordExportDeptIds.length && !form.recordExportEmpNos.length) {
    ElMessage.warning('记录导出权限选择「指定部门」时，请至少选择一个部门或填写一个工号')
    return
  }
  saving.value = true
  try {
    const payload = { ...form, fields: form.fields }
    if (isEdit.value) await adminApi.updateForm(route.params.id as string, payload)
    else await adminApi.createForm(payload)
    ElMessage.success('保存成功')
    router.push('/admin/forms')
  } catch {
    /* 已提示 */
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  loadDepts()
  await loadForm()
  previewModel.value = initModel(form.fields)
})
</script>

<style scoped>
.topbar {
  display: flex;
  align-items: center;
  gap: 10px;
  background: #fff;
  padding: 10px 16px;
  border-radius: 10px;
  margin-bottom: 14px;
}

.topbar .title {
  font-weight: 700;
  font-size: 15px;
}

.topbar .spacer {
  flex: 1;
}

.layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 340px;
  gap: 14px;
  align-items: start;
}

@media (max-width: 1100px) {
  .layout {
    grid-template-columns: 1fr;
  }
  .col-side {
    display: none;
  }
}

.block {
  margin-bottom: 14px;
  border-radius: 10px;
}

.icon-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.icon-preview {
  width: 42px;
  height: 42px;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  font-weight: 700;
  color: var(--theme-color);
}

.icon-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

/* 功能开关：分组布局 */
.switch-form .sw-section {
  padding-bottom: 14px;
  margin-bottom: 14px;
  border-bottom: 1px dashed var(--border-color);
}

.switch-form .sw-section.last {
  padding-bottom: 0;
  margin-bottom: 0;
  border-bottom: none;
}

.sw-section-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-sub);
  letter-spacing: 0.4px;
  margin-bottom: 10px;
  position: relative;
  padding-left: 10px;
}

.sw-section-title::before {
  content: '';
  position: absolute;
  left: 0;
  top: 2px;
  bottom: 2px;
  width: 3px;
  border-radius: 2px;
  background: var(--theme-color);
}

/* 基础开关：自适应网格，卡片等高 */
.sw-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 10px;
}

.switch-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--border-color);
  border-radius: 9px;
  width: 100%;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.switch-item:hover {
  border-color: #c7d5ee;
  background: #fafcff;
}

.s-info {
  min-width: 0;
}

.s-label {
  font-size: 13px;
  font-weight: 500;
  line-height: 1.4;
}

.s-desc {
  font-size: 11px;
  color: var(--text-light);
  margin-top: 2px;
  line-height: 1.5;
}

/* 员工端记录导出权限 */
.export-block {
  border: 1px solid var(--border-color);
  border-radius: 10px;
  padding: 12px 14px;
  background: #fafcff;
}

.export-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.export-mode-group {
  flex: 0 0 auto;
}

.export-config {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px dashed var(--border-color);
}

@media (max-width: 768px) {
  .export-head {
    flex-direction: column;
    align-items: stretch;
  }

  .export-mode-group {
    display: flex;
    width: 100%;
  }

  .export-mode-group :deep(.el-radio-button) {
    flex: 1;
    min-width: 0;
  }

  .export-mode-group :deep(.el-radio-button__inner) {
    width: 100%;
    padding-left: 6px;
    padding-right: 6px;
  }
}

.mt0 {
  margin-bottom: 0;
}

.field-head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.field-head .spacer {
  flex: 1;
}

.field-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border: 1px solid var(--border-color);
  border-radius: 9px;
  margin-bottom: 8px;
}

.field-row .idx {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  background: #f1f5fb;
  color: var(--text-sub);
  font-size: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.finfo {
  flex: 1;
  min-width: 0;
}

.fname {
  font-size: 13px;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.req {
  color: #e5484d;
}

.type-tag {
  font-weight: 400;
}

.fkey {
  font-size: 11px;
  color: var(--text-light);
  margin-top: 2px;
}

.fops {
  display: flex;
  align-items: center;
}

.options {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}

.opt-row {
  display: flex;
  gap: 6px;
  align-items: center;
}

.opt-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.opt-tip {
  font-size: 12px;
  color: var(--text-3, #94a3b8);
}

.bulk-hint {
  margin: 0 0 10px;
  font-size: 12.5px;
  color: #64748b;
  line-height: 1.7;
}

.bulk-hint code {
  background: #f1f5f9;
  border-radius: 4px;
  padding: 1px 5px;
  color: #334155;
}

.bulk-count {
  margin-top: 8px;
  font-size: 12.5px;
  color: #1677ff;
}

.col-side {
  position: sticky;
  top: 16px;
}

.preview-card {
  background: #fff;
  border-radius: 10px;
  padding: 12px;
}

.preview-head {
  font-size: 12px;
  color: var(--text-light);
  margin-bottom: 10px;
}

.mini-phone {
  width: 300px;
  max-width: 100%;
  border: 8px solid #1f2937;
  border-radius: 26px;
  overflow: hidden;
  background: var(--bg-color);
  height: 560px;
  overflow-y: auto;
}

.mini-head {
  color: #fff;
  padding: 14px 12px;
  display: flex;
  gap: 10px;
  align-items: center;
}

.mini-icon {
  width: 38px;
  height: 38px;
  border-radius: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  font-weight: 700;
  color: var(--theme-color);
  flex-shrink: 0;
}

.mini-icon img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.mini-title {
  font-size: 14px;
  font-weight: 700;
}

.mini-sub {
  font-size: 11px;
  opacity: 0.85;
  margin-top: 2px;
}

.mini-body {
  padding: 10px 10px 18px;
}

.mini-desc {
  background: #fff;
  border-radius: 10px;
  padding: 9px 11px;
  font-size: 11px;
  color: var(--text-sub);
  line-height: 1.6;
  margin-bottom: 10px;
}

.mini-body :deep(.fields) {
  background: #fff;
  border-radius: 10px;
  padding: 2px 11px;
}

.mini-body :deep(.m-form-item) {
  padding: 9px 0;
}

.mini-body :deep(.m-label) {
  font-size: 12px;
}

.mini-body :deep(.is-half) {
  width: 100% !important;
  margin-left: 0 !important;
}
</style>
