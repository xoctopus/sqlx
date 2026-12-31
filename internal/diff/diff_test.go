package diff_test

import (
	"context"
	"testing"

	"github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/hack"
	"github.com/xoctopus/sqlx/internal/diff"
	"github.com/xoctopus/sqlx/internal/sql/adaptor/tidb"
	"github.com/xoctopus/sqlx/pkg/builder"
	"github.com/xoctopus/sqlx/pkg/frag"
	"github.com/xoctopus/sqlx/pkg/frag/testutil"
	"github.com/xoctopus/sqlx/testdata"
	"github.com/xoctopus/sqlx/testdata/v2"
)

func TestDiff_mysql(t *testing.T) {
	d := hack.NewAdaptor(t, "mysql://root@localhost:13306/test?multiStatements=true&interpolateParams=true")
	cbg := context.Background()

	defer func() {
		_, err := d.Exec(
			cbg,
			frag.Query("DROP TABLE IF EXISTS ?", builder.TFrom(&testdata.User{})),
		)
		testx.Expect(t, err, testx.Succeed())
	}()

	t.Run("InitUserV1_1st", func(t *testing.T) {
		actions := diff.Diff(cbg, d.Dialect(), nil, builder.TFrom(&testdata.User{}))
		testx.Expect(t, actions, testutil.BeFragment(`CREATE TABLE IF NOT EXISTS t_user (
	f_id BIGINT NOT NULL AUTO_INCREMENT,
	f_user_id BIGINT UNSIGNED NOT NULL,
	f_org_id BIGINT UNSIGNED NOT NULL,
	f_name VARCHAR(127) NOT NULL,
	f_is_member TINYINT NOT NULL DEFAULT 0,
	f_real_name TEXT NOT NULL,
	f_username VARCHAR(255) NOT NULL,
	f_nick_name VARCHAR(128) NOT NULL DEFAULT '',
	f_age INT NOT NULL,
	f_gender TINYINT NOT NULL,
	f_asset DECIMAL(32,4) NOT NULL,
	f_created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	f_updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	f_deleted_at DATETIME NOT NULL DEFAULT '1970-01-01 00:00:00',
	PRIMARY KEY (f_id)
);
CREATE UNIQUE INDEX ui_name ON t_user (f_name,f_deleted_at);
CREATE UNIQUE INDEX ui_user_id ON t_user (f_user_id,f_deleted_at);
CREATE INDEX i_age ON t_user (f_age);
CREATE INDEX i_nickname ON t_user (f_nick_name,f_deleted_at);`,
		))

		_, err := d.Exec(cbg, actions)
		testx.Expect(t, err, testx.Succeed())
	})

	t.Run("MigrateUserV1_2nd", func(t *testing.T) {
		cata, err := d.Catalog(cbg)
		testx.Expect(t, err, testx.Succeed())
		curr := cata.T("t_user")
		next := builder.TFrom(&testdata.User{})

		actions := diff.Diff(cbg, d.Dialect(), curr, next)
		q, _ := frag.Collect(cbg, actions)
		t.Log("\n" + q)

		testx.Expect(t, actions.IsNil(), testx.BeTrue())
	})

	t.Run("InitUserV2", func(t *testing.T) {
		actions := diff.Diff(cbg, d.Dialect(), nil, builder.TFrom(&v2.User{}))
		// q, _ := frag.Collect(cbg, actions)
		// t.Log(q)
		testx.Expect(t, actions, testutil.BeFragment(`CREATE TABLE IF NOT EXISTS t_user (
	f_id BIGINT NOT NULL AUTO_INCREMENT,
	f_user_id BIGINT UNSIGNED NOT NULL,
	f_org_id BIGINT UNSIGNED NOT NULL,
	f_real_name VARCHAR(255) NOT NULL DEFAULT '',
	f_age TINYINT NOT NULL DEFAULT 0,
	f_gender TINYINT NOT NULL,
	f_desc TEXT NOT NULL,
	f_created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	f_updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	PRIMARY KEY (f_id)
);
CREATE UNIQUE INDEX ui_name ON t_user (f_real_name);
CREATE UNIQUE INDEX ui_user_id ON t_user (f_user_id);
CREATE INDEX i_gender ON t_user (f_gender);`,
		))
	})

	t.Run("DiffUserAndUserV2", func(t *testing.T) {
		actions := diff.Diff(cbg, d.Dialect(), builder.TFrom(&testdata.User{}), builder.TFrom(&v2.User{}))

		// q, _ := frag.Collect(cbg, actions)
		// t.Log(q)
		testx.Expect(t, actions, testutil.BeFragment(`ALTER TABLE t_user DROP INDEX i_age;
ALTER TABLE t_user DROP INDEX i_nickname;
ALTER TABLE t_user DROP INDEX ui_name;
ALTER TABLE t_user DROP INDEX ui_user_id;
ALTER TABLE t_user DROP COLUMN f_nick_name;
ALTER TABLE t_user DROP COLUMN f_real_name;
ALTER TABLE t_user DROP COLUMN f_username;
ALTER TABLE t_user RENAME COLUMN f_name TO f_real_name;
ALTER TABLE t_user MODIFY COLUMN f_age TINYINT NOT NULL DEFAULT 0; -- from INT NOT NULL
ALTER TABLE t_user MODIFY COLUMN f_real_name VARCHAR(255) NOT NULL DEFAULT ''; -- from TEXT NOT NULL
ALTER TABLE t_user ADD COLUMN f_desc TEXT NOT NULL;
CREATE INDEX i_gender ON t_user (f_gender);
CREATE UNIQUE INDEX ui_name ON t_user (f_real_name);
CREATE UNIQUE INDEX ui_user_id ON t_user (f_user_id);`))
	})
}

func TestDiff_tidb(t *testing.T) {
	d := hack.NewAdaptor(t, "tidb://root@localhost:14000/test?multiStatements=true&interpolateParams=true")
	cbg := context.Background()

	defer func() {
		_, err := d.Exec(
			cbg,
			frag.Query("DROP TABLE IF EXISTS ?", builder.TFrom(&testdata.User{})),
		)
		testx.Expect(t, err, testx.Succeed())
	}()

	t.Run("InitUserV1_1st", func(t *testing.T) {
		actions := diff.Diff(cbg, d.Dialect(), nil, builder.TFrom(&testdata.User{}))
		testx.Expect(t, actions, testutil.BeFragment(`CREATE TABLE IF NOT EXISTS t_user (
	f_id BIGINT NOT NULL AUTO_INCREMENT,
	f_user_id BIGINT UNSIGNED NOT NULL,
	f_org_id BIGINT UNSIGNED NOT NULL,
	f_name VARCHAR(127) NOT NULL,
	f_is_member TINYINT NOT NULL DEFAULT 0,
	f_real_name TEXT NOT NULL,
	f_username VARCHAR(255) NOT NULL,
	f_nick_name VARCHAR(128) NOT NULL DEFAULT '',
	f_age INT NOT NULL,
	f_gender TINYINT NOT NULL,
	f_asset DECIMAL(32,4) NOT NULL,
	f_created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	f_updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	f_deleted_at DATETIME NOT NULL DEFAULT '1970-01-01 00:00:00',
	PRIMARY KEY (f_id)
);
CREATE UNIQUE INDEX ui_name ON t_user (f_name,f_deleted_at);
CREATE UNIQUE INDEX ui_user_id ON t_user (f_user_id,f_deleted_at);
CREATE INDEX i_age ON t_user (f_age);
CREATE INDEX i_nickname ON t_user (f_nick_name,f_deleted_at);`,
		))

		_, err := d.Exec(cbg, actions)
		testx.Expect(t, err, testx.Succeed())
	})

	t.Run("MigrateUserV1_2nd", func(t *testing.T) {
		cata, err := d.Catalog(cbg)
		testx.Expect(t, err, testx.Succeed())
		curr := cata.T("t_user")
		next := builder.TFrom(&testdata.User{})

		actions := diff.Diff(cbg, d.Dialect(), curr, next)
		q, _ := frag.Collect(cbg, actions)
		t.Log("\n" + q)

		testx.Expect(t, actions.IsNil(), testx.BeTrue())
	})

	t.Run("InitUserV2", func(t *testing.T) {
		actions := diff.Diff(cbg, d.Dialect(), nil, builder.TFrom(&v2.User{}))
		testx.Expect(t, actions, testutil.BeFragment(`CREATE TABLE IF NOT EXISTS t_user (
	f_id BIGINT NOT NULL AUTO_INCREMENT,
	f_user_id BIGINT UNSIGNED NOT NULL,
	f_org_id BIGINT UNSIGNED NOT NULL,
	f_real_name VARCHAR(255) NOT NULL DEFAULT '',
	f_age TINYINT NOT NULL DEFAULT 0,
	f_gender TINYINT NOT NULL,
	f_desc TEXT NOT NULL,
	f_created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	f_updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	PRIMARY KEY (f_id)
);
CREATE UNIQUE INDEX ui_name ON t_user (f_real_name);
CREATE UNIQUE INDEX ui_user_id ON t_user (f_user_id);
CREATE INDEX i_gender ON t_user (f_gender);`,
		))
	})

	t.Run("DiffUserAndUserV2", func(t *testing.T) {
		actions := diff.Diff(cbg, d.Dialect(), builder.TFrom(&testdata.User{}), builder.TFrom(&v2.User{}))

		testx.Expect(t, actions, testutil.BeFragment(`ALTER TABLE t_user DROP INDEX i_age;
ALTER TABLE t_user DROP INDEX i_nickname;
ALTER TABLE t_user DROP INDEX ui_name;
ALTER TABLE t_user DROP INDEX ui_user_id;
ALTER TABLE t_user DROP COLUMN f_nick_name;
ALTER TABLE t_user DROP COLUMN f_real_name;
ALTER TABLE t_user DROP COLUMN f_username;
ALTER TABLE t_user RENAME COLUMN f_name TO f_real_name;
ALTER TABLE t_user MODIFY COLUMN f_age TINYINT NOT NULL DEFAULT 0; -- from INT NOT NULL
ALTER TABLE t_user MODIFY COLUMN f_real_name VARCHAR(255) NOT NULL DEFAULT ''; -- from TEXT NOT NULL
ALTER TABLE t_user ADD COLUMN f_desc TEXT NOT NULL;
CREATE INDEX i_gender ON t_user (f_gender);
CREATE UNIQUE INDEX ui_name ON t_user (f_real_name);
CREATE UNIQUE INDEX ui_user_id ON t_user (f_user_id);`))
	})
}

func TestDiff_IndexChanges(t *testing.T) {
	ctx := context.Background()
	d := tidb.NewDialect()

	colID := func() builder.Col {
		return builder.C("f_id", builder.WithColDefOf(int64(0), ",autoincr"))
	}
	colA := func(sample any) builder.Col {
		return builder.C("f_a", builder.WithColDefOf(sample, ""))
	}
	colB := func() builder.Col {
		return builder.C("f_b", builder.WithColDefOf(int32(0), ""))
	}

	t.Run("CompositePKOrder", func(t *testing.T) {
		tab := builder.T(
			"t_pk_order",
			colA(int32(0)), colB(),
			builder.PK(builder.ColsOf(builder.C("f_b"), builder.C("f_a"))),
		)
		actions := diff.Diff(ctx, d, nil, tab)
		testx.Expect(t, actions, testutil.BeFragment(`CREATE TABLE IF NOT EXISTS t_pk_order (
	f_a INT NOT NULL,
	f_b INT NOT NULL,
	PRIMARY KEY (f_b,f_a)
);`))
	})

	t.Run("IndexColumnOrderSwap", func(t *testing.T) {
		curr := builder.T(
			"t_idx",
			colID(), colA(int32(0)), colB(),
			builder.PK(builder.ColsOf(builder.C("f_id"))),
			builder.K("i_ab", builder.ColsOf(builder.C("f_a"), builder.C("f_b"))),
		)
		next := builder.T(
			"t_idx",
			colID(), colA(int32(0)), colB(),
			builder.PK(builder.ColsOf(builder.C("f_id"))),
			builder.K("i_ab", builder.ColsOf(builder.C("f_b"), builder.C("f_a"))),
		)
		actions := diff.Diff(ctx, d, curr, next)
		testx.Expect(t, actions, testutil.BeFragment(`ALTER TABLE t_idx DROP INDEX i_ab;
CREATE INDEX i_ab ON t_idx (f_b,f_a);`))
	})

	t.Run("IndexUniquenessFlip", func(t *testing.T) {
		nonUnique := builder.T(
			"t_idx",
			colID(), colA(int32(0)), colB(),
			builder.PK(builder.ColsOf(builder.C("f_id"))),
			builder.K("i_ab", builder.ColsOf(builder.C("f_a"), builder.C("f_b"))),
		)
		unique := builder.T(
			"t_idx",
			colID(), colA(int32(0)), colB(),
			builder.PK(builder.ColsOf(builder.C("f_id"))),
			builder.UK("i_ab", builder.ColsOf(builder.C("f_a"), builder.C("f_b"))),
		)
		testx.Expect(t, diff.Diff(ctx, d, nonUnique, unique), testutil.BeFragment(`ALTER TABLE t_idx DROP INDEX i_ab;
CREATE UNIQUE INDEX i_ab ON t_idx (f_a,f_b);`))
		testx.Expect(t, diff.Diff(ctx, d, unique, nonUnique), testutil.BeFragment(`ALTER TABLE t_idx DROP INDEX i_ab;
CREATE INDEX i_ab ON t_idx (f_a,f_b);`))
	})

	t.Run("ModifyIndexedColumnReindexesOnlyExisting", func(t *testing.T) {
		curr := builder.T(
			"t_idx",
			colID(), colA(int32(0)), colB(),
			builder.PK(builder.ColsOf(builder.C("f_id"))),
			builder.K("i_a", builder.ColsOf(builder.C("f_a"))),
		)
		next := builder.T(
			"t_idx",
			colID(), colA(int64(0)), colB(),
			builder.PK(builder.ColsOf(builder.C("f_id"))),
			builder.K("i_a", builder.ColsOf(builder.C("f_a"))),
			builder.K("i_new", builder.ColsOf(builder.C("f_a"))),
		)
		actions := diff.Diff(ctx, d, curr, next)
		testx.Expect(t, actions, testutil.BeFragment(`ALTER TABLE t_idx DROP INDEX i_a;
ALTER TABLE t_idx MODIFY COLUMN f_a BIGINT NOT NULL; -- from INT NOT NULL
CREATE INDEX i_a ON t_idx (f_a);
CREATE INDEX i_new ON t_idx (f_a);`))
	})
}

func TestDiff_IndexChanges_Hack(t *testing.T) {
	dsns := []struct {
		name string
		dsn  string
	}{
		{"MySQL", "mysql://root@localhost:13306/test?multiStatements=true&interpolateParams=true"},
		{"TiDB", "tidb://root@localhost:14000/test?multiStatements=true&interpolateParams=true"},
	}

	makeTab := func(aSample any, keys ...builder.Key) builder.Table {
		defs := []frag.Fragment{
			builder.C("f_id", builder.WithColDefOf(int64(0), ",autoincr")),
			builder.C("f_a", builder.WithColDefOf(aSample, "")),
			builder.C("f_b", builder.WithColDefOf(int32(0), "")),
			builder.PK(builder.ColsOf(builder.C("f_id"))),
		}
		for _, k := range keys {
			defs = append(defs, k)
		}
		return builder.T("t_diff_idx_test", defs...)
	}

	for _, tc := range dsns {
		t.Run(tc.name, func(t *testing.T) {
			a := hack.NewAdaptor(t, tc.dsn)
			ctx := context.Background()

			_, err := a.Exec(ctx, frag.Query("DROP TABLE IF EXISTS t_diff_idx_test;"))
			testx.Expect(t, err, testx.Succeed())
			defer func() {
				_, dropErr := a.Exec(ctx, frag.Query("DROP TABLE IF EXISTS t_diff_idx_test;"))
				testx.Expect(t, dropErr, testx.Succeed())
			}()

			step1 := makeTab(int32(0), builder.K("i_ab", builder.ColsOf(builder.C("f_a"), builder.C("f_b"))))
			initDDL := diff.Diff(ctx, a.Dialect(), nil, step1)
			_, err = a.Exec(ctx, initDDL)
			testx.Expect(t, err, testx.Succeed())

			cata, err := a.Catalog(ctx)
			testx.Expect(t, err, testx.Succeed())
			testx.Expect(t, diff.Diff(ctx, a.Dialect(), cata.T("t_diff_idx_test"), step1).IsNil(), testx.BeTrue())

			step2 := makeTab(int32(0), builder.K("i_ab", builder.ColsOf(builder.C("f_b"), builder.C("f_a"))))
			ddl2 := diff.Diff(ctx, a.Dialect(), cata.T("t_diff_idx_test"), step2)
			testx.Expect(t, ddl2, testutil.BeFragment(`ALTER TABLE t_diff_idx_test DROP INDEX i_ab;
CREATE INDEX i_ab ON t_diff_idx_test (f_b,f_a);`))
			_, err = a.Exec(ctx, ddl2)
			testx.Expect(t, err, testx.Succeed())

			cata, err = a.Catalog(ctx)
			testx.Expect(t, err, testx.Succeed())
			testx.Expect(t, diff.Diff(ctx, a.Dialect(), cata.T("t_diff_idx_test"), step2).IsNil(), testx.BeTrue())

			step3 := makeTab(int32(0), builder.UK("i_ab", builder.ColsOf(builder.C("f_b"), builder.C("f_a"))))
			ddl3 := diff.Diff(ctx, a.Dialect(), cata.T("t_diff_idx_test"), step3)
			testx.Expect(t, ddl3, testutil.BeFragment(`ALTER TABLE t_diff_idx_test DROP INDEX i_ab;
CREATE UNIQUE INDEX i_ab ON t_diff_idx_test (f_b,f_a);`))
			_, err = a.Exec(ctx, ddl3)
			testx.Expect(t, err, testx.Succeed())

			cata, err = a.Catalog(ctx)
			testx.Expect(t, err, testx.Succeed())
			testx.Expect(t, diff.Diff(ctx, a.Dialect(), cata.T("t_diff_idx_test"), step3).IsNil(), testx.BeTrue())

			step4 := makeTab(
				int64(0),
				builder.UK("i_ab", builder.ColsOf(builder.C("f_b"), builder.C("f_a"))),
				builder.K("i_a_new", builder.ColsOf(builder.C("f_a"))),
			)
			ddl4 := diff.Diff(ctx, a.Dialect(), cata.T("t_diff_idx_test"), step4)
			testx.Expect(t, ddl4, testutil.BeFragment(`ALTER TABLE t_diff_idx_test DROP INDEX i_ab;
ALTER TABLE t_diff_idx_test MODIFY COLUMN f_a BIGINT NOT NULL; -- from INT NOT NULL
CREATE INDEX i_a_new ON t_diff_idx_test (f_a);
CREATE UNIQUE INDEX i_ab ON t_diff_idx_test (f_b,f_a);`))
			_, err = a.Exec(ctx, ddl4)
			testx.Expect(t, err, testx.Succeed())

			cata, err = a.Catalog(ctx)
			testx.Expect(t, err, testx.Succeed())
			testx.Expect(t, diff.Diff(ctx, a.Dialect(), cata.T("t_diff_idx_test"), step4).IsNil(), testx.BeTrue())
		})
	}
}
