// Package connect provides a function to build an FX module for Connect Go
// APIs.
package connect

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/connect/v2/connectproto"
	"connectrpc.com/grpchealth/v2"
	"connectrpc.com/grpcreflect/v2"
	"connectrpc.com/validate"
	"connectrpc.com/vanguard"
	"github.com/sethvargo/go-envconfig/v2"
	"go.uber.org/fx"

	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/cors"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/fxmod/connect/interceptor"
	"github.com/kevinmichaelchen/temporal-saga-grpc/pkg/telemetry"
)

// CreateModule - The primary function for building an FX module for Connect Go
// APIs.
func CreateModule(opts *ModuleOptions) fx.Option {
	return fx.Module("connect",
		fx.Options(interceptor.Module),
		fx.Provide(
			func() *ModuleOptions {
				return opts
			},
			NewConfig,
			NewServeMux,
			NewServer,
		),
		fx.Invoke(
			// Services have to be registered on the server before it gets
			// mounted.
			opts.RegisterService,
			MountServer,
			MountHealthAndReflection,
		),
	)
}

// ModuleOptions - Information that the consumer of this FX module should
// "provide" (in the FX sense).
type ModuleOptions struct {
	// RegisterService - A function that registers the Connect Go service
	// implementation on a *connect.Server. Both of them get injected by FX.
	RegisterService any
	// Service - Fully-qualified protobuf service names.
	// (For example, "acme.user.v1.UserService"). Generated Connect service
	// files have this declared as a constant.
	Service string
	// ValidateRequests - Whether requests that violate the protovalidate rules
	// in our protobufs are rejected with an "invalid argument" error.
	ValidateRequests bool
}

// NewServer - Creates a transport-agnostic server for our Connect Go APIs.
func NewServer(
	opts *ModuleOptions,
	interceptors []connect.ServerInterceptor,
) *connect.Server {
	if opts.ValidateRequests {
		interceptors = append(interceptors, validate.NewServerInterceptor())
	}

	return connect.NewServer(interceptors...)
}

// Config - Contains env vars for our Connect Go server.
type Config struct {
	ConnectConfig *NestedConfig `env:",prefix=GRPC_CONNECT_"`
}

// NestedConfig - Contains env vars for our Connect Go server.
type NestedConfig struct {
	Port int `env:"PORT,required"`
}

// NewConfig - Reads configs from the environment.
func NewConfig() (Config, error) {
	var cfg Config

	err := envconfig.Process(context.Background(), &cfg)
	if err != nil {
		return cfg, fmt.Errorf("unable to read environment variables: %w", err)
	}

	return cfg, nil
}

// NewServeMux - Creates a new HTTP request multiplexer for our Connect Go APIs.
func NewServeMux(lifecycle fx.Lifecycle, cfg Config) *http.ServeMux {
	mux := http.NewServeMux()
	address := fmt.Sprintf("127.0.0.1:%d", cfg.ConnectConfig.Port)

	// gRPC needs HTTP/2, so serve that without TLS (h2c) alongside HTTP/1.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	srv := &http.Server{
		Addr:      address,
		Handler:   cors.NewCORS().Handler(mux),
		Protocols: protocols,
		// The maximum duration for reading the entire request, including the
		// body.
		ReadTimeout: 1 * time.Second,
		// The maximum duration before timing out writes of the response.
		WriteTimeout: 1 * time.Second,
		// The maximum amount of time to wait for the next request when
		// keep-alive is enabled.
		IdleTimeout: 30 * time.Second,
		// The amount of time allowed to read request headers.
		ReadHeaderTimeout: 2 * time.Second,
	}

	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			var listenConfig net.ListenConfig

			// Listen synchronously, so that the app fails to start if the port is
			// already in use.
			listener, err := listenConfig.Listen(ctx, "tcp", address)
			if err != nil {
				return fmt.Errorf("unable to listen on %s: %w", address, err)
			}

			go func() {
				serveErr := srv.Serve(listener)
				if !errors.Is(serveErr, http.ErrServerClosed) {
					slog.Error("connect-go Serve failed", "err", serveErr)
				}
			}()

			slog.Info("Listening for connect-go", "address", address)

			return nil
		},
		OnStop: func(ctx context.Context) error {
			err := srv.Shutdown(ctx)
			if err != nil {
				return fmt.Errorf("unable to shut down HTTP server: %w", err)
			}

			return nil
		},
	})

	return mux
}

// MountServer - Mounts the server's RPCs, along with their REST equivalents.
func MountServer(mux *http.ServeMux, server *connect.Server) error {
	// The Connect, gRPC, and gRPC-Web protocols
	connecthttp.Mount(mux, server)

	// REST, for all RPCs with a google.api.http annotation. Vanguard installs a
	// catch-all route, so give it a mux of its own that we can wrap.
	restMux := http.NewServeMux()

	err := vanguard.Mount(restMux, server, vanguard.WithCodec(newRESTCodec))
	if err != nil {
		return fmt.Errorf("unable to mount REST routes: %w", err)
	}

	// Our worker talks to the services with Connect, so identifiers that come in
	// over REST (which includes GraphQL) can only be from a client.
	mux.Handle("/", TraceHandler(telemetry.DropIdentifiers(restMux)))

	return nil
}

// newRESTCodec - Creates a JSON codec that omits unpopulated fields, so that REST
// responses look the same as those of the Connect protocol.
func newRESTCodec(resolver connectproto.TypeResolver) vanguard.RESTCodec {
	codec := vanguard.NewJSONCodec(resolver)
	codec.MarshalOptions.EmitUnpopulated = false

	return codec
}

// MountHealthAndReflection - Mounts the gRPC health and reflection services.
// They get a server of their own, so that they aren't subject to the
// interceptors (e.g., tracing) of our actual APIs.
func MountHealthAndReflection(
	opts *ModuleOptions,
	mux *http.ServeMux,
) {
	server := connect.NewServer()

	grpchealth.Register(server, grpchealth.NewStaticChecker(opts.Service))

	// This serves both the v1 and v1alpha versions of the reflection API, since
	// many tools still expect the older one.
	grpcreflect.Register(server, grpcreflect.WithNamer(
		grpcreflect.NamerFunc(func() []string {
			return []string{opts.Service}
		}),
	))

	connecthttp.Mount(mux, server)
}
