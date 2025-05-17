package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

type ImageSearchResult struct {
	ThumbUrl string // 缩略图地址
	FormUrl  string // 来源地址
}

type ApiRepo interface {
	GetImagePageUrl(imageUrl string) (string, error)
	GetImageFirstUrl(url string) (string, error)
	GetImageList(url string) ([]*ImageSearchResult, error)
}

// ApiUseCase 解析调用第三方API服务
type ApiUseCase struct {
	repo ApiRepo
	log  *log.Helper
}

func NewApiUseCase(repo ApiRepo, logger log.Logger) *ApiUseCase {
	return &ApiUseCase{
		log:  log.NewHelper(logger),
		repo: repo,
	}
}

// GetImageList 以图搜图 根据原图地址获取相似图片
func (a *ApiUseCase) GetImageList(ctx context.Context, url string) ([]*ImageSearchResult, error) {
	// 获取图片搜索页面
	htmlUrl, err := a.repo.GetImagePageUrl(url)
	if err != nil {
		return nil, err
	}
	// 获取图片列表页面
	listUrl, err := a.repo.GetImageFirstUrl(htmlUrl)
	if err != nil {
		return nil, err
	}
	// 获取图片信息
	return a.repo.GetImageList(listUrl)
}
