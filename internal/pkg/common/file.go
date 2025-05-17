package common

import (
	"context"
	"dream_cloud_chart/pkg/common/constant"
	"mime/multipart"
	"strings"

	"github.com/go-kratos/kratos/v2/transport/http"
)

// FormFile 获取文件
func FormFile(ctx context.Context) (file multipart.File, handler *multipart.FileHeader, err error) {
	request, ok := http.RequestFromServerContext(ctx)
	if !ok {
		err = constant.ErrParams
		return
	}
	return request.FormFile("file")
}

// FormValue 获取参数值
func FormValue(ctx context.Context) (pid string, err error) {
	request, ok := http.RequestFromServerContext(ctx)
	if !ok {
		err = constant.ErrParams
		return
	}
	// 获取pid参数
	pid = strings.TrimSpace(request.FormValue("pid"))
	if pid == "" {
		return "", constant.ErrParams
	}
	return
}

// FormSpaceID 获取空间ID
func FormSpaceID(ctx context.Context) (pid string, err error) {
	request, ok := http.RequestFromServerContext(ctx)
	if !ok {
		err = constant.ErrParams
		return
	}
	// 获取pid参数
	pid = strings.TrimSpace(request.FormValue("spaceId"))
	// 默认值为0
	if pid == "" {
		return "0", nil
	}
	return
}

// IsAllowedFileExt 判断文件名后缀是否在允许的范围内
func IsAllowedFileExt(ext string) bool {
	// 判断文件名后缀是否在允许的范围内
	allowedExtList := []string{".jpg", ".jpeg", ".png", ".gif"}
	for _, allowedExt := range allowedExtList {
		if strings.EqualFold(ext, allowedExt) {
			return true
		}
	}
	return false
}
