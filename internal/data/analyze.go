package data

import (
	"dream_cloud_chart/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type analyzeRepo struct {
	data *Data
	log  *log.Helper
}

// NewAnalyzeRepo .
func NewAnalyzeRepo(data *Data, logger log.Logger) biz.AnalyzeRepo {
	return &analyzeRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}
