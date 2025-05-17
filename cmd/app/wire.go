//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/data"
	"dream_cloud_chart/internal/pkg/ai"
	"dream_cloud_chart/internal/pkg/oss"
	"dream_cloud_chart/internal/pkg/snowflake"
	"dream_cloud_chart/internal/server"
	"dream_cloud_chart/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// initApp init kratos application. please input wire in current terminal
func initApp(log.Logger, *conf.Ai, *conf.Server, *conf.Data, *conf.Auth, *conf.Casbin, *conf.Oss) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, oss.ProviderSet, ai.ProviderSet, snowflake.ProviderSet, newApp))
}
