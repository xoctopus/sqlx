package sqlops_test

import (
	"database/sql/driver"
	"testing"
	"time"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/pkg/types/sqlops"
	"github.com/xoctopus/sqlx/pkg/types/sqltime"
)

func TestCreationTime(t *testing.T) {
	t.Run("AutoMarked", func(t *testing.T) {
		ops := sqlops.CreationTime{}
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		ops.MarkCreatedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		Expect(t, ops.CreatedAt.Nanosecond(), Equal(0))
	})

	t.Run("UserMarked", func(t *testing.T) {
		ops := sqlops.CreationTime{}
		ts := sqltime.AsTimestamp(time.Now())
		ops.CreatedAt = ts
		ops.MarkCreatedAt()
		Expect(t, ts.Equal(ops.CreatedAt.Unwrap()), BeTrue())
	})
}

func TestCreationModificationTime(t *testing.T) {
	t.Run("AutoMarked", func(t *testing.T) {
		ops := sqlops.CreationModificationTime{}
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		Expect(t, ops.UpdatedAt.IsZero(), BeTrue())

		ops.MarkCreatedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.CreatedAt.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("UserMarked", func(t *testing.T) {
		ops := sqlops.CreationModificationTime{}
		old := sqltime.AsTimestamp(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkCreatedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("UserMarkedCreatedAtOnly", func(t *testing.T) {
		ops := sqlops.CreationModificationTime{}
		old := sqltime.AsTimestamp(time.Now().Add(-time.Hour))
		ops.CreatedAt = old

		ops.MarkCreatedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("MarkModifiedAtRefreshesExisting", func(t *testing.T) {
		ops := sqlops.CreationModificationTime{}
		old := sqltime.AsTimestamp(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkModifiedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
	})

	t.Run("MarkModifiedAtOnly", func(t *testing.T) {
		ops := sqlops.CreationModificationTime{}
		ops.MarkModifiedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Nanosecond(), Equal(0))
	})
}

func TestCreationModificationDeletionTime(t *testing.T) {
	t.Run("MarkDeletedAt", func(t *testing.T) {
		ops := sqlops.OperationTime{}
		Expect(t, ops.DeletedAt.IsZero(), BeTrue())

		ops.MarkDeletedAt()
		Expect(t, ops.DeletedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
	})

	t.Run("MarkDeletedAtRefreshesExisting", func(t *testing.T) {
		ops := sqlops.OperationTime{}
		old := sqltime.AsTimestamp(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkDeletedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
	})

	t.Run("SoftDeletion", func(t *testing.T) {
		ops := sqlops.OperationTime{}
		col, with, defv := ops.SoftDeletion()
		Expect(t, col, Equal("DeletedAt"))
		Expect(t, with, Equal([]string{"UpdatedAt"}))
		Expect(t, defv, Equal[driver.Value](int64(0)))
	})
}

func TestCreationTimePrecise(t *testing.T) {
	t.Run("AutoMarked", func(t *testing.T) {
		ops := sqlops.CreationTimePrecise{}
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		ops.MarkCreatedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		Expect(t, ops.CreatedAt.Nanosecond()%int(time.Millisecond), Equal(0))
	})

	t.Run("UserMarked", func(t *testing.T) {
		ops := sqlops.CreationTimePrecise{}
		ts := sqltime.AsTimestampMilli(time.Now())
		ops.CreatedAt = ts
		ops.MarkCreatedAt()
		Expect(t, ts.Equal(ops.CreatedAt.Unwrap()), BeTrue())
	})
}

func TestCreationModificationTimePrecise(t *testing.T) {
	t.Run("AutoMarked", func(t *testing.T) {
		ops := sqlops.CreationModificationTimePrecise{}
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		Expect(t, ops.UpdatedAt.IsZero(), BeTrue())

		ops.MarkCreatedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.CreatedAt.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("UserMarked", func(t *testing.T) {
		ops := sqlops.CreationModificationTimePrecise{}
		old := sqltime.AsTimestampMilli(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkCreatedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("UserMarkedCreatedAtOnly", func(t *testing.T) {
		ops := sqlops.CreationModificationTimePrecise{}
		old := sqltime.AsTimestampMilli(time.Now().Add(-time.Hour))
		ops.CreatedAt = old

		ops.MarkCreatedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("MarkModifiedAtRefreshesExisting", func(t *testing.T) {
		ops := sqlops.CreationModificationTimePrecise{}
		old := sqltime.AsTimestampMilli(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkModifiedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
	})

	t.Run("MarkModifiedAtOnly", func(t *testing.T) {
		ops := sqlops.CreationModificationTimePrecise{}
		ops.MarkModifiedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Nanosecond()%int(time.Millisecond), Equal(0))
	})
}

func TestCreationModificationDeletionTimePrecise(t *testing.T) {
	t.Run("MarkDeletedAt", func(t *testing.T) {
		ops := sqlops.OperationTimePrecise{}
		Expect(t, ops.DeletedAt.IsZero(), BeTrue())

		ops.MarkDeletedAt()
		Expect(t, ops.DeletedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
	})

	t.Run("MarkDeletedAtRefreshesExisting", func(t *testing.T) {
		ops := sqlops.OperationTimePrecise{}
		old := sqltime.AsTimestampMilli(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkDeletedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
	})

	t.Run("SoftDeletion", func(t *testing.T) {
		ops := sqlops.OperationTimePrecise{}
		col, with, defv := ops.SoftDeletion()
		Expect(t, col, Equal("DeletedAt"))
		Expect(t, with, Equal([]string{"UpdatedAt"}))
		Expect(t, defv, Equal[driver.Value](int64(0)))
	})
}
