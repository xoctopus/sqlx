package tidb_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/shopspring/decimal"
	"github.com/xoctopus/typx/pkg/typx"
	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/hack"
	"github.com/xoctopus/sqlx/internal/def"
	"github.com/xoctopus/sqlx/internal/diff"
	"github.com/xoctopus/sqlx/internal/sql/adaptor"
	"github.com/xoctopus/sqlx/internal/sql/adaptor/tidb"
	"github.com/xoctopus/sqlx/internal/sql/loggingdriver"
	"github.com/xoctopus/sqlx/pkg/builder"
	sqlerr "github.com/xoctopus/sqlx/pkg/errors"
	"github.com/xoctopus/sqlx/pkg/frag"
	. "github.com/xoctopus/sqlx/pkg/frag/testutil"
	"github.com/xoctopus/sqlx/pkg/helper"
	"github.com/xoctopus/sqlx/pkg/types"
	"github.com/xoctopus/sqlx/pkg/types/sqltime"
	"github.com/xoctopus/sqlx/testdata"
)

func TestDialect(t *testing.T) {
	d := tidb.NewDialect()

	Expect(t, d.CreateSchema("any"), BeFragment("CREATE DATABASE IF NOT EXISTS any;"))
	Expect(t, d.SwitchSchema("any"), BeFragment("USE any;"))
	Expect(t, d.DropTable(builder.T("t_table")), BeFragment("DROP TABLE IF EXISTS t_table;"))
	Expect(t, d.TruncateTable(builder.T("t_table")), BeFragment("TRUNCATE TABLE t_table;"))

	cIDDef := def.ParseColDef(typx.NewRType(reflect.TypeFor[types.ID]()), `db:",autoincr"`)
	cIDDef.Comment = "PK ID"

	tab := builder.T("demo")
	tab.(builder.ColsManager).AddCol(
		builder.C("f_id", builder.WithColDef(cIDDef)),
		builder.C("f_name", builder.WithColDefOf("", `db:",width=255,default=''"`)),
		builder.C("f_org_id", builder.WithColDefOf(types.ID(0), `db:",default=0"`)),
		builder.C("f_bool", builder.WithColDefOf(new(bool), "")),
		builder.C("f_tinyint", builder.WithColDefOf(int8(0), "")),
		builder.C("f_tinyint_unsigned", builder.WithColDefOf(uint8(0), "")),
		builder.C("f_smallint", builder.WithColDefOf(int16(0), "")),
		builder.C("f_smallint_unsigned", builder.WithColDefOf(uint16(0), "")),
		builder.C("f_int", builder.WithColDefOf(int(0), "")),
		builder.C("f_int_unsigned", builder.WithColDefOf(uint32(0), "")),
		builder.C("f_bigint", builder.WithColDefOf(int64(0), "")),
		builder.C("f_bigint_unsigned", builder.WithColDefOf(uint64(0), "")),
		builder.C("f_time", builder.WithColDefOf(time.Time{}, "")),
		builder.C("f_desc", builder.WithColDefOf("", `db:",default=('')"`)),
		builder.C("f_float", builder.WithColDefOf(float32(0), "")),
		builder.C("f_double", builder.WithColDefOf(float64(0), "")),
		builder.C("f_created_at", builder.WithColDefOf(sqltime.Datetime{}, `db:",precision=3,default=CURRENT_TIMESTAMP(3)"`)),
		builder.C("f_updated_at", builder.WithColDefOf(sqltime.Datetime{}, `db:",precision=3,default=CURRENT_TIMESTAMP(3),onupdate=CURRENT_TIMESTAMP(3)"`)),
		builder.C("f_deleted_at", builder.WithColDefOf(sqltime.Datetime{}, `db:",precision=3,default='0001-01-01 00:00:00'"`)),
		builder.C("f_deprecated", builder.WithColDefOf("", `db:",deprecated"`)),
	)
	tab.(builder.KeysManager).AddKey(
		builder.PK(builder.ColsOf(tab.C("f_id"))),
		builder.UK("ui_name", builder.ColsOf(tab.C("f_name"), tab.C("f_deleted_at"))),
		builder.K("i_org_id", builder.ColsOf(tab.C("f_org_id")), builder.WithKeyMethod("BTREE")),
	)

	t.Run("CreateTable", func(t *testing.T) {
		q, args := frag.Collect(context.Background(), frag.Compose("\n", d.CreateTableIfNotExists(tab)...))
		named := make([]driver.NamedValue, len(args))
		for i, arg := range args {
			named[i].Value = arg
		}

		q, _ = loggingdriver.DefaultInterpolate(q, named)
		Expect(t, q, Equal(`CREATE TABLE IF NOT EXISTS demo (
    f_id BIGINT NOT NULL AUTO_INCREMENT,
    f_name VARCHAR(255) NOT NULL DEFAULT '',
    f_org_id BIGINT NOT NULL DEFAULT 0,
    f_bool TINYINT NOT NULL,
    f_tinyint TINYINT NOT NULL,
    f_tinyint_unsigned TINYINT UNSIGNED NOT NULL,
    f_smallint SMALLINT NOT NULL,
    f_smallint_unsigned SMALLINT UNSIGNED NOT NULL,
    f_int INT NOT NULL,
    f_int_unsigned INT UNSIGNED NOT NULL,
    f_bigint BIGINT NOT NULL,
    f_bigint_unsigned BIGINT UNSIGNED NOT NULL,
    f_time DATETIME NOT NULL,
    f_desc TEXT NOT NULL DEFAULT (''),
    f_float FLOAT NOT NULL,
    f_double DOUBLE NOT NULL,
    f_created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    f_updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    f_deleted_at DATETIME(3) NOT NULL DEFAULT '0001-01-01 00:00:00.000',
    PRIMARY KEY (f_id)
);
CREATE UNIQUE INDEX ui_name ON demo (f_name,f_deleted_at);
CREATE INDEX i_org_id ON demo (f_org_id) USING BTREE;`))
	})

	t.Run("CreateTable_AutoRandom", func(t *testing.T) {
		rtab := builder.TFrom(&autoRandomRecord{})
		q, _ := frag.Collect(context.Background(), frag.Compose("\n", d.CreateTableIfNotExists(rtab)...))
		Expect(t, q, Equal(`CREATE TABLE IF NOT EXISTS t_auto_random_demo (
	f_id BIGINT NOT NULL AUTO_RANDOM,
	f_name VARCHAR(64) NOT NULL,
	PRIMARY KEY (f_id)
);`))
	})

	c1 := builder.C("f_appended", builder.WithColDefOf("", `db:",width=255,default=''"`)).Of(tab)

	t.Run("AddColumn", func(t *testing.T) {
		Expect(
			t, d.AddColumn(c1),
			BeFragment("ALTER TABLE demo ADD COLUMN f_appended VARCHAR(255) NOT NULL DEFAULT '';"),
		)
	})

	c2 := builder.C("f_renamed").Of(tab)

	t.Run("RenameColumn", func(t *testing.T) {
		Expect(
			t, d.RenameColumn(c1, c2),
			BeFragment("ALTER TABLE demo RENAME COLUMN f_appended TO f_renamed;"),
		)
	})

	t.Run("DropColumn", func(t *testing.T) {
		Expect(
			t, d.DropColumn(c2),
			BeFragment("ALTER TABLE demo DROP COLUMN f_renamed;"),
		)
	})

	t.Run("ModifyColumn", func(t *testing.T) {
		currc := tab.C("f_name")
		nextc := builder.C("f_name", builder.WithColDefOf("", `db:",default=('')"`)).Of(tab)
		Expect(t, d.ModifyColumn(nextc, currc), BeFragment("ALTER TABLE demo MODIFY COLUMN f_name TEXT NOT NULL DEFAULT (''); -- from VARCHAR(255) NOT NULL DEFAULT ''"))

		Expect(t, d.ModifyColumn(currc, currc), BeFragment(""))

		plain := builder.C("f_id", builder.WithColDefOf(types.ID(0), `db:""`)).Of(tab)
		autoInc := builder.C("f_id", builder.WithColDefOf(types.ID(0), `db:",autoincr"`)).Of(tab)
		autoRand := builder.C("f_id", builder.WithColDefOf(types.ID(0), `db:",autorand"`)).Of(tab)

		Expect(t, d.ModifyColumn(autoInc, plain), BeFragment(""))
		Expect(t, d.ModifyColumn(autoRand, plain), BeFragment(""))
		Expect(t, d.ModifyColumn(plain, autoInc), BeFragment(""))
		Expect(t, d.ModifyColumn(plain, autoRand), BeFragment(""))
		Expect(t, d.ModifyColumn(autoInc, autoRand), BeFragment(""))
		Expect(t, d.ModifyColumn(autoRand, autoInc), BeFragment(""))
	})

	t.Run("ModifyIndexes", func(t *testing.T) {
		pk := builder.PK(builder.ColsOf(tab.C("f_id"))).Of(tab)
		Expect(t, d.DropIndex(pk), BeFragment("ALTER TABLE demo DROP PRIMARY KEY;"))
		Expect(t, d.AddIndex(pk), BeFragment("ALTER TABLE demo ADD PRIMARY KEY (f_id);"))

		uk := builder.UK("ui_idx", builder.ColsOf(tab.C("f_id"), tab.C("f_name"))).Of(tab)
		Expect(t, d.DropIndex(uk), BeFragment("ALTER TABLE demo DROP INDEX ui_idx;"))
		Expect(t, d.AddIndex(uk), BeFragment("CREATE UNIQUE INDEX ui_idx ON demo (f_id,f_name);"))

		idx := builder.K("i_idx", builder.ColsOf(tab.C("f_name")), builder.WithKeyMethod("BTREE")).Of(tab)
		Expect(t, d.AddIndex(idx), BeFragment("CREATE INDEX i_idx ON demo (f_name) USING BTREE;"))
	})

	t.Run("DBType_CustomTypes", func(t *testing.T) {
		cd := def.ColumnDef{
			Type:  typx.NewRType(reflect.TypeFor[types.ULID]()),
			Width: new(uint64(100)),
		}
		Expect(t, d.DBType(cd), BeFragment("BINARY(16) NOT NULL"))

		cd = def.ColumnDef{
			Type: typx.NewRType(reflect.TypeFor[Money]()),
		}
		Expect(t, d.DBType(cd), BeFragment("DECIMAL(22,4) NOT NULL"))

		cd = def.ColumnDef{
			Type: typx.NewRType(reflect.TypeFor[sqltime.Datetime]()),
		}
		Expect(t, d.DBType(cd), BeFragment("DATETIME NOT NULL"))

		cd = def.ColumnDef{
			Type:    typx.NewRType(reflect.TypeFor[string]()),
			Width:   new(uint64(32)),
			Null:    true,
			Default: new("a'b"),
		}
		Expect(t, d.DBType(cd), BeFragment("VARCHAR(32) DEFAULT 'a''b'"))

		cd = def.ColumnDef{Type: typx.NewRType(reflect.TypeFor[int64]())}
		d.ColDefine(&cd)
		Expect(t, cd.DataType, Equal("BIGINT"))

		var panicked bool
		func() {
			defer func() {
				panicked = recover() != nil
			}()
			_ = d.DBType(def.ColumnDef{Type: typx.NewRType(reflect.TypeFor[struct{}]())})
		}()
		Expect(t, panicked, BeTrue())
	})

	t.Run("DriverErrors", func(t *testing.T) {
		err := &mysqldriver.MySQLError{Number: 1049}
		Expect(t, d.IsUnknownDatabaseError(err), BeTrue())
		Expect(t, d.IsConflictError(err), BeFalse())
		Expect(t, tidb.ErrorLevel(err), Equal(1))

		err.Number = 1062
		Expect(t, d.IsConflictError(err), BeTrue())
		Expect(t, tidb.ErrorLevel(err), Equal(0))

		Expect(t, tidb.UnwrapError(err), NotBeNil[*mysqldriver.MySQLError]())
		Expect(t, tidb.UnwrapError(errors.New("any")), BeNil[*mysqldriver.MySQLError]())
		Expect(t, tidb.ErrorLevel(errors.New("any")), Equal(1))
	})
}

func TestParseDSN(t *testing.T) {
	t.Run("WithPasswordAndParams", func(t *testing.T) {
		got, err := tidb.ParseDSN("tidb://root:secret@localhost:14000/app?parseTime=true&interpolateParams=true")
		Expect(t, err, Succeed())
		Expect(t, got, Equal("root:secret@tcp(localhost:14000)/app?clientFoundRows=true&interpolateParams=true&parseTime=true"))
	})

	t.Run("EmptyPassword", func(t *testing.T) {
		got, err := tidb.ParseDSN("tidb://root@localhost:14000/test")
		Expect(t, err, Succeed())
		Expect(t, got, Equal("root@tcp(localhost:14000)/test?clientFoundRows=true&interpolateParams=true"))
	})

	t.Run("ForcesDriverInvariants", func(t *testing.T) {
		got, err := tidb.ParseDSN("tidb://root@localhost:14000/test?ClientFoundRows=false&InterpolateParams=false")
		Expect(t, err, Succeed())
		Expect(t, got, Equal("root@tcp(localhost:14000)/test?clientFoundRows=true&interpolateParams=true"))
	})

	t.Run("InvalidURL", func(t *testing.T) {
		_, err := tidb.ParseDSN("://bad")
		Expect(t, err, Failed())
	})
}

func TestDefaultWithWidth(t *testing.T) {
	cases := []struct {
		typ      string
		unsigned bool
		want     string
		ok       bool
	}{
		{"tinyint", false, "TINYINT(4)", true},
		{"tinyint", true, "TINYINT(3)", true},
		{"smallint", false, "SMALLINT(6)", true},
		{"smallint", true, "SMALLINT(5)", true},
		{"mediumint", false, "MEDIUMINT(9)", true},
		{"mediumint", true, "MEDIUMINT(8)", true},
		{"int", false, "INT(11)", true},
		{"int", true, "INT(10)", true},
		{"bigint", false, "BIGINT(19)", true},
		{"bigint", true, "BIGINT(20)", true},
		{"bit", false, "BIT(1)", true},
		{"char", false, "CHAR(1)", true},
		{"binary", false, "BINARY(1)", true},
		{"text", false, "TEXT(65535)", true},
		{"blob", false, "BLOB(65535)", true},
		{"tinytext", false, "TINYTEXT(255)", true},
		{"mediumtext", false, "MEDIUMTEXT(16777215)", true},
		{"longtext", false, "LONGTEXT(4294967295)", true},
		{"datetime", false, "DATETIME(0)", true},
		{"decimal", false, "DECIMAL(10,0)", true},
		{"float", false, "FLOAT(12,0)", true},
		{"double", false, "DOUBLE(22,0)", true},
		{"varchar", false, "VARCHAR", false},
	}
	for _, tc := range cases {
		got, ok := tidb.DefaultWithWidth(tc.typ, tc.unsigned)
		Expect(t, ok, Equal(tc.ok))
		Expect(t, got, Equal(tc.want))
	}
}

func CreateTable(t *testing.T, a adaptor.Adaptor, tab builder.Table) {
	t.Helper()
	d := a.Dialect()

	err := a.Tx(t.Context(), func(ctx context.Context) error {
		for _, f := range d.CreateTableIfNotExists(tab) {
			fmt.Println(frag.Stringify(f))
			if _, err := a.Exec(ctx, f); err != nil {
				return err
			}
		}
		return nil
	})

	Expect(t, err, Succeed())
}

func DropTable(t *testing.T, a adaptor.Adaptor, tab builder.Table) {
	t.Helper()
	d := a.Dialect()

	_, err := a.Exec(t.Context(), d.DropTable(tab))
	Expect(t, err, Succeed())
}

type Money struct {
	decimal.Decimal
}

func (Money) DBType(_ string) string {
	return "decimal"
}

func (Money) DBFixedWidth(_ string) *uint64 {
	return new(uint64(22))
}

func (Money) DBFixedPrecision(_ string) *uint64 {
	return new(uint64(4))
}

func TestDialect_DBType_Hack(t *testing.T) {
	hack.Check(t)
	a := hack.NewAdaptor(t, "tidb://root@localhost:14000/test_db_type?interpolateParams=true")
	d := a.Dialect()
	ctx := hack.Context(t)

	t.Run("TestTable", func(t *testing.T) {
		tab1 := testdata.TTestTable
		DropTable(t, a, tab1)
		CreateTable(t, a, tab1)
		defer DropTable(t, a, tab1)

		catalog, err := a.Catalog(ctx)
		Expect(t, err, Succeed())
		tab2 := catalog.T(tab1.TableName())
		Expect(t, tab2, NotBeNil[builder.Table]())

		for c := range tab1.Table.Cols() {
			column := c.Name()
			def1 := tab1.C(column).(builder.ColDef).Def()
			def2 := tab2.C(column).(builder.ColDef).Def()

			s1 := frag.Stringify(d.DBType(def1))
			s2 := frag.Stringify(d.DBType(def2))
			Expect(t, s1, Equal(s2))
			t.Log(c.Name(), s1)
		}
	})

	t.Run("ExtendedTypes", func(t *testing.T) {
		tab := builder.T("t_tidb_ext_types")
		idDef := def.ParseColDef(typx.NewRType(reflect.TypeFor[types.ID]()), `db:",autorand"`)
		binDef := &def.ColumnDef{
			DefineFrom: def.DefineFromUser,
			DataType:   "VARBINARY",
			Width:      new(uint64(1024)),
			Null:       true,
		}
		tab.(builder.ColsManager).AddCol(
			builder.C("f_id", builder.WithColDef(idDef)),
			builder.C("f_ulid", builder.WithColDefOf(types.ULID{}, "")),
			builder.C("f_name", builder.WithColDefOf("", `db:",width=64"`)),
			builder.C("f_bio", builder.WithColDefOf("", "")),
			builder.C("f_token", builder.WithColDef(binDef)),
			builder.C("f_amount", builder.WithColDefOf(Money{}, "")),
			builder.C("f_created_at", builder.WithColDefOf(sqltime.Datetime{}, `db:",precision=3,default=CURRENT_TIMESTAMP(3)"`)),
			builder.C("f_updated_at", builder.WithColDefOf(sqltime.Datetime{}, `db:",precision=3,default=CURRENT_TIMESTAMP(3),onupdate=CURRENT_TIMESTAMP(3)"`)),
		)
		tab.(builder.KeysManager).AddKey(builder.PK(builder.ColsOf(tab.C("f_id"))))

		DropTable(t, a, tab)
		CreateTable(t, a, tab)
		defer DropTable(t, a, tab)

		catalog, err := a.Catalog(ctx)
		Expect(t, err, Succeed())
		scanned := catalog.T(tab.TableName())
		Expect(t, scanned, NotBeNil[builder.Table]())

		for c := range tab.Cols() {
			def1 := builder.GetColDef(c)
			def2 := builder.GetColDef(scanned.C(c.Name()))
			Expect(t, frag.Stringify(d.DBType(def1)), Equal(frag.Stringify(d.DBType(def2))))
		}

		actions := diff.Diff(ctx, d, scanned, tab)
		Expect(t, actions.IsNil(), BeTrue())
	})
}

type autoRandomRecord struct {
	types.Random
	Name string `db:"f_name,width=64"`
}

func (autoRandomRecord) TableName() string {
	return "t_auto_random_demo"
}

func (autoRandomRecord) PrimaryKey() []string {
	return []string{"ID"}
}

func TestDialect_AutoRandom_Hack(t *testing.T) {
	hack.Check(t)

	a := hack.NewAdaptor(t, "tidb://root@localhost:14000/test_autorand?interpolateParams=true")
	d := a.Dialect()
	ctx := hack.Context(t)

	tab := builder.TFrom(&autoRandomRecord{})
	DropTable(t, a, tab)
	CreateTable(t, a, tab)
	defer DropTable(t, a, tab)

	idCol := tab.C("f_id")
	Expect(t, d.DBType(builder.GetColDef(idCol)), BeFragment("BIGINT NOT NULL AUTO_RANDOM"))
	plainCol := builder.C("f_id", builder.WithColDefOf(types.ID(0), `db:""`)).Of(tab)
	Expect(t, d.ModifyColumn(plainCol, idCol), BeFragment(""))
	Expect(t, d.ModifyColumn(idCol, plainCol), BeFragment(""))

	cols, vals := helper.CVsForInsertion(
		autoRandomRecord{Name: "alice"},
		autoRandomRecord{Name: "bob"},
	)
	_, err := a.Exec(ctx, builder.Insert().Into(tab).Values(cols, vals...))
	Expect(t, err, Succeed())

	var rows []autoRandomRecord
	err = helper.QueryAndScan(
		ctx, a,
		builder.Select(builder.ColsIterOf(tab.Cols())).From(tab),
		&rows,
	)
	Expect(t, err, Succeed())
	Expect(t, len(rows), Equal(2))
	Expect(t, rows[0].ID != 0, BeTrue())
	Expect(t, rows[1].ID != 0, BeTrue())
	Expect(t, rows[0].ID != rows[1].ID, BeTrue())
	t.Logf("TiDB AUTO_RANDOM generated IDs: %d, %d", rows[0].ID, rows[1].ID)

	singleCols, singleVals := helper.CVsForInsertion(autoRandomRecord{Name: "charlie"})
	res, err := a.Exec(ctx, builder.Insert().Into(tab).Values(singleCols, singleVals...))
	Expect(t, err, Succeed())
	lastID, err := res.LastInsertId()
	Expect(t, err, Succeed())
	Expect(t, lastID > 0, BeTrue())
	var single autoRandomRecord
	err = helper.QueryAndScan(
		ctx, a,
		builder.Select(builder.ColsIterOf(tab.Cols())).From(
			tab,
			builder.Where(builder.CC[types.ID](idCol).AsCond(builder.Eq(types.ID(lastID)))),
		),
		&single,
	)
	Expect(t, err, Succeed())
	Expect(t, single.ID, Equal(types.ID(lastID)))
	Expect(t, single.Name, Equal("charlie"))

	catalog, err := a.Catalog(ctx)
	Expect(t, err, Succeed())

	scanned := catalog.T(tab.TableName())
	Expect(t, scanned, NotBeNil[builder.Table]())

	scannedIDDef := builder.GetColDef(scanned.C("f_id"))
	Expect(t, scannedIDDef.AutoRandom, BeTrue())
	Expect(t, scannedIDDef.AutoInc, BeFalse())
	Expect(t, scannedIDDef.IsAutoGen(), BeTrue())
	Expect(t, d.DBType(scannedIDDef), BeFragment("BIGINT NOT NULL AUTO_RANDOM"))

	actions := diff.Diff(ctx, d, scanned, tab)
	Expect(t, actions.IsNil(), BeTrue())
}

type autoIncRecord struct {
	types.Serial
	Name string `db:"f_name,width=64"`
}

func (autoIncRecord) TableName() string {
	return "t_auto_inc_demo"
}

func (autoIncRecord) PrimaryKey() []string {
	return []string{"ID"}
}

func TestDialect_AutoIncrement_Hack(t *testing.T) {
	hack.Check(t)

	a := hack.NewAdaptor(t, "tidb://root@localhost:14000/test_autoinc?interpolateParams=true")
	d := a.Dialect()
	ctx := hack.Context(t)

	tab := builder.TFrom(&autoIncRecord{})
	DropTable(t, a, tab)
	CreateTable(t, a, tab)
	defer DropTable(t, a, tab)

	cols, vals := helper.CVsForInsertion(
		autoIncRecord{Name: "alice"},
		autoIncRecord{Name: "bob"},
	)
	_, err := a.Exec(ctx, builder.Insert().Into(tab).Values(cols, vals...))
	Expect(t, err, Succeed())

	var rows []autoIncRecord
	err = helper.QueryAndScan(
		ctx, a,
		builder.Select(builder.ColsIterOf(tab.Cols())).From(tab),
		&rows,
	)
	Expect(t, err, Succeed())
	Expect(t, len(rows), Equal(2))
	Expect(t, rows[0].ID != 0, BeTrue())
	Expect(t, rows[1].ID != 0, BeTrue())
	Expect(t, rows[0].ID != rows[1].ID, BeTrue())

	singleCols, singleVals := helper.CVsForInsertion(autoIncRecord{Name: "charlie"})
	res, err := a.Exec(ctx, builder.Insert().Into(tab).Values(singleCols, singleVals...))
	Expect(t, err, Succeed())
	lastID, err := res.LastInsertId()
	Expect(t, err, Succeed())
	Expect(t, lastID > 0, BeTrue())
	var single autoIncRecord
	err = helper.QueryAndScan(
		ctx, a,
		builder.Select(builder.ColsIterOf(tab.Cols())).From(
			tab,
			builder.Where(builder.CC[types.ID](tab.C("f_id")).AsCond(builder.Eq(types.ID(lastID)))),
		),
		&single,
	)
	Expect(t, err, Succeed())
	Expect(t, single.ID, Equal(types.ID(lastID)))
	Expect(t, single.Name, Equal("charlie"))

	catalog, err := a.Catalog(ctx)
	Expect(t, err, Succeed())

	scanned := catalog.T(tab.TableName())
	Expect(t, scanned, NotBeNil[builder.Table]())

	scannedIDDef := builder.GetColDef(scanned.C("f_id"))
	Expect(t, scannedIDDef.AutoInc, BeTrue())
	Expect(t, scannedIDDef.AutoRandom, BeFalse())
	Expect(t, d.DBType(scannedIDDef), BeFragment("BIGINT NOT NULL AUTO_INCREMENT"))

	actions := diff.Diff(ctx, d, scanned, tab)
	Expect(t, actions.IsNil(), BeTrue())
}

func TestDialect_ConflictError_Hack(t *testing.T) {
	hack.Check(t)

	a := hack.NewAdaptor(t, "tidb://root@localhost:14000/test_conflict?interpolateParams=true")
	ctx := hack.Context(t)

	tab := builder.T("t_tidb_conflict")
	tab.(builder.ColsManager).AddCol(
		builder.C("f_id", builder.WithColDefOf(types.ID(0), `db:",autoincr"`)),
		builder.C("f_code", builder.WithColDefOf("", `db:",width=64"`)),
	)
	tab.(builder.KeysManager).AddKey(
		builder.PK(builder.ColsOf(tab.C("f_id"))),
		builder.UK("ui_code", builder.ColsOf(tab.C("f_code"))),
	)

	DropTable(t, a, tab)
	CreateTable(t, a, tab)
	defer DropTable(t, a, tab)

	_, err := a.Exec(ctx, frag.Query("INSERT INTO t_tidb_conflict (f_code) VALUES ('dup')"))
	Expect(t, err, Succeed())

	_, err = a.Exec(ctx, frag.Query("INSERT INTO t_tidb_conflict (f_code) VALUES ('dup')"))
	Expect(t, err, Failed())
	Expect(t, sqlerr.IsErrConflict(err), BeTrue())
	Expect(t, a.Dialect().IsConflictError(err), BeTrue())
	Expect(t, tidb.ErrorLevel(err), Equal(0))
	ue := tidb.UnwrapError(err)
	Expect(t, any(ue), NotBeNil[any]())
	Expect(t, ue.Number, Equal(uint16(1062)))
}

func TestDialect_NormalizeDiff_Hack(t *testing.T) {
	hack.Check(t)

	a := hack.NewAdaptor(t, "tidb://root@localhost:14000/test_norm?interpolateParams=true")
	d := a.Dialect()
	ctx := hack.Context(t)

	colDef := func(dt string, w, p *uint64, defVal *string, null bool) builder.ColOption {
		return builder.WithColDef(&def.ColumnDef{
			DefineFrom: def.DefineFromUser,
			DataType:   dt,
			Width:      w,
			Precision:  p,
			Default:    defVal,
			Null:       null,
		})
	}
	u := func(v uint64) *uint64 { return &v }
	s := func(v string) *string { return &v }

	t.Run("AllCommonTypes", func(t *testing.T) {
		tab := builder.T("t_tidb_norm_diff")
		tab.(builder.ColsManager).AddCol(
			builder.C("f_id", builder.WithColDefOf(types.ID(0), `db:",autoincr"`)),
			builder.C("f_dec_0", colDef("DECIMAL", u(22), u(4), s("0"), false)),
			builder.C("f_dec_0_0", colDef("DECIMAL", u(22), u(4), s("0.0"), false)),
			builder.C("f_dec_1_2", colDef("DECIMAL", u(22), u(4), s("1.2"), false)),
			builder.C("f_dec_str", colDef("DECIMAL", u(22), u(4), s("'0'"), false)),
			builder.C("f_dec_10_2", colDef("DECIMAL", u(10), u(2), s("0"), false)),
			builder.C("f_dec_20_0", colDef("DECIMAL", u(20), u(0), s("0.0"), false)),
			builder.C("f_dec_plain", colDef("DECIMAL", nil, nil, s("0.0"), false)),
			builder.C("f_float_0_0", builder.WithColDefOf(float32(0), `db:",default=0.0"`)),
			builder.C("f_float_1_20", builder.WithColDefOf(float32(0), `db:",default=1.20"`)),
			builder.C("f_float_sci", builder.WithColDefOf(float32(0), `db:",default=1e3"`)),
			builder.C("f_double_0_0", builder.WithColDefOf(float64(0), `db:",default=0.0"`)),
			builder.C("f_double_sci", builder.WithColDefOf(float64(0), `db:",default=1e-7"`)),
			builder.C("f_mediumint", colDef("MEDIUMINT", nil, nil, s("0"), false)),
			builder.C("f_bool_false", builder.WithColDefOf(false, `db:",default=FALSE"`)),
			builder.C("f_bool_true", builder.WithColDefOf(false, `db:",default=TRUE"`)),
			builder.C("f_int_str", builder.WithColDefOf(0, `db:",default='0'"`)),
			builder.C("f_bit1", colDef("BIT", u(1), nil, s("0"), false)),
			builder.C("f_bit8", colDef("BIT", u(8), nil, s("0"), false)),
			builder.C("f_char1", colDef("CHAR", u(1), nil, s("''"), false)),
			builder.C("f_binary1", colDef("BINARY", u(1), nil, nil, true)),
			builder.C("f_varchar_null_word", builder.WithColDefOf("", `db:",width=64,default='null'"`)),
			builder.C("f_varchar_quote", builder.WithColDefOf("", `db:",width=64,default='a''b'"`)),
			builder.C("f_varchar_nullable", builder.WithColDefOf("", `db:",width=64,null,default=NULL"`)),
			builder.C("f_date", colDef("DATE", nil, nil, s("'2000-01-01'"), false)),
			builder.C("f_time3", colDef("TIME", nil, u(3), s("'00:00:00'"), false)),
			builder.C("f_dt3", colDef("DATETIME", nil, u(3), s("'0001-01-01 00:00:00'"), false)),
		)
		tab.(builder.KeysManager).AddKey(builder.PK(builder.ColsOf(tab.C("f_id"))))

		DropTable(t, a, tab)
		CreateTable(t, a, tab)
		defer DropTable(t, a, tab)

		catalog, err := a.Catalog(ctx)
		Expect(t, err, Succeed())
		scanned := catalog.T(tab.TableName())
		Expect(t, scanned, NotBeNil[builder.Table]())

		for c := range tab.Cols() {
			s1 := frag.Stringify(d.DBType(builder.GetColDef(c)))
			s2 := frag.Stringify(d.DBType(builder.GetColDef(scanned.C(c.Name()))))
			Expect(t, s2, Equal(s1))
		}

		actions := diff.Diff(ctx, d, scanned, tab)
		Expect(t, actions.IsNil(), BeTrue())
	})

	t.Run("LegacyDecimalTrailingZeros", func(t *testing.T) {
		_, err := a.Exec(ctx, frag.Query("DROP TABLE IF EXISTS t_tidb_legacy_dec;"))
		Expect(t, err, Succeed())
		_, err = a.Exec(ctx, frag.Query(`CREATE TABLE t_tidb_legacy_dec (
			f_id BIGINT NOT NULL AUTO_INCREMENT,
			f_amount DECIMAL(22,4) NOT NULL DEFAULT 0.0000,
			PRIMARY KEY (f_id)
		);`))
		Expect(t, err, Succeed())
		defer func() {
			_, _ = a.Exec(ctx, frag.Query("DROP TABLE IF EXISTS t_tidb_legacy_dec;"))
		}()

		tab := builder.T("t_tidb_legacy_dec")
		tab.(builder.ColsManager).AddCol(
			builder.C("f_id", builder.WithColDefOf(types.ID(0), `db:",autoincr"`)),
			builder.C("f_amount", colDef("DECIMAL", u(22), u(4), s("0"), false)),
		)
		tab.(builder.KeysManager).AddKey(builder.PK(builder.ColsOf(tab.C("f_id"))))

		catalog, err := a.Catalog(ctx)
		Expect(t, err, Succeed())
		scanned := catalog.T(tab.TableName())
		Expect(t, scanned, NotBeNil[builder.Table]())

		actions := diff.Diff(ctx, d, scanned, tab)
		Expect(t, actions.IsNil(), BeTrue())
	})
}
