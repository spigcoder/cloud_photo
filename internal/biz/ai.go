package biz

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"

	"github.com/go-kratos/kratos/v2/log"
)

type ImageOutPaintingCondition struct {
	ImageUrl   *v1.Input
	Parameters *v1.Parameters
}

type AiRepo interface {
	CreateOutPaintingTask(ctx context.Context, condition *v1.ImageOutPainting) (string, error)
	GetImageOutPaintingTask(ctx context.Context, id string) (*v1.ImageOutPaintingSuccessTaskResponse, error)
}

// AiUseCase AI use case.
type AiUseCase struct {
	repo AiRepo
	log  *log.Helper
}

func NewAiUseCase(repo AiRepo, logger log.Logger) *AiUseCase {
	return &AiUseCase{
		log:  log.NewHelper(logger),
		repo: repo,
	}
}

func (a *AiUseCase) CreateImageOutPaintingTask(ctx context.Context, condition *ImageOutPaintingCondition) (string, error) {
	return a.repo.CreateOutPaintingTask(ctx, &v1.ImageOutPainting{
		Model:      "",
		Parameters: condition.Parameters,
		Input: &v1.Input{
			ImageUrl: condition.ImageUrl.ImageUrl,
		},
	})
}
func (a *AiUseCase) GetImageOutPaintingTask(ctx context.Context, id string) (*v1.ImageOutPaintingSuccessTaskResponse, error) {
	return a.repo.GetImageOutPaintingTask(ctx, id)
}
