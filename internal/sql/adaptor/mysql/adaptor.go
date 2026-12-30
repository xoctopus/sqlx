package mysql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"net/url"
	"slices"
	"strings"

	"github.com/go-sql-driver/mysql"
	"github.com/xoctopus/x/codex"
	"github.com/xoctopus/x/misc/must"

	"github.com/xoctopus/sqlx/internal/sql/adaptor"
	"github.com/xoctopus/sqlx/internal/sql/loggingdriver"
	"github.com/xoctopus/sqlx/pkg/builder"
	sqlerr "github.com/xoctopus/sqlx/pkg/errors"
)

// TiDBCompatible controls whether the mysql adaptor accepts TiDB connections
// and registers "tidb" as a DSN scheme alias.
// Disabled now that a dedicated tidb adaptor exists so that connecting to a
// TiDB server (even via mysql://) panics fast on Open.
const TiDBCompatible = false

func init() {
	var aliases []string
	if TiDBCompatible {
		aliases = []string{"tidb"}
	}
	adaptor.Register(&mycli{aliases: aliases}, aliases...)
}

type mycli struct {
	dialect
	adaptor.DB

	aliases []string
	schema  string
	dsn     *url.URL
}

func (d *mycli) Dialect() adaptor.Dialect {
	return d.dialect
}

func (d *mycli) DriverName() string {
	return "mysql"
}

func (d *mycli) Schema() string {
	return d.schema
}

func (d *mycli) Connector(dsn *url.URL) driver.DriverContext {
	options := []loggingdriver.DriverOptionApplier{
		loggingdriver.WithDsnParser(ParseDSN),
		loggingdriver.WithErrorLeveler(ErrorLevel),
	}

	if v := dsn.Query().Get("interpolateParams"); len(v) == 0 || v == "false" {
		options = append(
			options,
			loggingdriver.WithInterpolator(loggingdriver.DefaultInterpolate),
		)
	}
	name := d.DriverName()
	if dsn != nil && dsn.Scheme != "" {
		name = dsn.Scheme
	}
	return loggingdriver.Wrap(mysql.MySQLDriver{}, name, options...)
}

// Open returns mysql adaptor.Adaptor
// dsn: mysql://[user[:password]@][addr]/database[?param1=value1&paramN=valueN]
func (d *mycli) Open(ctx context.Context, dsn *url.URL) (adaptor.Adaptor, error) {
	return d.open(ctx, dsn, true)
}

func (d *mycli) open(ctx context.Context, dsn *url.URL, allowCreate bool) (adaptor.Adaptor, error) {
	scheme := dsn.Scheme
	names := append(d.aliases, d.DriverName())
	must.BeTrueF(
		slices.Contains(names, scheme),
		"invalid dsn schema, expect %v but got '%s'", names, dsn.Redacted(),
	)
	database := adaptor.DatabaseNameFromDSN(dsn)

	conn, err := d.Connector(dsn).OpenConnector(dsn.String())
	if err != nil {
		return nil, err
	}

	db := sql.OpenDB(conn)

	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		if allowCreate && database != "" && d.IsUnknownDatabaseError(err) {
			if err = d.CreateDatabase(ctx, *dsn, database); err != nil {
				return nil, err
			}
			return d.open(ctx, dsn, false)
		}
		return nil, err
	}

	if !TiDBCompatible {
		var version string
		if err = db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil {
			_ = db.Close()
			return nil, err
		}
		if strings.Contains(strings.ToLower(version), "tidb") {
			_ = db.Close()
			must.BeTrueF(
				false,
				"TiDB server (%s) is not supported by mysql adaptor; use tidb adaptor instead",
				version,
			)
		}
	}

	return &mycli{
		DB: adaptor.Wrap(db, func(err error) error {
			if d.IsConflictError(err) {
				return codex.Wrap(sqlerr.CONFLICT, err)
			}
			return err
		}),
		schema:  database,
		dsn:     dsn,
		aliases: d.aliases,
	}, nil
}

func (d *mycli) Catalog(ctx context.Context) (builder.Catalog, error) {
	return ScanCatalog(ctx, d, d.schema)
}

func (d *mycli) CreateDatabase(ctx context.Context, dsn url.URL, database string) error {
	dsn.Path = "/"

	a, err := d.open(ctx, &dsn, false)
	if err != nil {
		return err
	}
	defer func() { _ = a.Close() }()

	_, err = a.Exec(ctx, d.CreateSchema(database))
	return err
}

func ParseDSN(dsn string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", err
	}

	pass, _ := u.User.Password()
	conf := mysql.NewConfig()
	conf.User = u.User.Username()
	conf.Passwd = pass
	conf.Net = "tcp"
	conf.Addr = u.Host
	conf.DBName = strings.TrimPrefix(u.Path, "/")
	conf.Params = make(map[string]string)
	for k, vs := range u.Query() {
		conf.Params[k] = vs[0]
	}
	return conf.FormatDSN(), nil
}
