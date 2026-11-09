package jwtutil

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 自定义载荷
type Claims struct {
	EmployeeID uint64 `json:"uid"`
	Role       string `json:"role"`
	jwt.RegisteredClaims
}

// Manager JWT 签发与解析
type Manager struct {
	secret []byte
	expire time.Duration
	issuer string
}

func New(secret string, expireHours int, issuer string) *Manager {
	if expireHours <= 0 {
		expireHours = 24
	}
	if issuer == "" {
		issuer = "form-center"
	}
	return &Manager{
		secret: []byte(secret),
		expire: time.Duration(expireHours) * time.Hour,
		issuer: issuer,
	}
}

// Generate 签发 token，返回 token 与过期时间。
func (m *Manager) Generate(employeeID uint64, role string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(m.expire)
	claims := Claims{
		EmployeeID: employeeID,
		Role:       role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			NotBefore: jwt.NewNumericDate(now.Add(-time.Minute)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, exp, nil
}

// Parse 解析并校验 token。
func (m *Manager) Parse(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("签名算法不支持")
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("token 无效")
	}
	return claims, nil
}

// Expire 返回有效期。
func (m *Manager) Expire() time.Duration { return m.expire }
