package types_test

import (
	"database/sql/driver"
	"testing"
	"time"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/pkg/types"
	"github.com/xoctopus/sqlx/pkg/types/sqltime"
)

func TestOperationDatetime(t *testing.T) {
	t.Run("Creation", func(t *testing.T) {
		ops := types.CreationDatetime{}

		t.Run("AutoMarked", func(t *testing.T) {
			Expect(t, ops.CreatedAt.IsZero(), BeTrue())
			ops.MarkCreatedAt()
			Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		})
		t.Run("UserMarked", func(t *testing.T) {
			ts := sqltime.AsDatetime(time.Now())
			ops.CreatedAt = ts
			ops.MarkCreatedAt()
			Expect(t, ts.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		})
	})

	t.Run("CreationModification", func(t *testing.T) {
		ops := types.OperationDatetime{}

		t.Run("AutoMarked", func(t *testing.T) {
			Expect(t, ops.CreatedAt.IsZero(), BeTrue())
			Expect(t, ops.UpdatedAt.IsZero(), BeTrue())
			ops.MarkCreatedAt()
			Expect(t, ops.CreatedAt.IsZero(), BeFalse())
			Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		})
		t.Run("UserMarked", func(t *testing.T) {
			old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkCreatedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
		})
		t.Run("UserMarkedCreatedAtOnly", func(t *testing.T) {
			ops := types.OperationDatetime{}
			old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.MarkCreatedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
		})
		t.Run("MarkModifiedAtRefreshesExisting", func(t *testing.T) {
			ops := types.OperationDatetime{}
			old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkModifiedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
		})
	})

	t.Run("CreationModificationDeletion", func(t *testing.T) {
		ops := types.OperationDatetime{}

		Expect(t, ops.DeletedAt.IsZero(), BeTrue())
		ops.MarkDeletedAt()
		Expect(t, ops.DeletedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())

		col, _, defv := ops.SoftDeletion()
		Expect(t, col, Equal("DeletedAt"))
		Expect(t, defv, Equal[driver.Value](sqltime.DatetimeZero))

		t.Run("MarkDeletedAtRefreshesExisting", func(t *testing.T) {
			ops := types.OperationDatetime{}
			old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkDeletedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
		})
	})
}

func TestOperationDatetimePrecise(t *testing.T) {
	t.Run("Creation", func(t *testing.T) {
		ops := types.CreationDatetimeMilli{}

		t.Run("AutoMarked", func(t *testing.T) {
			Expect(t, ops.CreatedAt.IsZero(), BeTrue())
			ops.MarkCreatedAt()
			Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		})
		t.Run("UserMarked", func(t *testing.T) {
			ts := sqltime.AsDatetime(time.Now())
			ops.CreatedAt = ts
			ops.MarkCreatedAt()
			Expect(t, ts.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		})
	})

	t.Run("CreationModification", func(t *testing.T) {
		ops := types.OperationDatetimePrecise{}

		t.Run("AutoMarked", func(t *testing.T) {
			Expect(t, ops.CreatedAt.IsZero(), BeTrue())
			Expect(t, ops.UpdatedAt.IsZero(), BeTrue())
			ops.MarkCreatedAt()
			Expect(t, ops.CreatedAt.IsZero(), BeFalse())
			Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		})
		t.Run("UserMarked", func(t *testing.T) {
			old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkCreatedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
		})
		t.Run("UserMarkedCreatedAtOnly", func(t *testing.T) {
			ops := types.OperationDatetimePrecise{}
			old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.MarkCreatedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
		})
		t.Run("MarkModifiedAtRefreshesExisting", func(t *testing.T) {
			ops := types.OperationDatetimePrecise{}
			old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkModifiedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
		})
	})

	t.Run("CreationModificationDeletion", func(t *testing.T) {
		ops := types.OperationDatetimePrecise{}

		Expect(t, ops.DeletedAt.IsZero(), BeTrue())
		ops.MarkDeletedAt()
		Expect(t, ops.DeletedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())

		col, _, defv := ops.SoftDeletion()
		Expect(t, col, Equal("DeletedAt"))
		Expect(t, defv, Equal[driver.Value](sqltime.DatetimeZero))

		t.Run("MarkDeletedAtRefreshesExisting", func(t *testing.T) {
			ops := types.OperationDatetimePrecise{}
			old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkDeletedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
		})
	})
}
