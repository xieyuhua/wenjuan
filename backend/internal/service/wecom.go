package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"formcenter/internal/config"
)

// WeComUser 企业微信成员信息
type WeComUser struct {
	UserID   string
	Name     string
	Mobile   string
	Email    string
	Avatar   string
	Position string
	DeptIDs  []int64
}

// WeComDept 企业微信部门信息
type WeComDept struct {
	ID       int64
	Name     string
	ParentID int64
	Order    int
}

// WeComClient 企业微信接口抽象：真实实现 / Mock 实现（本地开发免配置）
type WeComClient interface {
	Enabled() bool
	Mock() bool
	AuthorizeURL(state, redirectURI string) string
	GetUserIDByCode(code string) (string, error)
	GetUser(userID string) (*WeComUser, error)
	GetDeptList() ([]WeComDept, error)
	GetDeptUsers(deptID int64) ([]WeComUser, error)
	CorpID() string
}

// NewWeComClient 根据配置选择真实/Mock 实现。
func NewWeComClient(cfg *config.Config) WeComClient {
	if cfg.MockLoginEnabled() {
		return &mockWeCom{mock: map[string]*WeComUser{
			"zhangsan": {UserID: "zhangsan", Name: "张三", Mobile: "13800000001", Position: "门店运营专员", DeptIDs: []int64{5}},
			"lisi":     {UserID: "lisi", Name: "李四", Mobile: "13800000002", Position: "区域督导", DeptIDs: []int64{7}},
			"wangwu":   {UserID: "wangwu", Name: "王五", Mobile: "13800000003", Position: "门店店长", DeptIDs: []int64{8}},
			"manager":  {UserID: "manager", Name: "王经理", Mobile: "13800000009", Position: "华东大区经理", DeptIDs: []int64{3}},
			"admin":    {UserID: "admin", Name: "系统管理员", Mobile: "13800000000", Position: "信息技术部", DeptIDs: []int64{10}},
		}}
	}
	return &realWeCom{
		corpID:  cfg.WeCom.CorpID,
		agentID: cfg.WeCom.AgentID,
		secret:  cfg.WeCom.Secret,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// ---------- 真实实现 ----------

type realWeCom struct {
	corpID  string
	agentID string
	secret  string
	client  *http.Client

	mu          sync.Mutex
	token       string
	tokenExpire time.Time
}

func (w *realWeCom) Enabled() bool  { return w.corpID != "" && w.secret != "" }
func (w *realWeCom) Mock() bool     { return false }
func (w *realWeCom) CorpID() string { return w.corpID }

// AuthorizeURL 构造企业微信网页授权链接（snsapi_base 静默授权，可获取 userid）。
func (w *realWeCom) AuthorizeURL(state, redirectURI string) string {
	v := url.Values{}
	v.Set("appid", w.corpID)
	v.Set("redirect_uri", redirectURI)
	v.Set("response_type", "code")
	v.Set("scope", "snsapi_base")
	v.Set("state", state)
	v.Set("agentid", w.agentID)
	return "https://open.weixin.qq.com/connect/oauth2/authorize?" + v.Encode() + "#wechat_redirect"
}

func (w *realWeCom) accessToken() (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.token != "" && time.Now().Before(w.tokenExpire) {
		return w.token, nil
	}
	api := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/gettoken?corpid=%s&corpsecret=%s",
		url.QueryEscape(w.corpID), url.QueryEscape(w.secret))
	var resp struct {
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := w.getJSON(api, &resp); err != nil {
		return "", err
	}
	if resp.ErrCode != 0 {
		return "", fmt.Errorf("获取 access_token 失败: [%d] %s", resp.ErrCode, resp.ErrMsg)
	}
	w.token = resp.AccessToken
	// 提前 5 分钟过期
	w.tokenExpire = time.Now().Add(time.Duration(resp.ExpiresIn-300) * time.Second)
	return w.token, nil
}

func (w *realWeCom) GetUserIDByCode(code string) (string, error) {
	token, err := w.accessToken()
	if err != nil {
		return "", err
	}
	api := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/auth/getuserinfo?access_token=%s&code=%s",
		url.QueryEscape(token), url.QueryEscape(code))
	var resp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		UserID  string `json:"userid"`
		OpenID  string `json:"openid"`
	}
	if err := w.getJSON(api, &resp); err != nil {
		return "", err
	}
	if resp.ErrCode != 0 {
		return "", fmt.Errorf("企业微信授权失败: [%d] %s", resp.ErrCode, resp.ErrMsg)
	}
	if resp.UserID == "" {
		return "", fmt.Errorf("非企业成员，无法登录")
	}
	return resp.UserID, nil
}

func (w *realWeCom) GetUser(userID string) (*WeComUser, error) {
	token, err := w.accessToken()
	if err != nil {
		return nil, err
	}
	api := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/user/get?access_token=%s&userid=%s",
		url.QueryEscape(token), url.QueryEscape(userID))
	var resp struct {
		ErrCode  int     `json:"errcode"`
		ErrMsg   string  `json:"errmsg"`
		UserID   string  `json:"userid"`
		Name     string  `json:"name"`
		Mobile   string  `json:"mobile"`
		Email    string  `json:"email"`
		Avatar   string  `json:"avatar"`
		Position string  `json:"position"`
		DeptIDs  []int64 `json:"department"`
	}
	if err := w.getJSON(api, &resp); err != nil {
		return nil, err
	}
	if resp.ErrCode != 0 {
		return nil, fmt.Errorf("获取成员信息失败: [%d] %s", resp.ErrCode, resp.ErrMsg)
	}
	return &WeComUser{
		UserID: resp.UserID, Name: resp.Name, Mobile: resp.Mobile,
		Email: resp.Email, Avatar: resp.Avatar, Position: resp.Position, DeptIDs: resp.DeptIDs,
	}, nil
}

func (w *realWeCom) GetDeptList() ([]WeComDept, error) {
	token, err := w.accessToken()
	if err != nil {
		return nil, err
	}
	api := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/department/list?access_token=%s", url.QueryEscape(token))
	var resp struct {
		ErrCode    int    `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
		Department []struct {
			ID       int64  `json:"id"`
			Name     string `json:"name"`
			ParentID int64  `json:"parentid"`
			Order    int    `json:"order"`
		} `json:"department"`
	}
	if err := w.getJSON(api, &resp); err != nil {
		return nil, err
	}
	if resp.ErrCode != 0 {
		return nil, fmt.Errorf("获取部门失败: [%d] %s", resp.ErrCode, resp.ErrMsg)
	}
	out := make([]WeComDept, 0, len(resp.Department))
	for _, d := range resp.Department {
		out = append(out, WeComDept{ID: d.ID, Name: d.Name, ParentID: d.ParentID, Order: d.Order})
	}
	return out, nil
}

func (w *realWeCom) GetDeptUsers(deptID int64) ([]WeComUser, error) {
	token, err := w.accessToken()
	if err != nil {
		return nil, err
	}
	api := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/user/simplelist?access_token=%s&department_id=%d&fetch_child=0",
		url.QueryEscape(token), deptID)
	var resp struct {
		ErrCode  int    `json:"errcode"`
		ErrMsg   string `json:"errmsg"`
		UserList []struct {
			UserID string `json:"userid"`
			Name   string `json:"name"`
		} `json:"userlist"`
	}
	if err := w.getJSON(api, &resp); err != nil {
		return nil, err
	}
	if resp.ErrCode != 0 {
		return nil, fmt.Errorf("获取部门成员失败: [%d] %s", resp.ErrCode, resp.ErrMsg)
	}
	out := make([]WeComUser, 0, len(resp.UserList))
	for _, u := range resp.UserList {
		out = append(out, WeComUser{UserID: u.UserID, Name: u.Name, DeptIDs: []int64{deptID}})
	}
	return out, nil
}

func (w *realWeCom) getJSON(api string, out interface{}) error {
	resp, err := w.client.Get(api)
	if err != nil {
		return fmt.Errorf("请求企业微信接口失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("解析企业微信响应失败: %w", err)
	}
	return nil
}

// ---------- Mock 实现（本地开发 / 演示） ----------

type mockWeCom struct {
	mock map[string]*WeComUser
}

func (w *mockWeCom) Enabled() bool  { return true }
func (w *mockWeCom) Mock() bool     { return true }
func (w *mockWeCom) CorpID() string { return "mock-corp" }

func (w *mockWeCom) AuthorizeURL(state, redirectURI string) string {
	// Mock 模式下直接由前端走模拟授权页
	return "/login?mock=1&state=" + url.QueryEscape(state) + "&redirect_uri=" + url.QueryEscape(redirectURI)
}

func (w *mockWeCom) GetUserIDByCode(code string) (string, error) {
	if strings.TrimSpace(code) == "" {
		return "", fmt.Errorf("缺少授权 code")
	}
	return code, nil
}

func (w *mockWeCom) GetUser(userID string) (*WeComUser, error) {
	if u, ok := w.mock[userID]; ok {
		return u, nil
	}
	return &WeComUser{UserID: userID, Name: "模拟用户-" + userID, DeptIDs: []int64{}}, nil
}

func (w *mockWeCom) GetDeptList() ([]WeComDept, error) {
	return []WeComDept{
		{ID: 1, Name: "示例企业有限公司", ParentID: 0},
		{ID: 2, Name: "运营管理中心", ParentID: 1},
		{ID: 3, Name: "华东大区", ParentID: 1},
		{ID: 4, Name: "华南大区", ParentID: 1},
	}, nil
}

func (w *mockWeCom) GetDeptUsers(deptID int64) ([]WeComUser, error) {
	out := make([]WeComUser, 0)
	for _, u := range w.mock {
		if len(u.DeptIDs) > 0 && u.DeptIDs[0] == deptID {
			out = append(out, *u)
		}
	}
	return out, nil
}
