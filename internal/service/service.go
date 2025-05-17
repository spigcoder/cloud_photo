package service

import (
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewPictureService,
	NewCaptchaService,
	NewSysUserService,
	NewFileUploadService,
	NewRolesService,
	NewSnowflakeService,
	NewApisService,
	NewSpaceService,
	NewAnalyzeService,
	NewSpaceUserService,
	NewWebSocketService,
)
