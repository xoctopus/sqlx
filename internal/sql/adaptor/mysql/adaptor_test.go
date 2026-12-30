package mysql_test

import (
	"testing"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/hack"
	"github.com/xoctopus/sqlx/internal/sql/adaptor/mysql"
	"github.com/xoctopus/sqlx/pkg/frag"
)

func TestOpen_Hack(t *testing.T) {
	t.Run("FailedToAuth", func(t *testing.T) {
		err := hack.NewInvalidAdaptor(t, "mysql://user1:pass@localhost:13306/test")
		Expect(t, err, Failed())
		Expect(t, err, ErrorContains("xxxxx"))
		Expect(t, err, Not(ErrorContains(":pass@")))
		Expect(t, mysql.IsUnknownDatabaseError(err), BeFalse())

		ue := mysql.UnwrapError(err)
		Expect(t, any(ue), NotBeNil[any]())
	})
	t.Run("InvalidSchema", func(t *testing.T) {
		err := hack.NewInvalidAdaptor(t, "invalid://user1:pass@localhost:13306/test")
		Expect(t, err, ErrorContains("missing adaptor"))
	})
	t.Run("NeedCreateDatabase", func(t *testing.T) {
		err := hack.NewInvalidAdaptor(t, "mysql://root@localhost:13306/invalid.db")
		Expect(t, err, Failed())
		ue := mysql.UnwrapError(err)
		Expect(t, ue.Number, Equal(uint16(1064))) // caused by invalid database name
	})
	t.Run("Success", func(t *testing.T) {
		t.Run("NoOption", func(t *testing.T) {
			dsn := "mysql://root@localhost:13306/fresh"
			d := hack.NewAdaptor(t, dsn)

			dialect := d.Dialect()
			_, err := d.Exec(hack.Context(t), dialect.SwitchSchema("mysql"))
			Expect(t, err, Succeed())
			_, err = d.Exec(hack.Context(t), frag.Query("DROP DATABASE ?", frag.Lit("fresh")))
			Expect(t, err, Succeed())
		})
		t.Run("HasOptions", func(t *testing.T) {
			dsn := "mysql://root@localhost:13306/fresh2?interpolateParams=true"
			d := hack.NewAdaptor(t, dsn)

			dialect := d.Dialect()
			_, err := d.Exec(hack.Context(t), dialect.SwitchSchema("mysql"))
			Expect(t, err, Succeed())
			_, err = d.Exec(hack.Context(t), frag.Query("DROP DATABASE ?", frag.Lit("fresh2")))
			Expect(t, err, Succeed())
		})
	})
}

func TestParseDSN(t *testing.T) {
	t.Run("OmittedParams", func(t *testing.T) {
		got, err := mysql.ParseDSN("mysql://root@localhost:13306/test")
		Expect(t, err, Succeed())
		Expect(t, got, Equal("root@tcp(localhost:13306)/test?clientFoundRows=true&interpolateParams=true"))
	})

	t.Run("OverrideFalseMixedCase", func(t *testing.T) {
		got, err := mysql.ParseDSN("mysql://root@localhost:13306/test?ClientFoundRows=false&InterpolateParams=false&parseTime=true")
		Expect(t, err, Succeed())
		Expect(t, got, Equal("root@tcp(localhost:13306)/test?clientFoundRows=true&interpolateParams=true&parseTime=true"))
	})

	t.Run("NoDuplicateWhenTrue", func(t *testing.T) {
		got, err := mysql.ParseDSN("mysql://root@localhost:13306/test?clientFoundRows=true&interpolateParams=true")
		Expect(t, err, Succeed())
		Expect(t, got, Equal("root@tcp(localhost:13306)/test?clientFoundRows=true&interpolateParams=true"))
	})
}

func TestClientFoundRows_Hack(t *testing.T) {
	a := hack.NewAdaptor(t, "mysql://root@localhost:13306/test?clientFoundRows=false&interpolateParams=false")
	ctx := hack.Context(t)

	_, err := a.Exec(ctx, frag.Query("DROP TABLE IF EXISTS t_mysql_found_rows;"))
	Expect(t, err, Succeed())
	_, err = a.Exec(ctx, frag.Query("CREATE TABLE t_mysql_found_rows (f_id BIGINT PRIMARY KEY, f_name VARCHAR(64) NOT NULL);"))
	Expect(t, err, Succeed())
	t.Cleanup(func() {
		_, _ = a.Exec(ctx, frag.Query("DROP TABLE IF EXISTS t_mysql_found_rows;"))
	})

	_, err = a.Exec(ctx, frag.Query("INSERT INTO t_mysql_found_rows (f_id, f_name) VALUES (?, ?);", 1, "alice"))
	Expect(t, err, Succeed())

	res, err := a.Exec(ctx, frag.Query("UPDATE t_mysql_found_rows SET f_name = ? WHERE f_id = ?;", "alice", 1))
	Expect(t, err, Succeed())
	affected, err := res.RowsAffected()
	Expect(t, err, Succeed())
	Expect(t, affected, Equal(int64(1)))

	res, err = a.Exec(ctx, frag.Query("UPDATE t_mysql_found_rows SET f_name = ? WHERE f_id = ?;", "bob", 999))
	Expect(t, err, Succeed())
	affected, err = res.RowsAffected()
	Expect(t, err, Succeed())
	Expect(t, affected, Equal(int64(0)))
}
