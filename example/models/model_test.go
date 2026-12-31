package models_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/example/enums"
	"github.com/xoctopus/sqlx/example/models"
	"github.com/xoctopus/sqlx/hack"
	"github.com/xoctopus/sqlx/internal/diff"
	"github.com/xoctopus/sqlx/internal/sql/adaptor"
	"github.com/xoctopus/sqlx/pkg/builder"
	sqlerr "github.com/xoctopus/sqlx/pkg/errors"
	"github.com/xoctopus/sqlx/pkg/frag"
	"github.com/xoctopus/sqlx/pkg/session"
	"github.com/xoctopus/sqlx/pkg/types"
	"github.com/xoctopus/sqlx/pkg/types/sqltime"
)

type stubExecResult struct {
	id  int64
	err error
}

func (r stubExecResult) LastInsertId() (int64, error) { return r.id, r.err }

func (r stubExecResult) RowsAffected() (int64, error) { return 1, nil }

type stubAdaptor struct {
	adaptor.Adaptor
	res      sql.Result
	err      error
	captured *frag.Fragment
}

func (a stubAdaptor) Exec(_ context.Context, f frag.Fragment) (sql.Result, error) {
	if a.captured != nil {
		*a.captured = f
	}
	return a.res, a.err
}

func TestUser_MarkDeletion_Cond(t *testing.T) {
	var captured frag.Fragment
	ctx := session.WithModel(
		context.Background(),
		models.TUser,
		session.New(stubAdaptor{res: stubExecResult{id: 1}, captured: &captured}, "test"),
	)
	u := &models.User{
		Serial: types.Serial{ID: 7},
	}
	Expect(t, u.MarkDeletionByID(ctx), Succeed())
	Expect(t, captured, NotBeNil[frag.Fragment]())

	query, args := frag.Collect(context.Background(), captured)
	Expect(t, strings.Contains(query, "f_deleted_at = ?"), BeTrue())
	Expect(t, strings.Contains(query, "<>"), BeFalse())
	Expect(t, len(args) > 0, BeTrue())
	Expect(t, args[len(args)-1], Equal[any](sqltime.DatetimeEpoch))
}

func TestUser_Create_Backfill(t *testing.T) {
	cases := []struct {
		name   string
		res    sql.Result
		wantID types.ID
	}{
		{
			name:   "BackfillsOnLastInsertID",
			res:    stubExecResult{id: 42},
			wantID: 42,
		},
		{
			name:   "IgnoresUnsupportedLastInsertID",
			res:    stubExecResult{err: errors.New("LastInsertId is not supported by this driver")},
			wantID: 0,
		},
		{
			name:   "SkipsZeroLastInsertID",
			res:    stubExecResult{id: 0},
			wantID: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := session.WithModel(
				context.Background(),
				models.TUser,
				session.New(stubAdaptor{res: tc.res}, "test"),
			)
			u := &models.User{
				UserID:   1001,
				Username: "alice",
				Email:    "alice@example.com",
				Phone:    "123",
				Status:   enums.USER_STATUS__ACTIVITY,
			}
			Expect(t, u.Create(ctx), Succeed())
			Expect(t, u.ID, Equal(tc.wantID))
		})
	}
}

func TestShipment_Create_Backfill_Hack(t *testing.T) {
	hack.Check(t)

	cases := []struct {
		name string
		dsn  string
	}{
		{"MySQL", "mysql://root@localhost:13306/test_create_backfill"},
		{"TiDB", "tidb://root@localhost:14000/test_create_backfill"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := hack.NewAdaptor(t, tc.dsn)
			ctx := session.WithModel(hack.Context(t), models.TShipment, session.New(a, "test"))
			d := a.Dialect()

			_, err := a.Exec(ctx, d.DropTable(models.TShipment))
			Expect(t, err, Succeed())
			for _, f := range d.CreateTableIfNotExists(models.TShipment) {
				_, err = a.Exec(ctx, f)
				Expect(t, err, Succeed())
			}
			t.Cleanup(func() {
				_, _ = a.Exec(ctx, d.DropTable(models.TShipment))
			})

			m := &models.Shipment{
				OrderID:    1001,
				TrackingNo: "TRK-1001",
				Carrier:    "sf",
				Status:     enums.SHIPMENT_STATUS__CREATED,
			}
			Expect(t, m.Create(ctx), Succeed())
			Expect(t, m.ID > 0, BeTrue())

			got := &models.Shipment{Serial: types.Serial{ID: m.ID}}
			Expect(t, got.FetchByID(ctx), Succeed())
			Expect(t, got.OrderID, Equal(m.OrderID))
			Expect(t, got.TrackingNo, Equal(m.TrackingNo))
		})
	}
}

type demoPrecise struct {
	types.Serial
	types.OperationDatetimePrecise
}

func (demoPrecise) PrimaryKey() []string { return []string{"ID"} }

func TestUser_OperationDatetime_Hack(t *testing.T) {
	hack.Check(t)

	cases := []struct {
		name string
		dsn  string
	}{
		{"MySQL_ParseTimeTrue", "mysql://root@localhost:13306/test_operation_datetime?parseTime=true&loc=Local&multiStatements=true"},
		{"MySQL_ParseTimeFalse", "mysql://root@localhost:13306/test_operation_datetime?parseTime=false&loc=Local&multiStatements=true"},
		{"TiDB_ParseTimeTrue", "tidb://root@localhost:14000/test_operation_datetime?parseTime=true&loc=Local&multiStatements=true"},
		{"TiDB_ParseTimeFalse", "tidb://root@localhost:14000/test_operation_datetime?parseTime=false&loc=Local&multiStatements=true"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := hack.NewAdaptor(t, tc.dsn)
			ctx := session.WithModel(hack.Context(t), models.TUser, session.New(a, "test"))
			d := a.Dialect()

			_, err := a.Exec(ctx, d.DropTable(models.TUser))
			Expect(t, err, Succeed())
			t.Cleanup(func() {
				_, _ = a.Exec(ctx, d.DropTable(models.TUser))
			})

			initDDL := diff.Diff(ctx, d, nil, models.TUser)
			_, err = a.Exec(ctx, initDDL)
			Expect(t, err, Succeed())

			cata, err := a.Catalog(ctx)
			Expect(t, err, Succeed())
			Expect(t, diff.Diff(ctx, d, cata.T("t_user"), models.TUser).IsNil(), BeTrue())

			preset := sqltime.AsDatetime(time.Now().Add(-time.Hour).Truncate(time.Second))
			u1 := &models.User{
				UserID:            1001,
				Username:          "alice",
				Email:             "alice@example.com",
				Phone:             "123",
				Status:            enums.USER_STATUS__ACTIVITY,
				OperationDatetime: types.OperationDatetime{CreationModificationDatetime: types.CreationModificationDatetime{CreationDatetime: types.CreationDatetime{CreatedAt: preset}}},
			}
			Expect(t, u1.Create(ctx), Succeed())
			Expect(t, u1.ID > 0, BeTrue())
			Expect(t, u1.CreatedAt.Nanosecond(), Equal(0))
			Expect(t, u1.DeletedAt.IsZero(), BeTrue())

			u2 := &models.User{
				UserID:   1002,
				Username: "bob",
				Email:    "bob@example.com",
				Phone:    "456",
				Status:   enums.USER_STATUS__ACTIVITY,
			}
			Expect(t, u2.Create(ctx), Succeed())
			Expect(t, u2.ID > 0, BeTrue())
			Expect(t, u2.CreatedAt.Nanosecond(), Equal(0))
			Expect(t, u2.UpdatedAt.Nanosecond(), Equal(0))
			Expect(t, u2.DeletedAt.IsZero(), BeTrue())

			got := &models.User{Serial: types.Serial{ID: u1.ID}}
			Expect(t, got.FetchByID(ctx), Succeed())
			Expect(t, got.CreatedAt.Equal(u1.CreatedAt.Unwrap()), BeTrue())
			Expect(t, got.UpdatedAt.Equal(u1.UpdatedAt.Unwrap()), BeTrue())
			Expect(t, got.DeletedAt.IsZero(), BeTrue())
			Expect(t, got.DeletedAt.String(), Equal(""))
			rawJSON, err := json.Marshal(got)
			Expect(t, err, Succeed())
			Expect(t, strings.Contains(string(rawJSON), "deletedAt"), BeFalse())

			got.Username = "alice-v2"
			Expect(t, got.UpdateByID(ctx, models.TUser.Username, models.TUser.UpdatedAt), Succeed())
			Expect(t, got.UpdatedAt.Unwrap().After(got.CreatedAt.Unwrap()), BeTrue())
			Expect(t, got.UpdatedAt.Nanosecond(), Equal(0))

			got2 := &models.User{Serial: types.Serial{ID: u1.ID}}
			Expect(t, got2.FetchByID(ctx), Succeed())
			Expect(t, got2.Username, Equal("alice-v2"))
			Expect(t, got2.UpdatedAt.Equal(got.UpdatedAt.Unwrap()), BeTrue())

			Expect(t, got2.MarkDeletionByID(ctx), Succeed())
			Expect(t, got2.DeletedAt.IsZero(), BeFalse())
			Expect(t, got2.DeletedAt.Nanosecond(), Equal(0))

			missing := &models.User{Serial: types.Serial{ID: u1.ID}}
			Expect(t, sqlerr.IsErrNotFound(missing.FetchByID(ctx)), BeTrue())

			queryDeletedAt := func() sqltime.Datetime {
				rows, err := a.Query(ctx, frag.Query("SELECT f_deleted_at FROM t_user WHERE f_id = ?", u1.ID))
				Expect(t, err, Succeed())
				defer rows.Close()
				Expect(t, rows.Next(), BeTrue())
				var rawDel sqltime.Datetime
				Expect(t, rows.Scan(&rawDel), Succeed())
				Expect(t, rows.Err(), Succeed())
				return rawDel
			}

			Expect(t, queryDeletedAt().Equal(got2.DeletedAt.Unwrap()), BeTrue())

			_, err = a.Exec(ctx, frag.Query("UPDATE t_user SET f_deleted_at = '2020-01-01 00:00:00' WHERE f_id = ?", u1.ID))
			Expect(t, err, Succeed())

			Expect(t, got2.MarkDeletionByID(ctx), Succeed())
			wantKeep := time.Date(2020, 1, 1, 0, 0, 0, 0, time.Local)
			Expect(t, queryDeletedAt().Equal(wantKeep), BeTrue())
		})
	}
}

func TestOperationDatetimePrecise_Hack(t *testing.T) {
	hack.Check(t)

	tab := builder.TFrom(&demoPrecise{}).(builder.WithTableName).WithTableName("t_demo_precise")
	cases := []struct {
		name string
		dsn  string
	}{
		{"MySQL_ParseTimeTrue", "mysql://root@localhost:13306/test_operation_datetime?parseTime=true&loc=Local&multiStatements=true"},
		{"MySQL_ParseTimeFalse", "mysql://root@localhost:13306/test_operation_datetime?parseTime=false&loc=Local&multiStatements=true"},
		{"TiDB_ParseTimeTrue", "tidb://root@localhost:14000/test_operation_datetime?parseTime=true&loc=Local&multiStatements=true"},
		{"TiDB_ParseTimeFalse", "tidb://root@localhost:14000/test_operation_datetime?parseTime=false&loc=Local&multiStatements=true"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := hack.NewAdaptor(t, tc.dsn)
			ctx := hack.Context(t)
			d := a.Dialect()

			_, err := a.Exec(ctx, d.DropTable(tab))
			Expect(t, err, Succeed())
			t.Cleanup(func() {
				_, _ = a.Exec(ctx, d.DropTable(tab))
			})

			initDDL := diff.Diff(ctx, d, nil, tab)
			_, err = a.Exec(ctx, initDDL)
			Expect(t, err, Succeed())

			cata, err := a.Catalog(ctx)
			Expect(t, err, Succeed())
			Expect(t, diff.Diff(ctx, d, cata.T("t_demo_precise"), tab).IsNil(), BeTrue())

			m := &demoPrecise{}
			m.MarkCreatedAt()
			Expect(t, m.CreatedAt.Nanosecond()%int(time.Millisecond), Equal(0))
			Expect(t, m.UpdatedAt.Nanosecond()%int(time.Millisecond), Equal(0))
			col, _, defv := m.SoftDeletion()
			Expect(t, col, Equal("DeletedAt"))
			Expect(t, defv, Equal[driver.Value](sqltime.DatetimeEpochPrecision))

			res, err := a.Exec(
				ctx,
				frag.Query(
					"INSERT INTO t_demo_precise (f_created_at, f_updated_at, f_deleted_at) VALUES (?, ?, ?)",
					m.CreatedAt,
					m.UpdatedAt,
					m.DeletedAt,
				),
			)
			Expect(t, err, Succeed())
			id, err := res.LastInsertId()
			Expect(t, err, Succeed())
			Expect(t, id > 0, BeTrue())

			rows, err := a.Query(
				ctx,
				frag.Query(
					"SELECT f_id, f_created_at, f_updated_at, f_deleted_at FROM t_demo_precise WHERE f_id = ? AND f_deleted_at = ?",
					id,
					defv,
				),
			)
			Expect(t, err, Succeed())
			Expect(t, rows.Next(), BeTrue())
			var got demoPrecise
			Expect(t, rows.Scan(&got.ID, &got.CreatedAt, &got.UpdatedAt, &got.DeletedAt), Succeed())
			Expect(t, rows.Err(), Succeed())
			Expect(t, rows.Close(), Succeed())
			Expect(t, got.CreatedAt.Equal(m.CreatedAt.Unwrap()), BeTrue())
			Expect(t, got.UpdatedAt.Equal(m.UpdatedAt.Unwrap()), BeTrue())
			Expect(t, got.DeletedAt.IsZero(), BeTrue())

			m.MarkDeletedAt()
			Expect(t, m.DeletedAt.Nanosecond()%int(time.Millisecond), Equal(0))
			res, err = a.Exec(
				ctx,
				frag.Query(
					"UPDATE t_demo_precise SET f_updated_at = ?, f_deleted_at = ? WHERE f_id = ? AND f_deleted_at = ?",
					m.UpdatedAt,
					m.DeletedAt,
					id,
					defv,
				),
			)
			Expect(t, err, Succeed())
			affected, err := res.RowsAffected()
			Expect(t, err, Succeed())
			Expect(t, affected, Equal(int64(1)))

			rowsDel, err := a.Query(ctx, frag.Query("SELECT f_deleted_at FROM t_demo_precise WHERE f_id = ?", id))
			Expect(t, err, Succeed())
			Expect(t, rowsDel.Next(), BeTrue())
			var rawDel sqltime.Datetime
			Expect(t, rowsDel.Scan(&rawDel), Succeed())
			Expect(t, rowsDel.Err(), Succeed())
			Expect(t, rowsDel.Close(), Succeed())
			Expect(t, rawDel.Equal(m.DeletedAt.Unwrap()), BeTrue())

			rowsActive, err := a.Query(
				ctx,
				frag.Query("SELECT f_id FROM t_demo_precise WHERE f_id = ? AND f_deleted_at = ?", id, defv),
			)
			Expect(t, err, Succeed())
			defer rowsActive.Close()
			Expect(t, rowsActive.Next(), BeFalse())
			Expect(t, rowsActive.Err(), Succeed())
		})
	}
}
