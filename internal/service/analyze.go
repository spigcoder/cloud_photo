package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/pkg"
	"strconv"

	"github.com/bufbuild/protovalidate-go"

	"github.com/go-kratos/kratos/v2/log"
)

type AnalyzeService struct {
	v1.UnimplementedAnalyzeServiceServer
	log *log.Helper
	api *biz.AnalyzeUseCase
}

func NewAnalyzeService(apis *biz.AnalyzeUseCase, logger log.Logger) *AnalyzeService {
	return &AnalyzeService{
		api: apis,
		log: log.NewHelper(log.With(logger, "module", "service/roles")),
	}
}
func (a *AnalyzeService) AnalyzeSpaceUsage(ctx context.Context, req *v1.AnalyzeSpaceUsageRequest) (*v1.AnalyzeSpaceUsageResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	var resp *v1.AnalyzeSpaceUsageResponse
	var err error
	if req.Request.QueryAll || req.Request.QueryPublic {
		resp, err = a.api.AnalyzeSpaceUsage(ctx, req.Request.QueryPublic)
	} else {
		atoi, _ := strconv.Atoi(req.Request.SpaceId)
		resp, err = a.api.AnalyzeUsageBySpaceId(ctx, int64(atoi))
	}
	if err != nil {
		return nil, err
	}
	return resp, nil
}
func (a *AnalyzeService) AnalyzeSpaceCategory(ctx context.Context, req *v1.AnalyzeSpaceCategoryRequest) (*v1.AnalyzeSpaceCategoryResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}

	atoi, _ := strconv.Atoi(req.Request.SpaceId)
	resp, err := a.api.AnalyzeSpaceCategory(ctx, req.Request.QueryPublic, req.Request.QueryAll, int64(atoi))
	if err != nil {
		return nil, err
	}
	var data []*v1.AnalyzeSpaceCategory
	for _, v := range resp {
		data = append(data, &v1.AnalyzeSpaceCategory{
			Category:  v.Category,
			Count:     v.Count,
			TotalSize: v.TotalSize,
		})
	}
	return &v1.AnalyzeSpaceCategoryResponse{Data: data}, nil
}
func (a *AnalyzeService) AnalyzeSpaceTags(ctx context.Context, req *v1.AnalyzeSpaceTagsRequest) (*v1.AnalyzeSpaceTagsResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.Request.SpaceId)
	resp, err := a.api.AnalyzeSpaceTags(ctx, req.Request.QueryPublic, req.Request.QueryAll, int64(atoi))
	if err != nil {
		return nil, err
	}
	var data []*v1.AnalyzeSpaceTags
	for _, v := range resp {
		data = append(data, &v1.AnalyzeSpaceTags{
			Count: v.Count,
			Tags:  v.Tags,
		})
	}
	return &v1.AnalyzeSpaceTagsResponse{Data: data}, nil
}

func (a *AnalyzeService) AnalyzeSpaceAnalyzeSize(ctx context.Context, req *v1.AnalyzeSpaceAnalyzeSizeRequest) (*v1.AnalyzeSpaceAnalyzeSizeResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.Request.SpaceId)
	resp, err := a.api.AnalyzeSpacePictureSize(ctx, req.Request.QueryPublic, req.Request.QueryAll, int64(atoi))
	if err != nil {
		return nil, err
	}
	var data []*v1.AnalyzeSpaceSize
	for _, v := range resp {
		data = append(data, &v1.AnalyzeSpaceSize{
			Count:     v.Count,
			SizeRange: v.SizeRange,
		})
	}
	return &v1.AnalyzeSpaceAnalyzeSizeResponse{Data: data}, nil
}

func (a *AnalyzeService) AnalyzeSpaceAnalyzeUser(ctx context.Context, req *v1.AnalyzeSpaceAnalyzeUserRequest) (*v1.AnalyzeSpaceAnalyzeUserResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	atoi, _ := strconv.Atoi(req.UserId)
	resp, err := a.api.AnalyzeSpaceUser(ctx, req.Request.QueryPublic, req.Request.QueryAll, int64(atoi), req.TimeDimension)
	if err != nil {
		return nil, err
	}
	var data []*v1.AnalyzeSpaceUser
	for _, v := range resp {
		data = append(data, &v1.AnalyzeSpaceUser{
			Count:  v.Count,
			Period: v.Period,
		})
	}
	return &v1.AnalyzeSpaceAnalyzeUserResponse{Data: data}, nil
}
func (a *AnalyzeService) AnalyzeSpaceRankAnalyze(ctx context.Context, req *v1.AnalyzeSpaceRankAnalyzeRequest) (*v1.AnalyzeSpaceRankAnalyzeResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	resp, err := a.api.AnalyzeSpaceRank(ctx, req.Top)
	if err != nil {
		return nil, err
	}
	var data []*v1.AnalyzeSpaceRank
	for _, v := range resp {
		data = append(data, &v1.AnalyzeSpaceRank{
			Id:        strconv.FormatInt(v.ID, 10),
			SpaceName: v.SpaceName,
			UserId:    strconv.FormatInt(v.UserID, 10),
			TotalSize: v.TotalSize,
		})
	}
	return &v1.AnalyzeSpaceRankAnalyzeResponse{Data: data}, nil
}
