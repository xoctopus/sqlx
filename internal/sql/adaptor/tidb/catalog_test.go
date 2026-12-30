package tidb_test

import (
	"slices"
	"testing"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/hack"
	"github.com/xoctopus/sqlx/internal/sql/adaptor/tidb"
	"github.com/xoctopus/sqlx/pkg/builder"
	"github.com/xoctopus/sqlx/pkg/frag"
	"github.com/xoctopus/sqlx/pkg/frag/testutil"
)

func TestSchemaTableColumn_ToCol(t *testing.T) {
	d := tidb.NewDialect()

	t.Run("ExtraAutoIncrement", func(t *testing.T) {
		c := (&tidb.TSchemaTableColumn{
			ColumnName:   "f_id",
			RawDataType:  "bigint",
			DataType:     "bigint",
			NumericWidth: new(uint64(20)),
			IsNullable:   "NO",
			Extra:        "auto_increment",
		}).ToCol()
		def := builder.GetColDef(c)
		Expect(t, def.AutoInc, BeTrue())
		Expect(t, def.AutoRandom, BeFalse())
		Expect(t, d.DBType(def), testutil.BeFragment("BIGINT NOT NULL AUTO_INCREMENT"))
	})

	t.Run("ExtraAutoRandom", func(t *testing.T) {
		c := (&tidb.TSchemaTableColumn{
			ColumnName:   "f_id",
			RawDataType:  "bigint",
			DataType:     "bigint",
			NumericWidth: new(uint64(20)),
			IsNullable:   "NO",
			Extra:        "auto_random",
		}).ToCol()
		def := builder.GetColDef(c)
		Expect(t, def.AutoRandom, BeTrue())
		Expect(t, def.AutoInc, BeFalse())
		Expect(t, d.DBType(def), testutil.BeFragment("BIGINT NOT NULL AUTO_RANDOM"))
	})

	t.Run("ExtraOnUpdateWithDefaultGenerated", func(t *testing.T) {
		c := (&tidb.TSchemaTableColumn{
			ColumnName:        "f_updated_at",
			RawDataType:       "datetime",
			DataType:          "datetime(3)",
			DatetimePrecision: new(uint64(3)),
			DefaultValue:      new("CURRENT_TIMESTAMP(3)"),
			IsNullable:        "NO",
			Extra:             "DEFAULT_GENERATED on update CURRENT_TIMESTAMP(3)",
		}).ToCol()
		def := builder.GetColDef(c)
		Expect(t, def.OnUpdate, Equal(new("CURRENT_TIMESTAMP(3)")))
		Expect(t, d.DBType(def), testutil.BeFragment("DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)"))
	})

	t.Run("ExtraOnUpdateBare", func(t *testing.T) {
		c := (&tidb.TSchemaTableColumn{
			ColumnName:   "f_updated_at",
			RawDataType:  "datetime",
			DataType:     "datetime",
			DefaultValue: new("CURRENT_TIMESTAMP"),
			IsNullable:   "NO",
			Extra:        "on update CURRENT_TIMESTAMP",
		}).ToCol()
		def := builder.GetColDef(c)
		Expect(t, def.OnUpdate, Equal(new("CURRENT_TIMESTAMP")))
		Expect(t, d.DBType(def), testutil.BeFragment("DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"))
	})

	t.Run("WidthsPrecisionsUnsignedNullableComment", func(t *testing.T) {
		c := (&tidb.TSchemaTableColumn{
			ColumnName:    "f_name",
			RawDataType:   "varchar",
			DataType:      "varchar(64)",
			VarcharLength: new(uint64(64)),
			DefaultValue:  new(""),
			IsNullable:    "YES",
			Comment:       "user name",
		}).ToCol()
		def := builder.GetColDef(c)
		Expect(t, def.Null, BeTrue())
		Expect(t, def.Comment, Equal("user name"))
		Expect(t, d.DBType(def), testutil.BeFragment("VARCHAR(64) DEFAULT ''"))

		cBin := (&tidb.TSchemaTableColumn{
			ColumnName:   "f_bin",
			RawDataType:  "varbinary",
			DataType:     "varbinary(16)",
			BinaryLength: new(uint64(16)),
			IsNullable:   "YES",
		}).ToCol()
		Expect(t, d.DBType(builder.GetColDef(cBin)), testutil.BeFragment("VARBINARY(16)"))

		cInt := (&tidb.TSchemaTableColumn{
			ColumnName:   "f_cnt",
			RawDataType:  "int",
			DataType:     "int unsigned",
			NumericWidth: new(uint64(11)),
			IsNullable:   "NO",
		}).ToCol()
		Expect(t, d.DBType(builder.GetColDef(cInt)), testutil.BeFragment("INT UNSIGNED NOT NULL"))

		cDec := (&tidb.TSchemaTableColumn{
			ColumnName:       "f_bal",
			RawDataType:      "decimal",
			DataType:         "decimal(22,4)",
			NumericWidth:     new(uint64(22)),
			NumericPrecision: new(uint64(4)),
			IsNullable:       "NO",
		}).ToCol()
		Expect(t, d.DBType(builder.GetColDef(cDec)), testutil.BeFragment("DECIMAL(22,4) NOT NULL"))

		cText := (&tidb.TSchemaTableColumn{
			ColumnName:    "f_txt",
			RawDataType:   "text",
			DataType:      "text",
			VarcharLength: new(uint64(65535)),
			IsNullable:    "NO",
		}).ToCol()
		Expect(t, d.DBType(builder.GetColDef(cText)), testutil.BeFragment("TEXT NOT NULL"))

		cDec10_2 := (&tidb.TSchemaTableColumn{
			ColumnName:       "f_dec_10_2",
			RawDataType:      "decimal",
			DataType:         "decimal(10,2)",
			NumericWidth:     new(uint64(10)),
			NumericPrecision: new(uint64(2)),
			DefaultValue:     new("0"),
			IsNullable:       "NO",
		}).ToCol()
		Expect(t, d.DBType(builder.GetColDef(cDec10_2)), testutil.BeFragment("DECIMAL(10,2) NOT NULL DEFAULT 0.00"))

		cDec20_0 := (&tidb.TSchemaTableColumn{
			ColumnName:       "f_dec_20_0",
			RawDataType:      "decimal",
			DataType:         "decimal(20,0)",
			NumericWidth:     new(uint64(20)),
			NumericPrecision: new(uint64(0)),
			DefaultValue:     new("0"),
			IsNullable:       "NO",
		}).ToCol()
		Expect(t, d.DBType(builder.GetColDef(cDec20_0)), testutil.BeFragment("DECIMAL(20) NOT NULL DEFAULT 0"))

		cMedium := (&tidb.TSchemaTableColumn{
			ColumnName:   "f_med",
			RawDataType:  "mediumint",
			DataType:     "mediumint",
			NumericWidth: new(uint64(7)),
			DefaultValue: new("0"),
			IsNullable:   "NO",
		}).ToCol()
		Expect(t, d.DBType(builder.GetColDef(cMedium)), testutil.BeFragment("MEDIUMINT NOT NULL DEFAULT 0"))

		cBit8 := (&tidb.TSchemaTableColumn{
			ColumnName:   "f_bit8",
			RawDataType:  "bit",
			DataType:     "bit(8)",
			NumericWidth: new(uint64(8)),
			DefaultValue: new("b'0'"),
			IsNullable:   "NO",
		}).ToCol()
		Expect(t, d.DBType(builder.GetColDef(cBit8)), testutil.BeFragment("BIT(8) NOT NULL DEFAULT b'0'"))
	})
}

func TestScanCatalog_Hack(t *testing.T) {
	hack.Check(t)

	d := hack.NewAdaptor(t, "tidb://root@localhost:14000/test_catalog?interpolateParams=true")
	ctx := hack.Context(t)

	stmts := []string{
		"DROP TABLE IF EXISTS users;",
		"DROP TABLE IF EXISTS items_autorand;",
		"DROP TABLE IF EXISTS items_plain;",
		`CREATE TABLE users (
			f_id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			f_user_id BIGINT UNSIGNED NOT NULL,
			f_name VARCHAR(64) NOT NULL,
			f_email VARCHAR(255) NOT NULL,
			f_token VARBINARY(1024),
			f_balance DECIMAL(22,4) NOT NULL,
			f_created_at BIGINT UNSIGNED NOT NULL,
			f_updated_at BIGINT UNSIGNED NOT NULL,
			f_deleted_at BIGINT UNSIGNED NOT NULL DEFAULT 0,
			UNIQUE KEY ui_email (f_email,f_deleted_at),
			INDEX i_name (f_name,f_deleted_at),
			INDEX i_created_at (f_created_at),
			INDEX i_updated_at (f_updated_at),
			UNIQUE KEY ui_user_id (f_user_id,f_deleted_at),
			PRIMARY KEY (f_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,
		`CREATE TABLE items_autorand (
			f_id BIGINT NOT NULL AUTO_RANDOM,
			f_name VARCHAR(64) NOT NULL,
			PRIMARY KEY (f_id)
		);`,
		`CREATE TABLE items_plain (
			f_id BIGINT NOT NULL,
			f_name VARCHAR(64) NOT NULL,
			PRIMARY KEY (f_id)
		);`,
	}
	for _, s := range stmts {
		_, err := d.Exec(ctx, frag.Query(s))
		Expect(t, err, Succeed())
	}
	defer func() {
		for _, tbl := range []string{"users", "items_autorand", "items_plain"} {
			_, _ = d.Exec(ctx, frag.Query("DROP TABLE IF EXISTS ?", frag.Lit(tbl)))
		}
	}()

	catalog, err := d.Catalog(ctx)
	Expect(t, err, Succeed())
	Expect(t, catalog, NotBeNil[builder.Catalog]())

	tUsers := catalog.T("users")
	Expect(t, tUsers, NotBeNil[builder.Table]())
	Expect(t, tUsers.C("f_id"), NotBeNil[builder.Col]())
	Expect(t, tUsers.C("f_user_id"), NotBeNil[builder.Col]())
	Expect(t, tUsers.C("f_name"), NotBeNil[builder.Col]())
	Expect(t, tUsers.C("f_email"), NotBeNil[builder.Col]())
	Expect(t, tUsers.C("f_token"), NotBeNil[builder.Col]())
	Expect(t, tUsers.C("f_balance"), NotBeNil[builder.Col]())
	Expect(t, tUsers.C("f_created_at"), NotBeNil[builder.Col]())
	Expect(t, tUsers.C("f_updated_at"), NotBeNil[builder.Col]())
	Expect(t, tUsers.C("f_deleted_at"), NotBeNil[builder.Col]())

	k := tUsers.K("ui_email")
	Expect(t, k.IsUnique(), BeTrue())
	Expect(t, slices.Collect(k.Cols()), HaveLen[[]builder.Col](2))

	k = tUsers.K("i_name")
	Expect(t, k.IsUnique(), BeFalse())
	Expect(t, slices.Collect(k.Cols()), HaveLen[[]builder.Col](2))

	dialect := d.Dialect()
	Expect(t, dialect.DBType(builder.GetColDef(tUsers.C("f_id"))), testutil.BeFragment("BIGINT UNSIGNED NOT NULL AUTO_INCREMENT"))
	Expect(t, dialect.DBType(builder.GetColDef(tUsers.C("f_user_id"))), testutil.BeFragment("BIGINT UNSIGNED NOT NULL"))
	Expect(t, dialect.DBType(builder.GetColDef(tUsers.C("f_name"))), testutil.BeFragment("VARCHAR(64) NOT NULL"))
	Expect(t, dialect.DBType(builder.GetColDef(tUsers.C("f_email"))), testutil.BeFragment("VARCHAR(255) NOT NULL"))
	Expect(t, dialect.DBType(builder.GetColDef(tUsers.C("f_token"))), testutil.BeFragment("VARBINARY(1024)"))
	Expect(t, dialect.DBType(builder.GetColDef(tUsers.C("f_balance"))), testutil.BeFragment("DECIMAL(22,4) NOT NULL"))
	Expect(t, dialect.DBType(builder.GetColDef(tUsers.C("f_created_at"))), testutil.BeFragment("BIGINT UNSIGNED NOT NULL"))
	Expect(t, dialect.DBType(builder.GetColDef(tUsers.C("f_updated_at"))), testutil.BeFragment("BIGINT UNSIGNED NOT NULL"))
	Expect(t, dialect.DBType(builder.GetColDef(tUsers.C("f_deleted_at"))), testutil.BeFragment("BIGINT UNSIGNED NOT NULL DEFAULT 0"))

	tRand := catalog.T("items_autorand")
	Expect(t, tRand, NotBeNil[builder.Table]())
	randDef := builder.GetColDef(tRand.C("f_id"))
	Expect(t, randDef.AutoRandom, BeTrue())
	Expect(t, randDef.AutoInc, BeFalse())
	Expect(t, dialect.DBType(randDef), testutil.BeFragment("BIGINT NOT NULL AUTO_RANDOM"))

	tPlain := catalog.T("items_plain")
	Expect(t, tPlain, NotBeNil[builder.Table]())
	plainDef := builder.GetColDef(tPlain.C("f_id"))
	Expect(t, plainDef.AutoRandom, BeFalse())
	Expect(t, plainDef.AutoInc, BeFalse())
	Expect(t, dialect.DBType(plainDef), testutil.BeFragment("BIGINT NOT NULL"))
}
