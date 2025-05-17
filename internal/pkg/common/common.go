package common

import (
	"context"
	"dream_cloud_chart/internal/pkg/authz"
	"strconv"
)

// GetAdminNickname 获取当前登录管理员昵称
func GetAdminNickname(ctx context.Context) (string, error) {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return "", err
	}
	return claims.Nickname, nil
}

// GetLoginUid 获取当前登录用户ID
func GetLoginUid(ctx context.Context) (string, error) {
	claims, err := authz.MustFromContext(ctx)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(claims.UserID, 10), nil
}
