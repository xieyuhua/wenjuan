package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"formcenter/internal/config"
	"formcenter/internal/middleware"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// Handlers HTTP 层容器
type Handlers struct {
	Config     *config.Config
	Auth       *AuthHandler
	Form       *FormHandler
	Submission *SubmissionHandler
	Store      *StoreHandler
	Org        *OrgHandler
	Setting    *SettingHandler
	Upload     *UploadHandler
	Import     *ImportHandler
	Log        *LogHandler
	Workbench  *WorkbenchHandler
	Plugin     *PluginHandler
	Booking    *BookingHandler
}

func New(svc *service.Services, cfg *config.Config) *Handlers {
	return &Handlers{
		Config:     cfg,
		Auth:       &AuthHandler{svc: svc, cfg: cfg},
		Form:       &FormHandler{svc: svc},
		Submission: &SubmissionHandler{svc: svc},
		Store:      &StoreHandler{svc: svc},
		Org:        &OrgHandler{svc: svc},
		Setting:    &SettingHandler{svc: svc, cfg: cfg},
		Upload:     &UploadHandler{svc: svc},
		Import:     &ImportHandler{svc: svc},
		Log:        &LogHandler{svc: svc},
		Workbench:  &WorkbenchHandler{svc: svc},
		Plugin:     &PluginHandler{svc: svc},
		Booking:    &BookingHandler{svc: svc},
	}
}

// bindJSON 统一绑定请求体。
func bindJSON(c *gin.Context, obj interface{}) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		response.Fail(c, apperr.BadRequest("参数校验失败：%s", err.Error()))
		return false
	}
	return true
}

// bindQuery 统一绑定查询参数。
func bindQuery(c *gin.Context, obj interface{}) bool {
	if err := c.ShouldBindQuery(obj); err != nil {
		response.Fail(c, apperr.BadRequest("查询参数不正确：%s", err.Error()))
		return false
	}
	return true
}

// pathID 解析路径中的 :id。
func pathID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, apperr.BadRequest("ID 不合法"))
		return 0, false
	}
	return id, true
}

// currentUser 当前登录人（由 Auth 中间件注入）。
func currentUser(c *gin.Context) *model.Employee {
	return middleware.CurrentEmployee(c)
}
