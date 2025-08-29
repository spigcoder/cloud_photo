package biz

import "github.com/go-kratos/kratos/v2/log"

type SnowflakeRepo interface {
	// GenerateOnlyId 生成唯一id
	GenerateOnlyId() int64
}

// 就是个用来生成雪花io的
type SnowflakeUseCase struct {
	repo SnowflakeRepo
	log  *log.Helper
}

func NewSnowflakeUseCase(repo SnowflakeRepo, logger log.Logger) *SnowflakeUseCase {
	return &SnowflakeUseCase{repo: repo, log: log.NewHelper(logger)}
}

func (s *SnowflakeUseCase) GenOnlyId() int64 {
	return s.repo.GenerateOnlyId()
}
