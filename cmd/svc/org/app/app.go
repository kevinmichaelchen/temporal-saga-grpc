// Package app provides an FX module for the application.
package app

import (
	orgConnect "buf.build/gen/go/kevinmichaelchen/orgapis/connectrpc/go/v2/org/v1beta1/orgv1beta1connect"
	"connectrpc.com/connect/v2"
	"go.uber.org/fx"

	modService "github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/org/app/service"
	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/org/service"
	modConnect "github.com/kevinmichaelchen/temporal-saga-grpc/pkg/fxmod/connect"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/fxmod/logging"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/fxmod/otel"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/fxmod/sql"
)

// Module - An FX module for the application.
var Module = fx.Options(
	logging.Module,
	modConnect.CreateModule(&modConnect.ModuleOptions{
		RegisterService: func(server *connect.Server, svc *service.Service) {
			orgConnect.RegisterOrgServiceHandler(server, svc)
		},
		Service: orgConnect.OrgServiceName,
	}),
	modService.Module,
	otel.CreateModule(otel.ModuleOptions{
		ServiceName: "org-svc",
	}),
	sql.Module,
)
