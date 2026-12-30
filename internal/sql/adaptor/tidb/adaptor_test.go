package tidb_test

import (
	"context"
	"fmt"
	"testing"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/hack"
	"github.com/xoctopus/sqlx/internal/sql/adaptor"
	_ "github.com/xoctopus/sqlx/internal/sql/adaptor/mysql"
	"github.com/xoctopus/sqlx/internal/sql/adaptor/tidb"
	"github.com/xoctopus/sqlx/pkg/frag"
)

func TestOpen_InvalidScheme(t *testing.T) {
	_, err := adaptor.Open(context.Background(), "invalid://user1:pass@localhost:14000/test")
	Expect(t, err, ErrorContains("missing adaptor"))
	Expect(t, err, Not(ErrorContains("pass")))
}

func TestOpen_Hack(t *testing.T) {
	t.Run("FailedToAuth", func(t *testing.T) {
		err := hack.NewInvalidAdaptor(t, "tidb://user1:pass@localhost:14000/test")
		Expect(t, err, Failed())
		Expect(t, err, ErrorContains("xxxxx"))
		Expect(t, err, Not(ErrorContains(":pass@")))
		Expect(t, tidb.IsUnknownDatabaseError(err), BeFalse())

		ue := tidb.UnwrapError(err)
		Expect(t, any(ue), NotBeNil[any]())
	})
	t.Run("InvalidSchema", func(t *testing.T) {
		err := hack.NewInvalidAdaptor(t, "invalid://user1:pass@localhost:14000/test")
		Expect(t, err, ErrorContains("missing adaptor"))
	})
	t.Run("NeedCreateDatabase", func(t *testing.T) {
		err := hack.NewInvalidAdaptor(t, "tidb://root@localhost:14000/invalid.db")
		Expect(t, err, Failed())
		ue := tidb.UnwrapError(err)
		Expect(t, ue.Number, Equal(uint16(1064)))
	})
	t.Run("Success", func(t *testing.T) {
		t.Run("NoOption", func(t *testing.T) {
			dsn := "tidb://root@localhost:14000/fresh"
			d := hack.NewAdaptor(t, dsn)
			Expect(t, d.DriverName(), Equal("tidb"))
			Expect(t, d.Schema(), Equal("fresh"))

			dialect := d.Dialect()
			_, err := d.Exec(hack.Context(t), dialect.SwitchSchema("mysql"))
			Expect(t, err, Succeed())
			_, err = d.Exec(hack.Context(t), frag.Query("DROP DATABASE ?", frag.Lit("fresh")))
			Expect(t, err, Succeed())
		})
		t.Run("HasOptions", func(t *testing.T) {
			dsn := "tidb://root@localhost:14000/fresh2?interpolateParams=true"
			d := hack.NewAdaptor(t, dsn)
			Expect(t, d.DriverName(), Equal("tidb"))
			Expect(t, d.Schema(), Equal("fresh2"))

			dialect := d.Dialect()
			_, err := d.Exec(hack.Context(t), dialect.SwitchSchema("mysql"))
			Expect(t, err, Succeed())
			_, err = d.Exec(hack.Context(t), frag.Query("DROP DATABASE ?", frag.Lit("fresh2")))
			Expect(t, err, Succeed())
		})
	})
	t.Run("RejectMySQLServer", func(t *testing.T) {
		hack.Check(t)
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			_, _ = adaptor.Open(hack.Context(t), "tidb://root@localhost:13306/test")
		}()
		Expect(t, recovered, NotBeNil[any]())
		Expect(t, fmt.Sprint(recovered), ContainsSubString("non-TiDB server"))
	})
	t.Run("MySQLRejectsTiDBServer", func(t *testing.T) {
		hack.Check(t)
		var recovered any
		func() {
			defer func() { recovered = recover() }()
			_, _ = adaptor.Open(hack.Context(t), "mysql://root@localhost:14000/test")
		}()
		Expect(t, recovered, NotBeNil[any]())
		Expect(t, fmt.Sprint(recovered), ContainsSubString("TiDB server"))
	})
}

func TestClientFoundRows_Hack(t *testing.T) {
	a := hack.NewAdaptor(t, "tidb://root@localhost:14000/test?clientFoundRows=false&interpolateParams=false")
	ctx := hack.Context(t)

	_, err := a.Exec(ctx, frag.Query("DROP TABLE IF EXISTS t_tidb_found_rows;"))
	Expect(t, err, Succeed())
	_, err = a.Exec(ctx, frag.Query("CREATE TABLE t_tidb_found_rows (f_id BIGINT PRIMARY KEY, f_name VARCHAR(64) NOT NULL);"))
	Expect(t, err, Succeed())
	t.Cleanup(func() {
		_, _ = a.Exec(ctx, frag.Query("DROP TABLE IF EXISTS t_tidb_found_rows;"))
	})

	_, err = a.Exec(ctx, frag.Query("INSERT INTO t_tidb_found_rows (f_id, f_name) VALUES (?, ?);", 1, "alice"))
	Expect(t, err, Succeed())

	res, err := a.Exec(ctx, frag.Query("UPDATE t_tidb_found_rows SET f_name = ? WHERE f_id = ?;", "alice", 1))
	Expect(t, err, Succeed())
	affected, err := res.RowsAffected()
	Expect(t, err, Succeed())
	Expect(t, affected, Equal(int64(1)))

	res, err = a.Exec(ctx, frag.Query("UPDATE t_tidb_found_rows SET f_name = ? WHERE f_id = ?;", "bob", 999))
	Expect(t, err, Succeed())
	affected, err = res.RowsAffected()
	Expect(t, err, Succeed())
	Expect(t, affected, Equal(int64(0)))
}
