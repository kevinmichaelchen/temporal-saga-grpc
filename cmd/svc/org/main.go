// Package main provides the entrypoint for the Org Service.
package main

import (
	"go.uber.org/fx"

	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/org/app"
)

func main() {
	fx.New(app.Module).Run()
}
