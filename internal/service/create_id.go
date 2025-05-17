package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"strconv"

	"github.com/go-kratos/kratos/v2/log"
)

type SnowflakeService struct {
	v1.UnimplementedSnowflakeServiceServer
	log  *log.Helper
	snow *biz.SnowflakeUseCase
}

func NewSnowflakeService(snow *biz.SnowflakeUseCase, logger log.Logger) *SnowflakeService {
	return &SnowflakeService{
		snow: snow,
		log:  log.NewHelper(log.With(logger, "module", "service/roles")),
	}
}

func (c *SnowflakeService) CreateId(ctx context.Context, req *v1.CreateIdRequest) (*v1.CreateIdResponse, error) {
	return &v1.CreateIdResponse{
		Id: strconv.FormatInt(c.snow.GenOnlyId(), 10),
	}, nil
}
