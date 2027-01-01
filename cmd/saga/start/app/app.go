// Package app provides an FX module for the application.
package app

import (
	temporalConnect "buf.build/gen/go/kevinmichaelchen/temporalapis/connectrpc/go/v2/temporal/v1beta1/temporalv1beta1connect"
	"connectrpc.com/connect/v2"
	"go.uber.org/fx"

	modService "github.com/kevinmichaelchen/temporal-saga-grpc/cmd/saga/start/app/service"
	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/saga/start/service"
	modConnect "github.com/kevinmichaelchen/temporal-saga-grpc/pkg/fxmod/connect"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/fxmod/logging"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/fxmod/otel"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/fxmod/temporal"
)

// Module - An FX module for the application.
var Module = fx.Options(
	logging.Module,
	temporal.Module,
	modConnect.CreateModule(&modConnect.ModuleOptions{
		RegisterService: func(server *connect.Server, svc *service.Service) {
			temporalConnect.RegisterTemporalServiceHandler(server, svc)
		},
		Service:          temporalConnect.TemporalServiceName,
		ValidateRequests: true,
	}),
	modService.Module,
	otel.CreateModule(otel.ModuleOptions{
		ServiceName: "temporal-starter",
	}),
)
