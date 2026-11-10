package dto

// ---------- 通用 ----------

type IDReq struct {
	ID uint64 `uri:"id" binding:"required,min=1"`
}
