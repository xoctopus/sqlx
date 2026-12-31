package models_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/example/enums"
	"github.com/xoctopus/sqlx/example/models"
	"github.com/xoctopus/sqlx/hack"
	"github.com/xoctopus/sqlx/internal/sql/adaptor"
	"github.com/xoctopus/sqlx/pkg/frag"
	"github.com/xoctopus/sqlx/pkg/session"
	"github.com/xoctopus/sqlx/pkg/types"
)

type stubExecResult struct {
	id  int64
	err error
}

func (r stubExecResult) LastInsertId() (int64, error) { return r.id, r.err }

func (r stubExecResult) RowsAffected() (int64, error) { return 1, nil }

type stubAdaptor struct {
	adaptor.Adaptor
	res sql.Result
	err error
}

func (a stubAdaptor) Exec(context.Context, frag.Fragment) (sql.Result, error) {
	return a.res, a.err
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
				RelUser: models.RelUser{UserID: 1001},
				UserMeta: models.UserMeta{
					Username: "alice",
					Email:    "alice@example.com",
					Phone:    "123",
				},
				UserState: models.UserState{Status: enums.USER_STATUS__ACTIVITY},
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
				RelOrder:      models.RelOrder{OrderID: 1001},
				RelShipmentNo: models.RelShipmentNo{TrackingNo: "TRK-1001"},
				ShipmentMeta:  models.ShipmentMeta{Carrier: "sf"},
				ShipmentState: models.ShipmentState{Status: enums.SHIPMENT_STATUS__CREATED},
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
