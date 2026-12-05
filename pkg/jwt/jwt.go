package jwt

import (
	"errors"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

const (
	TokenTypeUser  = "user"
	TokenTypeAdmin = "admin"
)

// Claims 定义小程序普通成员 JWT 载荷，确保每个请求可直接提取隔离维度 team_id。
type Claims struct {
	TokenType string `json:"typ"`
	UserID    uint64 `json:"uid"`
	TeamID    uint64 `json:"tid"`
	Role      string `json:"role"`
	jwtlib.RegisteredClaims
}

// AdminClaims 定义超级管理员 JWT 载荷，与普通成员 Token 严格隔离。
type AdminClaims struct {
	TokenType string `json:"typ"`
	AdminID   uint64 `json:"aid"`
	Username  string `json:"usr"`
	jwtlib.RegisteredClaims
}

// Manager 负责用户与超级管理员 JWT 签发与校验。
type Manager struct {
	secret      []byte
	ttl         time.Duration
	adminSecret []byte
	adminTTL    time.Duration
}

func NewManager(secret string, ttl time.Duration, adminSecret string, adminTTL time.Duration) *Manager {
	if adminSecret == "" {
		adminSecret = secret + ":admin"
	}
	if adminTTL <= 0 {
		adminTTL = 24 * time.Hour
	}
	return &Manager{
		secret:      []byte(secret),
		ttl:         ttl,
		adminSecret: []byte(adminSecret),
		adminTTL:    adminTTL,
	}
}

func (m *Manager) Generate(userID, teamID uint64, role string) (string, time.Duration, error) {
	now := time.Now()
	claims := Claims{
		TokenType: TokenTypeUser,
		UserID:    userID,
		TeamID:    teamID,
		Role:      role,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer:    "yunshanghua",
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(m.ttl)),
		},
	}

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", 0, err
	}
	return signed, m.ttl, nil
}

func (m *Manager) Parse(tokenString string) (*Claims, error) {
	token, err := jwtlib.ParseWithClaims(tokenString, &Claims{}, func(t *jwtlib.Token) (any, error) {
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid || claims.TokenType != TokenTypeUser {
		return nil, errors.New("invalid user token claims")
	}
	return claims, nil
}

func (m *Manager) GenerateAdmin(adminID uint64, username string) (string, time.Duration, error) {
	now := time.Now()
	claims := AdminClaims{
		TokenType: TokenTypeAdmin,
		AdminID:   adminID,
		Username:  username,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer:    "yunshanghua-admin",
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(m.adminTTL)),
		},
	}

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.adminSecret)
	if err != nil {
		return "", 0, err
	}
	return signed, m.adminTTL, nil
}

func (m *Manager) ParseAdmin(tokenString string) (*AdminClaims, error) {
	token, err := jwtlib.ParseWithClaims(tokenString, &AdminClaims{}, func(t *jwtlib.Token) (any, error) {
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return m.adminSecret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AdminClaims)
	if !ok || !token.Valid || claims.TokenType != TokenTypeAdmin {
		return nil, errors.New("invalid admin token claims")
	}
	return claims, nil
}
