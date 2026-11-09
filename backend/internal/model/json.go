package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// JSONRaw 把任意 JSON 结构存进 text 字段（sqlite / mysql 通用）。
type JSONRaw json.RawMessage

var _ driver.Valuer = JSONRaw(nil)

func (j JSONRaw) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return string(j), nil
}

func (j *JSONRaw) Scan(src interface{}) error {
	if src == nil {
		*j = nil
		return nil
	}
	switch v := src.(type) {
	case []byte:
		*j = append((*j)[0:0], v...)
	case string:
		*j = append((*j)[0:0], []byte(v)...)
	default:
		return errors.New("JSONRaw: 不支持的数据类型")
	}
	return nil
}

func (j JSONRaw) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("null"), nil
	}
	return j, nil
}

func (j *JSONRaw) UnmarshalJSON(b []byte) error {
	if j == nil {
		return errors.New("JSONRaw: UnmarshalJSON on nil pointer")
	}
	*j = append((*j)[0:0], b...)
	return nil
}

// String 返回原始 JSON 字符串。
func (j JSONRaw) String() string {
	if len(j) == 0 {
		return ""
	}
	return string(j)
}

// EncodeJSON 把对象序列化成 JSONRaw。
func EncodeJSON(v interface{}) (JSONRaw, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return JSONRaw(b), nil
}
