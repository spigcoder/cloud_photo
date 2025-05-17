package oss

import (
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// ProviderSet is server providers.
var ProviderSet = wire.NewSet(NewOssRepo)

func NewOssRepo(c *conf.Oss, logger log.Logger, snow *biz.SnowflakeUseCase) biz.OssRepo {
	logs := log.NewHelper(log.With(logger, "module", "app/admin/internal/pkg/oss"))
	var err error
	var repo biz.OssRepo
	repo, err = newTencentClient(logs, c, snow)
	//根据情况使用不同厂家的oss但是我们只用腾讯云
	//switch c.Use {
	//case conf.OssUseMode_aliyun:
	//	repo, err = newAliyunClient(logs, c.Aliyun)
	//case conf.OssUseMode_local:
	//	repo, err = newLocalClient(logs, c.Local)
	//default:
	//	err = errors.New("invalid oss use mod")
	//}
	if err != nil {
		panic(err)
	}
	return repo
}
