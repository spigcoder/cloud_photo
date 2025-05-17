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

type ApisService struct {
	v1.UnimplementedApisServiceServer
	log *log.Helper
	api *biz.ApisUseCase
}

func NewApisService(apis *biz.ApisUseCase, logger log.Logger) *ApisService {
	return &ApisService{
		api: apis,
		log: log.NewHelper(log.With(logger, "module", "service/roles")),
	}
}

func (as *ApisService) RefreshApis(ctx context.Context, req *v1.RefreshApisRequest) (*v1.RefreshApisResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}

	err := as.api.RefreshApis(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.RefreshApisResponse{}, nil
}
func (as *ApisService) ListApis(ctx context.Context, req *v1.ListApisRequest) (*v1.ListApisResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	page, count, err := as.api.ListPage(ctx, req)
	if err != nil {
		return nil, err
	}
	replayData := make([]*v1.ApisData, len(page))
	for i, v := range page {
		replayData[i] = &v1.ApisData{
			Id:          strconv.FormatInt(v.ID, 10),
			Path:        v.Path,
			Method:      v.Method,
			Description: v.Description,
			ApiGroup:    v.APIGroup,
			CreatedAt:   v.CreatedAt.String(),
			UpdatedAt:   v.UpdatedAt.String(),
		}
	}
	return &v1.ListApisResponse{
		Total:   count,
		Records: replayData,
	}, nil
}
func (as *ApisService) ApisGroups(ctx context.Context, req *v1.ApisGroupsRequest) (*v1.ApisGroupsResponse, error) {
	if err := protovalidate.Validate(req); err != nil {
		return nil, pkg.ErrorValidateConvertKratos(err)
	}
	groups, err := as.api.ListGroup(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.ApisGroupsResponse{ApiGroup: groups}, nil
}
