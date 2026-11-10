import { adminPluginApi, adminFormApi } from './form'
import { adminStoreApi } from './store'
import { adminOrgApi } from './org'
import { adminSettingApi } from './setting'
import { adminWorkbenchApi } from './workbench'
import { bookingApi } from './booking'

export { adminPluginApi, adminFormApi, adminStoreApi, adminOrgApi, adminSettingApi, adminWorkbenchApi, bookingApi }

/**
 * 后台接口汇总：按业务域拆在 admin/*.ts，这里合并成一个对象，
 * 页面照旧 `adminApi.xxx()` 使用；新增业务只需加一个文件并在下方展开。
 */
export const adminApi = {
  ...adminPluginApi,
  ...adminFormApi,
  ...adminStoreApi,
  ...adminOrgApi,
  ...adminSettingApi,
  ...adminWorkbenchApi,
  ...bookingApi
}
