package types_test

import (
	"database/sql/driver"
	"testing"
	"time"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/pkg/types"
	"github.com/xoctopus/sqlx/pkg/types/sqltime"
)

func TestOperationTimestamp(t *testing.T) {
	t.Run("Creation", func(t *testing.T) {
		ops := types.CreationTime{}

		t.Run("AutoMarked", func(t *testing.T) {
			Expect(t, ops.CreatedAt.IsZero(), BeTrue())
			ops.MarkCreatedAt()
			Expect(t, ops.CreatedAt.IsZero(), BeFalse())
			Expect(t, ops.CreatedAt.Nanosecond(), Equal(0))
		})
		t.Run("UserMarked", func(t *testing.T) {
			ts := sqltime.AsTimestamp(time.Now())
			ops.CreatedAt = ts
			ops.MarkCreatedAt()
			Expect(t, ts.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		})
	})

	t.Run("CreationModification", func(t *testing.T) {
		ops := types.OperationTime{}

		t.Run("AutoMarked", func(t *testing.T) {
			Expect(t, ops.CreatedAt.IsZero(), BeTrue())
			Expect(t, ops.UpdatedAt.IsZero(), BeTrue())
			ops.MarkCreatedAt()
			Expect(t, ops.CreatedAt.IsZero(), BeFalse())
			Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		})
		t.Run("UserMarked", func(t *testing.T) {
			old := sqltime.AsTimestamp(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkCreatedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
		})
		t.Run("UserMarkedCreatedAtOnly", func(t *testing.T) {
			ops := types.OperationTime{}
			old := sqltime.AsTimestamp(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.MarkCreatedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
		})
		t.Run("MarkModifiedAtRefreshesExisting", func(t *testing.T) {
			ops := types.OperationTime{}
			old := sqltime.AsTimestamp(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkModifiedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Nanosecond(), Equal(0))
		})
	})

	t.Run("CreationModificationDeletion", func(t *testing.T) {
		ops := types.OperationTime{}

		Expect(t, ops.DeletedAt.IsZero(), BeTrue())
		ops.MarkDeletedAt()
		Expect(t, ops.DeletedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())

		col, _, defv := ops.SoftDeletion()
		Expect(t, col, Equal("DeletedAt"))
		Expect(t, defv, Equal[driver.Value](int64(0)))

		t.Run("MarkDeletedAtRefreshesExisting", func(t *testing.T) {
			ops := types.OperationTime{}
			old := sqltime.AsTimestamp(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkDeletedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
		})
	})
}

func TestOperationTimestampPrecise(t *testing.T) {
	t.Run("Creation", func(t *testing.T) {
		ops := types.CreationTimePrecise{}

		t.Run("AutoMarked", func(t *testing.T) {
			Expect(t, ops.CreatedAt.IsZero(), BeTrue())
			ops.MarkCreatedAt()
			Expect(t, ops.CreatedAt.IsZero(), BeFalse())
			Expect(t, ops.CreatedAt.Nanosecond()%int(time.Millisecond), Equal(0))
		})
		t.Run("UserMarked", func(t *testing.T) {
			ts := sqltime.AsTimestampMilli(time.Now())
			ops.CreatedAt = ts
			ops.MarkCreatedAt()
			Expect(t, ts.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		})
	})

	t.Run("CreationModification", func(t *testing.T) {
		ops := types.OperationTimePrecise{}

		t.Run("AutoMarked", func(t *testing.T) {
			Expect(t, ops.CreatedAt.IsZero(), BeTrue())
			Expect(t, ops.UpdatedAt.IsZero(), BeTrue())
			ops.MarkCreatedAt()
			Expect(t, ops.CreatedAt.IsZero(), BeFalse())
			Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		})
		t.Run("UserMarked", func(t *testing.T) {
			old := sqltime.AsTimestampMilli(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkCreatedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
		})
		t.Run("UserMarkedCreatedAtOnly", func(t *testing.T) {
			ops := types.OperationTimePrecise{}
			old := sqltime.AsTimestampMilli(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.MarkCreatedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
		})
		t.Run("MarkModifiedAtRefreshesExisting", func(t *testing.T) {
			ops := types.OperationTimePrecise{}
			old := sqltime.AsTimestampMilli(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkModifiedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Nanosecond()%int(time.Millisecond), Equal(0))
		})
	})

	t.Run("CreationModificationDeletion", func(t *testing.T) {
		ops := types.OperationTimePrecise{}

		Expect(t, ops.DeletedAt.IsZero(), BeTrue())
		ops.MarkDeletedAt()
		Expect(t, ops.DeletedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())

		col, _, defv := ops.SoftDeletion()
		Expect(t, col, Equal("DeletedAt"))
		Expect(t, defv, Equal[driver.Value](int64(0)))

		t.Run("MarkDeletedAtRefreshesExisting", func(t *testing.T) {
			ops := types.OperationTimePrecise{}
			old := sqltime.AsTimestampMilli(time.Now().Add(-time.Hour))
			ops.CreatedAt = old
			ops.UpdatedAt = old
			ops.MarkDeletedAt()
			Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
			Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
		})
	})
}
