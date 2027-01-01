// Package main provides the entrypoint for the Profile Service.
package main

import (
	"go.uber.org/fx"

	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/profile/app"
)

func main() {
	fx.New(app.Module).Run()
}
