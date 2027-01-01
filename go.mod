module github.com/kevinmichaelchen/temporal-saga-grpc

go 1.27.5

require (
	buf.build/gen/go/kevinmichaelchen/licenseapis/connectrpc/go/v2 v2.2.0-20240114014934-c814bb63a0b5.1
	buf.build/gen/go/kevinmichaelchen/licenseapis/protocolbuffers/go v1.36.12-20240114014934-c814bb63a0b5.2
	buf.build/gen/go/kevinmichaelchen/orgapis/connectrpc/go/v2 v2.2.0-20240114014935-7a4a75e13959.1
	buf.build/gen/go/kevinmichaelchen/orgapis/protocolbuffers/go v1.36.12-20240114014935-7a4a75e13959.2
	buf.build/gen/go/kevinmichaelchen/profileapis/connectrpc/go/v2 v2.2.0-20240114014936-fe9fc00da5f7.1
	buf.build/gen/go/kevinmichaelchen/profileapis/protocolbuffers/go v1.36.12-20240114014936-fe9fc00da5f7.2
	buf.build/gen/go/kevinmichaelchen/temporalapis/connectrpc/go/v2 v2.2.0-20240113211018-c2d66c74813b.1
	buf.build/gen/go/kevinmichaelchen/temporalapis/protocolbuffers/go v1.36.12-20240113211018-c2d66c74813b.2
	charm.land/log/v2 v2.0.1
	connectrpc.com/connect/v2 v2.2.0
	connectrpc.com/grpchealth/v2 v2.1.0
	connectrpc.com/grpcreflect/v2 v2.0.0
	connectrpc.com/otelconnect v0.12.1
	connectrpc.com/validate v0.9.0
	connectrpc.com/vanguard v0.6.0
	github.com/aarondl/null/v8 v8.1.3
	github.com/aarondl/sqlboiler/v4 v4.19.7
	github.com/aarondl/strmangle v0.0.9
	github.com/friendsofgo/errors v0.9.2
	github.com/jackc/pgx/v5 v5.14.1
	github.com/rs/cors v1.11.1
	github.com/sethvargo/go-envconfig/v2 v2.0.0
	github.com/stretchr/testify v1.12.1
	go.opentelemetry.io/otel v1.48.0
	go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc v1.48.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.48.0
	go.opentelemetry.io/otel/sdk v1.48.0
	go.opentelemetry.io/otel/sdk/metric v1.48.0
	go.temporal.io/sdk v1.53.0
	go.temporal.io/sdk/contrib/opentelemetry v0.9.0
	go.uber.org/fx v1.24.0
	google.golang.org/protobuf v1.36.12
)

require (
	buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go v1.36.12-20261204210525-474a40234d2e.2 // indirect
	buf.build/go/protovalidate v1.4.1 // indirect
	cel.dev/cel-go v0.33.5 // indirect
	cel.dev/expr v0.27.0 // indirect
	charm.land/lipgloss/v2 v2.1.2 // indirect
	connectrpc.com/connect v1.21.1 // indirect
	dario.cat/mergo v1.1.0 // indirect
	github.com/Masterminds/goutils v1.1.1 // indirect
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/Masterminds/sprig/v3 v3.3.0 // indirect
	github.com/aarondl/inflect v0.0.2 // indirect
	github.com/aarondl/randomize v0.0.2 // indirect
	github.com/antlr4-go/antlr/v4 v4.13.1 // indirect
	github.com/cenkalti/backoff/v7 v7.1.5 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/charmbracelet/colorprofile v0.4.3 // indirect
	github.com/charmbracelet/ultraviolet v0.0.0-20261229074204-f495e02b24d4 // indirect
	github.com/charmbracelet/x/ansi v0.12.4 // indirect
	github.com/charmbracelet/x/term v0.2.2 // indirect
	github.com/charmbracelet/x/termios v0.1.1 // indirect
	github.com/charmbracelet/x/windows v0.2.2 // indirect
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/coder/websocket v1.8.17 // indirect
	github.com/facebookgo/clock v0.0.0-20150410010913-600d898af40a // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-logfmt/logfmt v0.6.1 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-viper/mapstructure/v2 v2.6.0 // indirect
	github.com/gofrs/uuid v4.4.0+incompatible // indirect
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/golang/mock v1.6.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/grpc-ecosystem/go-grpc-middleware/v2 v2.3.4 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.35.0 // indirect
	github.com/huandu/xstrings v1.8.1 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/lib/pq v1.12.3 // indirect
	github.com/lucasb-eyer/go-colorful v1.5.0 // indirect
	github.com/mattn/go-runewidth v0.0.34 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/muesli/cancelreader v0.2.2 // indirect
	github.com/nexus-rpc/nexus-proto-annotations v0.1.0 // indirect
	github.com/nexus-rpc/sdk-go v0.8.0 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/robfig/cron v1.2.0 // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/shopspring/decimal v1.6.0 // indirect
	github.com/spf13/afero v1.16.1 // indirect
	github.com/spf13/cast v1.11.0 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/spf13/viper v1.21.0 // indirect
	github.com/stretchr/objx v0.9.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	github.com/xo/terminfo v1.7.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.opentelemetry.io/proto/otlp v1.12.0 // indirect
	go.temporal.io/api v1.64.6 // indirect
	go.uber.org/dig v1.19.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.28.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/exp v0.0.0-20261221221335-b60be12c2001 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261221170044-6871568f69e5 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261221170044-6871568f69e5 // indirect
	google.golang.org/grpc v1.86.0 // indirect
)

tool (
	github.com/aarondl/sqlboiler/v4
	github.com/aarondl/sqlboiler/v4/drivers/sqlboiler-psql
)
