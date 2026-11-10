package dto

// ---------- 批量导入 / 导出核查 ----------

// ImportRowError 单行错误
type ImportRowError struct {
	Sheet string `json:"sheet"`
	Row   int    `json:"row"`
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
	Msg   string `json:"msg"`
}

// ImportSheetResult 单个 Sheet 的导入结果
type ImportSheetResult struct {
	Sheet     string `json:"sheet"`
	Total     int    `json:"total"`
	Created   int    `json:"created"`
	Updated   int    `json:"updated"`
	Unchanged int    `json:"unchanged"`
	Failed    int    `json:"failed"`
}

// ImportResult 统一导入结果（含核查明细）
type ImportResult struct {
	Sheets        []ImportSheetResult `json:"sheets"`
	Errors        []ImportRowError    `json:"errors"`
	DeptCreated   int                 `json:"deptCreated"`
	DeptUpdated   int                 `json:"deptUpdated"`
	StoreCreated  int                 `json:"storeCreated"`
	StoreUpdated  int                 `json:"storeUpdated"`
	MemberCreated int                 `json:"memberCreated"`
	MemberUpdated int                 `json:"memberUpdated"`
	LinkedStores  int                 `json:"linkedStores"`  // 成功按区域编码关联到部门的门店数
	LinkedMembers int                 `json:"linkedMembers"` // 成功按门店编码关联到门店的人员数
	ManagerFilled int                 `json:"managerFilled"` // 由门店人员回填店长的门店数
	DurationMs    int64               `json:"durationMs"`
}
