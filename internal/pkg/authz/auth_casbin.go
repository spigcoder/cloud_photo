package authz

import (
	"context"
	"dream_cloud_chart/pkg/common/constant"
	"time"

	"github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"
	jwtV5 "github.com/golang-jwt/jwt/v5"
	"github.com/tx7do/kratos-casbin/authz"
)

// TokenClaims JWT中携带的用户信息
type TokenClaims struct {
	UserID   int64  `json:"user_id"`
	RoleID   int64  `json:"role_id"`
	RoleKey  string `json:"role_key"`
	Nickname string `json:"nickname"`
	jwtV5.RegisteredClaims
}

type securityUser struct {
	Path        string // 请求路径
	Method      string // HTTP方法 (GET, POST等)
	AuthorityId string // 用户身份/角色ID
	Domain      string // 域/租户信息(用于多租户系统)
}

func NewSecurityUser() authz.SecurityUser {
	return &securityUser{}
}

// ParseFromContext 从上下文中解析出用户身份信息
func (su *securityUser) ParseFromContext(ctx context.Context) error {
	// 1. 从上下文中获取JWT claims
	claims, err := FromContext(ctx)
	if err != nil {
		return err
	}
	roleKey := ctx.Value("X-Domain")
	if roleKey != nil {
		if roleKey.(string) != "" {
			su.AuthorityId = roleKey.(string)
		}
	} else {
		su.AuthorityId = claims.RoleKey
	}

	// 2. 从上下文中获取传输信息
	ts, ok := transport.FromServerContext(ctx)
	if !ok {
		return constant.ErrUserTokenMiss
	}
	su.Path = ts.Operation()

	// 3. 获取HTTP传输器并提取方法
	ht, ok := ts.(http.Transporter)
	if !ok {
		return constant.ErrUserClaimsMiss
	}
	su.Method = ht.Request().Method
	// 多租户
	//su.Domain = ctx.Value("Domain").(string)
	return nil
}

func (su *securityUser) GetSubject() string {
	return su.AuthorityId
}

func (su *securityUser) GetObject() string {
	return su.Path
}

func (su *securityUser) GetAction() string {
	return su.Method
}

func (su *securityUser) GetDomain() string {
	return su.Domain
}

// FromContext 从上下文中获取TokenClaims
func FromContext(ctx context.Context) (*TokenClaims, error) {
	claims, ok := jwt.FromContext(ctx)
	if !ok {
		return nil, constant.ErrUserTokenMiss
	}
	return claims.(*TokenClaims), nil
}

// MustFromContext 必须从上下文中获取TokenClaims
func MustFromContext(ctx context.Context) (*TokenClaims, error) {
	claims, err := FromContext(ctx)
	if err != nil {
		return nil, err
	}
	return claims, nil
}

// NewToken 生成Token
func NewToken(key string, expireAt time.Time, userID, roleID int64, roleKey, nickname string) (string, error) {
	// 指定签名方法 以及要封装的数据
	claims := jwtV5.NewWithClaims(jwtV5.SigningMethodHS256, &TokenClaims{
		UserID:   userID,
		RoleID:   roleID,
		Nickname: nickname,
		RoleKey:  roleKey,
		// 指定签发者和过期时间
		RegisteredClaims: jwtV5.RegisteredClaims{
			Issuer:    "admin",
			ExpiresAt: jwtV5.NewNumericDate(expireAt),
		},
	})
	return claims.SignedString([]byte(key))
}
