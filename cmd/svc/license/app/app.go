// Package app provides an FX module for the application.
package app

import (
	licenseConnect "buf.build/gen/go/kevinmichaelchen/licenseapis/connectrpc/go/v2/license/v1beta1/licensev1beta1connect"
	"connectrpc.com/connect/v2"
	"go.uber.org/fx"

	modService "github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/license/app/service"
	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/license/service"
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
			licenseConnect.RegisterLicenseServiceHandler(server, svc)
		},
		Service:          licenseConnect.LicenseServiceName,
		ValidateRequests: true,
	}),
	modService.Module,
	otel.CreateModule(otel.ModuleOptions{
		ServiceName: "license-svc",
	}),
	sql.Module,
)
