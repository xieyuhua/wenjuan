package dto

type Stats struct {
	FormCount       int64          `json:"formCount"`
	SubmissionCount int64          `json:"submissionCount"`
	TodayCount      int64          `json:"todayCount"`
	PendingCount    int64          `json:"pendingCount"`
	EmployeeCount   int64          `json:"employeeCount"`
	StoreCount      int64          `json:"storeCount"`
	Trend           []TrendPoint   `json:"trend"`
	ByForm          []FormStatItem `json:"byForm"`
	ByDept          []KeyValueItem `json:"byDept"`
}

type TrendPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type FormStatItem struct {
	FormID  uint64 `json:"formId"`
	Title   string `json:"title"`
	Type    string `json:"type"`
	Count   int64  `json:"count"`
	Pending int64  `json:"pending"`
}

type KeyValueItem struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// LogQuery 操作日志查询
