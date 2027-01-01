// Package app provides an FX module for the application.
package app

import (
	profileConnect "buf.build/gen/go/kevinmichaelchen/profileapis/connectrpc/go/v2/profile/v1beta1/profilev1beta1connect"
	"connectrpc.com/connect/v2"
	"go.uber.org/fx"

	modService "github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/profile/app/service"
	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/profile/service"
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
			profileConnect.RegisterProfileServiceHandler(server, svc)
		},
		Service: profileConnect.ProfileServiceName,
	}),
	modService.Module,
	otel.CreateModule(otel.ModuleOptions{
		ServiceName: "profile-svc",
	}),
	sql.Module,
)
