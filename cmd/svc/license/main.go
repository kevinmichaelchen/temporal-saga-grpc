// Package main provides the entrypoint for the License Service.
package main

import (
	"go.uber.org/fx"

	"github.com/kevinmichaelchen/temporal-saga-grpc/cmd/svc/license/app"
)

func main() {
	fx.New(app.Module).Run()
}
