package biz

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/data/dal/model"

	"github.com/shopspring/decimal"

	"github.com/go-kratos/kratos/v2/log"
)

type AnalyzeRepo interface {
}

// AnalyzeUseCase 解析调用第三方API服务
type AnalyzeUseCase struct {
	repo    AnalyzeRepo
	space   *SpaceUseCase
	picture *PictureUseCase
	log     *log.Helper
}

func NewAnalyzeUseCase(repo AnalyzeRepo, space *SpaceUseCase, logger log.Logger, picture *PictureUseCase) *AnalyzeUseCase {
	return &AnalyzeUseCase{
		log:     log.NewHelper(logger),
		repo:    repo,
		space:   space,
		picture: picture,
	}
}

// AnalyzeSpaceUsage 查询图库使用情况
func (a *AnalyzeUseCase) AnalyzeSpaceUsage(ctx context.Context, isPublic bool) (*v1.AnalyzeSpaceUsageResponse, error) {
	err := a.AnalyzeCheckAuthSpace(ctx, 0)
	if err != nil {
		return nil, err
	}
	var spaceUsages []*SpaceUsageCondition
	// 统计公共图库访问资源使用情况
	if isPublic { // 公共
		spaceUsages, err = a.picture.SpaceUsageAllOrPublic(ctx, false, true, 0)
	} else { // 全部
		spaceUsages, err = a.picture.SpaceUsageAllOrPublic(ctx, true, false, 0)
	}
	if err != nil {
		return nil, err
	}
	var userSize int64
	for _, spaceUsage := range spaceUsages {
		userSize += spaceUsage.TotalSize
	}
	return &v1.AnalyzeSpaceUsageResponse{
		// 公共图库绝大多数数据无上限
		MaxSize:         0,
		MaxCount:        0,
		UsedSize:        userSize,
		UsedCount:       int64(len(spaceUsages)),
		SizeUsageRatio:  0,
		CountUsageRatio: 0,
	}, nil
}

// AnalyzeUsageBySpaceId 查询图库使用情况通过spaceId
func (a *AnalyzeUseCase) AnalyzeUsageBySpaceId(ctx context.Context, spaceId int64) (*v1.AnalyzeSpaceUsageResponse, error) {
	err := a.AnalyzeCheckAuthSpace(ctx, spaceId)
	if err != nil {
		return nil, err
	}
	space, err := a.space.SpaceFind(ctx, spaceId)
	if err != nil {
		return nil, err
	}
	var spaceUsages []*SpaceUsageCondition
	// 统计用户个人图库访问资源使用情况
	spaceUsages, err = a.picture.SpaceUsageAllOrPublic(ctx, false, false, spaceId)
	if err != nil {
		return nil, err
	}
	var userSize int64
	for _, spaceUsage := range spaceUsages {
		userSize += spaceUsage.TotalSize
	}
	return &v1.AnalyzeSpaceUsageResponse{
		// 公共图库绝大多数数据无上限
		MaxSize:         space.MaxSize,
		MaxCount:        space.MaxCount,
		UsedSize:        userSize,
		UsedCount:       int64(len(spaceUsages)),
		SizeUsageRatio:  float32(decimal.NewFromFloat(float64(space.TotalSize) / float64(space.MaxSize)).Round(4).InexactFloat64()),
		CountUsageRatio: float32(decimal.NewFromFloat(float64(space.TotalCount) / float64(space.MaxCount)).Round(4).InexactFloat64()),
	}, nil
}

// AnalyzeSpaceCategory 空间分类分析
func (a *AnalyzeUseCase) AnalyzeSpaceCategory(ctx context.Context, isPublic, isQueryAll bool, spaceId int64) ([]*SpaceCategoryCondition, error) {
	var err error
	var spaceUsages []*SpaceCategoryCondition
	// 统计公共图库访问资源使用情况
	if isPublic { // 公共
		if err = a.AnalyzeCheckAuthSpace(ctx, 0); err != nil {
			return nil, err
		}
		spaceUsages, err = a.picture.SpaceUsageCategory(ctx, false, true, 0)
	} else if isQueryAll { // 全部
		if err = a.AnalyzeCheckAuthSpace(ctx, 0); err != nil {
			return nil, err
		}
		spaceUsages, err = a.picture.SpaceUsageCategory(ctx, true, false, 0)
	} else {
		if err = a.AnalyzeCheckAuthSpace(ctx, spaceId); err != nil {
			return nil, err
		}
		spaceUsages, err = a.picture.SpaceUsageCategory(ctx, false, false, spaceId)
	}
	if err != nil {
		return nil, err
	}
	for i, v := range spaceUsages {
		if v.Category == "" {
			spaceUsages[i].Category = "未分类"
		}
	}
	return spaceUsages, nil
}

// AnalyzeSpaceTags 空间标签分析
func (a *AnalyzeUseCase) AnalyzeSpaceTags(ctx context.Context, isPublic, isQueryAll bool, spaceId int64) ([]*SpaceTagsCondition, error) {
	var err error
	var spaceUsages []*SpaceTagsCondition
	// 统计公共图库访问资源使用情况
	if isPublic { // 公共
		if err = a.AnalyzeCheckAuthSpace(ctx, 0); err != nil {
			return nil, err
		}
		spaceUsages, err = a.picture.SpaceUsageTags(ctx, false, true, 0)
	} else if isQueryAll { // 全部
		if err = a.AnalyzeCheckAuthSpace(ctx, 0); err != nil {
			return nil, err
		}
		spaceUsages, err = a.picture.SpaceUsageTags(ctx, true, false, 0)
	} else {
		if err = a.AnalyzeCheckAuthSpace(ctx, spaceId); err != nil {
			return nil, err
		}
		spaceUsages, err = a.picture.SpaceUsageTags(ctx, false, false, spaceId)
	}
	if err != nil {
		return nil, err
	}
	for i, v := range spaceUsages {
		if v.Tags == "" || v.Tags == "null" {
			spaceUsages[i].Tags = "未分类"
		}
	}
	return spaceUsages, nil
}

// AnalyzeSpacePictureSize 空间图片大小范围分析
func (a *AnalyzeUseCase) AnalyzeSpacePictureSize(ctx context.Context, isPublic, isQueryAll bool, spaceId int64) ([]*SpaceAnalyzeCondition, error) {
	var err error
	var spaceSize []int32
	var spaceAnalyze []*SpaceAnalyzeCondition
	// 统计公共图库访问资源使用情况
	if isPublic { // 公共
		if err = a.AnalyzeCheckAuthSpace(ctx, 0); err != nil {
			return nil, err
		}
		spaceSize, err = a.picture.SpacePictureSizeAnalyze(ctx, false, true, 0)
	} else if isQueryAll { // 全部
		if err = a.AnalyzeCheckAuthSpace(ctx, 0); err != nil {
			return nil, err
		}
		spaceSize, err = a.picture.SpacePictureSizeAnalyze(ctx, true, false, 0)
	} else {
		if err = a.AnalyzeCheckAuthSpace(ctx, spaceId); err != nil {
			return nil, err
		}
		spaceSize, err = a.picture.SpacePictureSizeAnalyze(ctx, false, false, spaceId)
	}
	if err != nil {
		return nil, err
	}
	sizeRange := map[string]int32{
		"0-100KB":     0,
		"100KB-500KB": 0,
		"500KB-1MB":   0,
		">1MB":        0,
	}
	for _, v := range spaceSize {
		switch {
		case v < 100*1024:
			sizeRange["0-100KB"]++
		case v < 500*1024:
			sizeRange["100KB-500KB"]++
		case v < 1*1024*1024:
			sizeRange["500KB-1MB"]++
		default:
			sizeRange[">1MB"]++
		}
	}
	for k, v := range sizeRange {
		spaceAnalyze = append(spaceAnalyze, &SpaceAnalyzeCondition{
			SizeRange: k,
			Count:     int64(v),
		})
	}
	return spaceAnalyze, nil
}

// AnalyzeSpaceUser 用户上传行为分析
func (a *AnalyzeUseCase) AnalyzeSpaceUser(ctx context.Context, isPublic, isQueryAll bool, userId int64, timeDimension string) ([]*SpaceAnalyzeUserCondition, error) {
	var err error
	var spaceAnalyze []*SpaceAnalyzeUserCondition
	// 统计公共图库访问资源使用情况
	if isPublic { // 公共
		if err = a.AnalyzeCheckAuthSpace(ctx, 0); err != nil {
			return nil, err
		}
		spaceAnalyze, err = a.picture.SpaceUserAnalyze(ctx, false, true, userId, timeDimension)
	} else if isQueryAll { // 全部
		if err = a.AnalyzeCheckAuthSpace(ctx, 0); err != nil {
			return nil, err
		}
		spaceAnalyze, err = a.picture.SpaceUserAnalyze(ctx, true, false, userId, timeDimension)
	} else {
		if err = a.AnalyzeCheckAuthSpace(ctx, 0); err != nil {
			return nil, err
		}
		spaceAnalyze, err = a.picture.SpaceUserAnalyze(ctx, false, false, userId, timeDimension)
	}
	if err != nil {
		return nil, err
	}
	return spaceAnalyze, nil
}

// AnalyzeSpaceRank 分析空间排行
func (a *AnalyzeUseCase) AnalyzeSpaceRank(ctx context.Context, top int32) ([]*model.Space, error) {
	// 统计公共图库访问资源使用情况
	rank, err := a.picture.space.SpaceAnalyzeRank(ctx, top)
	if err != nil {
		return nil, err
	}
	return rank, nil
}

func (a *AnalyzeUseCase) AnalyzeCheckAuthSpace(ctx context.Context, spaceId int64) error {
	if err := a.space.CheckAuthSpaceAnalyse(ctx, spaceId); err != nil {
		return err
	}
	return nil
}
