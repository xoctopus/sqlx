package tidb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"net/url"
	"strings"

	"github.com/go-sql-driver/mysql"
	"github.com/xoctopus/x/codex"
	"github.com/xoctopus/x/misc/must"

	"github.com/xoctopus/sqlx/internal/sql/adaptor"
	"github.com/xoctopus/sqlx/internal/sql/loggingdriver"
	"github.com/xoctopus/sqlx/pkg/builder"
	sqlerr "github.com/xoctopus/sqlx/pkg/errors"
	"github.com/xoctopus/sqlx/pkg/frag"
)

func init() {
	adaptor.Register(&ticli{})
}

type ticli struct {
	dialect
	adaptor.DB

	schema string
	dsn    *url.URL
}

// NewDialect returns a TiDB adaptor.Dialect without opening a connection.
func NewDialect() adaptor.Dialect {
	return dialect{}
}

func (d *ticli) Dialect() adaptor.Dialect {
	return d.dialect
}

func (d *ticli) DriverName() string {
	return "tidb"
}

func (d *ticli) Schema() string {
	return d.schema
}

func (d *ticli) Connector(dsn *url.URL) driver.DriverContext {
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

// Open returns tidb adaptor.Adaptor.
// dsn: tidb://[user[:password]@][addr]/database[?param1=value1&paramN=valueN]
func (d *ticli) Open(ctx context.Context, dsn *url.URL) (adaptor.Adaptor, error) {
	must.BeTrueF(
		dsn.Scheme == d.DriverName(),
		"invalid dsn schema, expect %s but got '%s'", d.DriverName(), dsn,
	)
	database := adaptor.DatabaseNameFromDSN(dsn)

	conn, err := d.Connector(dsn).OpenConnector(dsn.String())
	if err != nil {
		return nil, err
	}

	db := sql.OpenDB(conn)

	if err = db.PingContext(ctx); err != nil {
		defer func() {
			println("closing: " + dsn.String())
			_ = db.Close()
		}()
		if d.IsUnknownDatabaseError(err) {
			if err = d.CreateDatabase(ctx, *dsn, database); err != nil {
				return nil, err
			}
			return d.Open(ctx, dsn)
		}
		return nil, err
	}

	var version string
	if err = db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil {
		_ = db.Close()
		return nil, err
	}
	if !strings.Contains(strings.ToLower(version), "tidb") {
		_ = db.Close()
		must.BeTrueF(
			false,
			"non-TiDB server (%s) is not supported by tidb adaptor; use mysql adaptor instead",
			version,
		)
	}

	return &ticli{
		DB: adaptor.Wrap(db, func(err error) error {
			if d.IsConflictError(err) {
				return codex.Errorf(sqlerr.CONFLICT, "%v", err)
			}
			return err
		}),
		schema: database,
		dsn:    dsn,
	}, nil
}

func (d *ticli) Catalog(ctx context.Context) (builder.Catalog, error) {
	return ScanCatalog(ctx, d, d.schema)
}

func (d *ticli) CreateDatabase(ctx context.Context, dsn url.URL, database string) error {
	dsn.Path = "/mysql"

	a, err := d.Open(ctx, &dsn)
	if err != nil {
		return err
	}
	defer func() {
		println("closing: " + dsn.String())
		_ = a.Close()
	}()

	_, err = a.Exec(ctx, frag.Query("CREATE DATABASE ?", frag.Lit(database)))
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
