package biz

import (
	"context"

	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewSysRoleUseCase,
	NewCaptchaUseCase,
	NewSysUserUseCase,
	NewAuthUseCase,
	NewCasbinRuleUseCase,
	NewSnowflakeUseCase,
	NewOssUseCase,
	NewPictureUseCase,
	NewApisUseCase,
	NewSpaceUseCase,
	NewApiUseCase,
	NewAiUseCase,
	NewAnalyzeUseCase,
	NewSpaceUserUseCase,
)

type Transaction interface {
	Transaction(context.Context, func(ctx context.Context) error) error
}
