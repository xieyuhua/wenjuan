package pagination

// Query 通用分页参数
type Query struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"pageSize" json:"pageSize"`
}

const (
	defaultPageSize = 20
	maxPageSize     = 200
)

// Normalize 归一化分页参数。
func (q *Query) Normalize() {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = defaultPageSize
	}
	if q.PageSize > maxPageSize {
		q.PageSize = maxPageSize
	}
}

func (q Query) Offset() int {
	p := q.Page
	if p <= 0 {
		p = 1
	}
	return (p - 1) * q.Limit()
}

func (q Query) Limit() int {
	s := q.PageSize
	if s <= 0 {
		s = defaultPageSize
	}
	if s > maxPageSize {
		s = maxPageSize
	}
	return s
}

// Result 分页结果
type Result struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

// NewResult 构造分页结果。
func NewResult(list interface{}, total int64, q Query) Result {
	q.Normalize()
	return Result{List: list, Total: total, Page: q.Page, PageSize: q.PageSize}
}
