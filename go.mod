module github.com/xoctopus/sqlx

go 1.27.3

tool (
	github.com/xoctopus/sqlx/internal/cmd/gen
	github.com/xoctopus/sqlx/internal/cmd/skill-install
)

// drivers
require (
	github.com/DATA-DOG/go-sqlmock v1.5.2
	// driver:mysql
	github.com/go-sql-driver/mysql v1.10.1
	// driver:postgres
	github.com/jackc/pgx/v5 v5.11.0
	// datatype:ULID
	github.com/oklog/ulid/v2 v2.1.2
	// datatype:decimal
	github.com/shopspring/decimal v1.4.0
	// +skill:genx
	github.com/xoctopus/genx v0.3.9
	github.com/xoctopus/pkgx v0.4.4
	github.com/xoctopus/typx v0.4.7
	// +skill:logx
	// +skill:testx
	github.com/xoctopus/x v0.6.2
	// driver:sqlite
	modernc.org/sqlite v1.60.1
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.28.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/mod v0.41.0 // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	golang.org/x/tools v0.51.0 // indirect
	modernc.org/libc v1.77.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)
