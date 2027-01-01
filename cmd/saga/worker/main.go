// Package main provides the entrypoint for the Temporal worker.
package main

import (
	"go.uber.org/fx"

	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/saga/worker/app"
)

func main() {
	fx.New(app.Module).Run()
}
