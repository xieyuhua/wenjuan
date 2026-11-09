package apperr

import (
	"fmt"
	"net/http"
)

// Error 业务错误：同时携带业务码与 HTTP 状态。
type Error struct {
	Code       int    // 业务错误码
	Message    string // 面向用户的提示
	HTTPStatus int
}

func (e *Error) Error() string { return e.Message }

func New(code, httpStatus int, message string) *Error {
	return &Error{Code: code, Message: message, HTTPStatus: httpStatus}
}

// BadRequest 参数错误
func BadRequest(format string, args ...interface{}) *Error {
	return New(40000, http.StatusBadRequest, fmt.Sprintf(format, args...))
}

// Unauthorized 未登录 / 登录失效
func Unauthorized(format string, args ...interface{}) *Error {
	return New(40100, http.StatusUnauthorized, fmt.Sprintf(format, args...))
}

// Forbidden 无权限
func Forbidden(format string, args ...interface{}) *Error {
	return New(40300, http.StatusForbidden, fmt.Sprintf(format, args...))
}

// NotFound 资源不存在
func NotFound(format string, args ...interface{}) *Error {
	return New(40400, http.StatusNotFound, fmt.Sprintf(format, args...))
}

// Conflict 状态冲突（重复提交、已核销等）
func Conflict(format string, args ...interface{}) *Error {
	return New(40900, http.StatusConflict, fmt.Sprintf(format, args...))
}

// Internal 服务内部错误
func Internal(format string, args ...interface{}) *Error {
	return New(50000, http.StatusInternalServerError, fmt.Sprintf(format, args...))
}
