package dto

// ---------- 鉴权 ----------

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type WeComMockLoginReq struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	DeptID uint64 `json:"deptId"`
}

type ChangePasswordReq struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6,max=32"`
}

type ProfileVO struct {
	ID           uint64   `json:"id"`
	Username     string   `json:"username"`
	Name         string   `json:"name"`
	Avatar       string   `json:"avatar"`
	Mobile       string   `json:"mobile"`
	EmployeeNo   string   `json:"employeeNo"`
	Position     string   `json:"position"`
	Role         string   `json:"role"`
	RoleName     string   `json:"roleName"`
	DeptID       uint64   `json:"deptId"`
	DeptName     string   `json:"deptName"`
	DeptPath     string   `json:"deptPath"`
	DeptFullName string   `json:"deptFullName"`
	DeptNames    []string `json:"deptNames"`
	IsAdmin      bool     `json:"isAdmin"`
	IsSuperAdmin bool     `json:"isSuperAdmin"`
}

type LoginResp struct {
	Token     string     `json:"token"`
	ExpiresAt string     `json:"expiresAt"`
	Profile   *ProfileVO `json:"profile"`
}
