package formfield

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"formcenter/internal/model"
)

// 支持的字段类型
const (
	TypeText        = "text"
	TypeTextarea    = "textarea"
	TypeNumber      = "number"
	TypeSelect      = "select"
	TypeMultiSelect = "multi_select"
	TypeRadio       = "radio"
	TypeCheckbox    = "checkbox"
	TypeDate        = "date"
	TypeDatetime    = "datetime"
	TypeTime        = "time"
	TypeStore       = "store"
	TypeEmployee    = "employee"
	TypePhone       = "phone"
	TypeEmail       = "email"
	TypeIDCard      = "idcard"
	TypeImage       = "image"
	TypeSwitch      = "switch"
	TypeRate        = "rate"
)

var typeLabels = map[string]string{
	TypeText: "单行文本", TypeTextarea: "多行文本", TypeNumber: "数字",
	TypeSelect: "下拉选择", TypeMultiSelect: "下拉多选", TypeRadio: "单选",
	TypeCheckbox: "多选", TypeDate: "日期", TypeDatetime: "日期时间",
	TypeTime: "时间", TypeStore: "门店选择", TypeEmployee: "人员",
	TypePhone: "手机号", TypeEmail: "邮箱", TypeIDCard: "身份证",
	TypeImage: "图片上传", TypeSwitch: "开关", TypeRate: "评分",
}

// TypeLabel 返回类型中文名。
func TypeLabel(t string) string {
	if v, ok := typeLabels[t]; ok {
		return v
	}
	return t
}

// KnownTypes 返回全部支持的类型（供后台装修时下拉）。
func KnownTypes() map[string]string { return typeLabels }

// IsOptionType 是否选项类字段。
func IsOptionType(t string) bool {
	switch t {
	case TypeSelect, TypeMultiSelect, TypeRadio, TypeCheckbox:
		return true
	}
	return false
}

var (
	phoneRe    = regexp.MustCompile(`^1[3-9]\d{9}$`)
	emailRe    = regexp.MustCompile(`^[\w.+-]+@[\w-]+\.[\w.-]+$`)
	idCardRe   = regexp.MustCompile(`^\d{17}[\dXx]$|^\d{15}$`)
	dateRe     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	datetimeRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}(:\d{2})?$`)
	timeRe     = regexp.MustCompile(`^\d{2}:\d{2}(:\d{2})?$`)
)

// Validate 校验并规范化提交数据。
// 返回规范化后的数据（数字转 float64、多选转 []string 等），以及错误。
func Validate(fields []model.FormField, raw map[string]interface{}) (map[string]interface{}, error) {
	out := make(map[string]interface{}, len(fields))
	for _, f := range fields {
		val, exists := raw[f.Key]
		if !exists || isEmpty(val) {
			if f.Required {
				return nil, fmt.Errorf("请填写「%s」", f.Label)
			}
			// 非必填且为空：给出零值占位，便于列表展示
			out[f.Key] = emptyValue(f.Type)
			continue
		}
		normalized, err := normalizeOne(f, val)
		if err != nil {
			return nil, fmt.Errorf("「%s」%s", f.Label, err.Error())
		}
		out[f.Key] = normalized
	}
	return out, nil
}

func normalizeOne(f model.FormField, val interface{}) (interface{}, error) {
	switch f.Type {
	case TypeNumber, TypeRate:
		n, err := toFloat(val)
		if err != nil {
			return nil, fmt.Errorf("必须是数字")
		}
		if f.Rules.Min != nil && n < *f.Rules.Min {
			return nil, fmt.Errorf("不能小于 %v", *f.Rules.Min)
		}
		if f.Rules.Max != nil && n > *f.Rules.Max {
			return nil, fmt.Errorf("不能大于 %v", *f.Rules.Max)
		}
		return n, nil

	case TypeSelect, TypeRadio:
		s := strings.TrimSpace(toString(val))
		if s == "" {
			return nil, fmt.Errorf("不能为空")
		}
		if err := checkOptions(f, []string{s}); err != nil {
			return nil, err
		}
		return s, nil

	case TypeMultiSelect, TypeCheckbox:
		list := toStringSlice(val)
		if len(list) == 0 {
			return nil, fmt.Errorf("至少选择一项")
		}
		if err := checkOptions(f, list); err != nil {
			return nil, err
		}
		return list, nil

	case TypeDate:
		s := strings.TrimSpace(toString(val))
		if !dateRe.MatchString(s) || !validDate(s) {
			return nil, fmt.Errorf("日期格式应为 YYYY-MM-DD")
		}
		return s, nil

	case TypeDatetime:
		s := strings.TrimSpace(toString(val))
		if !datetimeRe.MatchString(s) || !validDatetime(s) {
			return nil, fmt.Errorf("时间格式应为 YYYY-MM-DD HH:mm")
		}
		return strings.Replace(s, "T", " ", 1), nil

	case TypeTime:
		s := strings.TrimSpace(toString(val))
		if !timeRe.MatchString(s) || !validTime(s) {
			return nil, fmt.Errorf("时间格式应为 HH:mm")
		}
		return s, nil

	case TypePhone:
		s := strings.TrimSpace(toString(val))
		if !phoneRe.MatchString(s) {
			return nil, fmt.Errorf("手机号格式不正确")
		}
		return s, nil

	case TypeEmail:
		s := strings.TrimSpace(toString(val))
		if !emailRe.MatchString(s) {
			return nil, fmt.Errorf("邮箱格式不正确")
		}
		return s, nil

	case TypeIDCard:
		s := strings.TrimSpace(toString(val))
		if !idCardRe.MatchString(s) {
			return nil, fmt.Errorf("身份证号格式不正确")
		}
		return strings.ToUpper(s), nil

	case TypeImage:
		list := toStringSlice(val)
		if len(list) == 0 {
			return nil, fmt.Errorf("请上传图片")
		}
		if f.Rules.MaxCount > 0 && len(list) > f.Rules.MaxCount {
			return nil, fmt.Errorf("最多上传 %d 张图片", f.Rules.MaxCount)
		}
		return list, nil

	case TypeSwitch:
		return toBool(val), nil

	case TypeStore:
		// 门店值（ID 或对象）由 service 层解析为门店名
		return strings.TrimSpace(toString(val)), nil

	default: // text / textarea / employee
		s := strings.TrimSpace(toString(val))
		if f.Rules.MinLen > 0 && len([]rune(s)) < f.Rules.MinLen {
			return nil, fmt.Errorf("至少 %d 个字符", f.Rules.MinLen)
		}
		if f.Rules.MaxLen > 0 && len([]rune(s)) > f.Rules.MaxLen {
			return nil, fmt.Errorf("最多 %d 个字符", f.Rules.MaxLen)
		}
		if f.Rules.Regex != "" {
			re, err := regexp.Compile(f.Rules.Regex)
			if err == nil && !re.MatchString(s) {
				msg := f.Rules.Message
				if msg == "" {
					msg = "格式不正确"
				}
				return nil, fmt.Errorf("%s", msg)
			}
		}
		return s, nil
	}
}

// validDate 校验日期真实存在（排除 2026-13-01、2026-02-30 等）。
func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// validDatetime 校验日期时间真实存在（兼容 T 分隔与可选秒）。
func validDatetime(s string) bool {
	s = strings.Replace(s, "T", " ", 1)
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if _, err := time.Parse(layout, s); err == nil {
			return true
		}
	}
	return false
}

// validTime 校验钟点合法（时 0-23、分 0-59、秒 0-59）。
func validTime(s string) bool {
	for _, layout := range []string{"15:04:05", "15:04"} {
		if _, err := time.Parse(layout, s); err == nil {
			return true
		}
	}
	return false
}

func checkOptions(f model.FormField, values []string) error {
	if len(f.Options) == 0 {
		return nil
	}
	allowed := make(map[string]struct{}, len(f.Options))
	for _, o := range f.Options {
		allowed[o.Value] = struct{}{}
		allowed[o.Label] = struct{}{}
	}
	for _, v := range values {
		if _, ok := allowed[v]; !ok {
			return fmt.Errorf("包含无效选项：%s", v)
		}
	}
	return nil
}

func emptyValue(t string) interface{} {
	switch t {
	case TypeMultiSelect, TypeCheckbox, TypeImage:
		return []string{}
	case TypeNumber, TypeRate:
		return nil
	case TypeSwitch:
		return false
	default:
		return ""
	}
}

func isEmpty(v interface{}) bool {
	if v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) == ""
	case []interface{}:
		return len(t) == 0
	case []string:
		return len(t) == 0
	case float64:
		return false
	case bool:
		return false
	}
	return false
}

func toString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case bool:
		return strconv.FormatBool(t)
	case map[string]interface{}:
		if name, ok := t["name"].(string); ok {
			return name
		}
		if id, ok := t["id"]; ok {
			return toString(id)
		}
	}
	return ""
}

func toStringSlice(v interface{}) []string {
	switch t := v.(type) {
	case []string:
		out := make([]string, 0, len(t))
		for _, s := range t {
			if strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	case []interface{}:
		out := make([]string, 0, len(t))
		for _, item := range t {
			s := strings.TrimSpace(toString(item))
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		if strings.TrimSpace(t) == "" {
			return nil
		}
		parts := strings.Split(t, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func toFloat(v interface{}) (float64, error) {
	switch t := v.(type) {
	case float64:
		return t, nil
	case int:
		return float64(t), nil
	case int64:
		return float64(t), nil
	case string:
		return strconv.ParseFloat(strings.TrimSpace(t), 64)
	}
	return 0, fmt.Errorf("必须是数字")
}

func toBool(v interface{}) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		b, _ := strconv.ParseBool(t)
		return b
	case float64:
		return t != 0
	}
	return false
}
