package response

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"formcenter/internal/pkg/apperr"
)

// Body 统一响应体
type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Trace   string      `json:"trace,omitempty"`
}

// OK 成功响应
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: "ok", Data: data})
}

// OKMsg 带自定义提示的成功响应
func OKMsg(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: message, Data: data})
}

// Fail 统一错误出口（业务错误原样返回，未知错误记录日志并脱敏）
func Fail(c *gin.Context, err error) {
	var be *apperr.Error
	if errors.As(err, &be) {
		c.AbortWithStatusJSON(be.HTTPStatus, Body{Code: be.Code, Message: be.Message})
		return
	}
	log.Printf("[error] %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, Body{Code: 50000, Message: "服务器开小差了，请稍后重试"})
}
