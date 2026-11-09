package model

// SubmissionTrend 提交趋势点
type SubmissionTrend struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// DeptStat 部门维度统计
type DeptStat struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}
