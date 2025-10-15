//go:build wireinject
// +build wireinject

// go:build wireinject
package main

import (
	"context"
	"nova/internal"
	"nova/internal/biz"
	"nova/internal/biz/manager"
	"nova/internal/biz/oci"
	"nova/internal/data"
	"nova/internal/rpc"
	"nova/internal/service"

	"github.com/google/wire"
)

// todo fy wire.Build 只能注入app, svc, biz repo, logger, config
func initExecutor(configPath string, ctx context.Context) (Runner, func(), error) {
	panic(wire.Build(
		internal.ProviderSet,
		biz.ProviderSet,
		data.ProviderSet,
		rpc.ProviderSet,
		service.ProviderSet,
		manager.ProviderSet,
		oci.ProviderSet,
		newExecutor,
	))
}
