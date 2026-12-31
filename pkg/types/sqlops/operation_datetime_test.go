package sqlops_test

import (
	"database/sql/driver"
	"encoding/json"
	"strings"
	"testing"
	"time"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/pkg/types/sqlops"
	"github.com/xoctopus/sqlx/pkg/types/sqltime"
)

func TestCreationDatetime(t *testing.T) {
	t.Run("AutoMarked", func(t *testing.T) {
		ops := sqlops.CreationDatetime{}
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		ops.MarkCreatedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		Expect(t, ops.CreatedAt.Nanosecond(), Equal(0))
	})

	t.Run("UserMarked", func(t *testing.T) {
		ops := sqlops.CreationDatetime{}
		ts := sqltime.AsDatetime(time.Now())
		ops.CreatedAt = ts
		ops.MarkCreatedAt()
		Expect(t, ts.Equal(ops.CreatedAt.Unwrap()), BeTrue())
	})
}

func TestCreationModificationDatetime(t *testing.T) {
	t.Run("AutoMarked", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetime{}
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		Expect(t, ops.UpdatedAt.IsZero(), BeTrue())

		ops.MarkCreatedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.CreatedAt.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("UserMarked", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetime{}
		old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkCreatedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("UserMarkedCreatedAtOnly", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetime{}
		old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
		ops.CreatedAt = old

		ops.MarkCreatedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("MarkModifiedAtRefreshesExisting", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetime{}
		old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkModifiedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
	})

	t.Run("MarkModifiedAtOnly", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetime{}
		ops.MarkModifiedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Nanosecond(), Equal(0))
	})
}

func TestCreationModificationDeletionDatetime(t *testing.T) {
	t.Run("MarkDeletedAt", func(t *testing.T) {
		ops := sqlops.OperationDatetime{}
		Expect(t, ops.DeletedAt.IsZero(), BeTrue())

		ops.MarkDeletedAt()
		Expect(t, ops.DeletedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
	})

	t.Run("MarkDeletedAtRefreshesExisting", func(t *testing.T) {
		ops := sqlops.OperationDatetime{}
		old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkDeletedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
	})

	t.Run("SoftDeletion", func(t *testing.T) {
		ops := sqlops.OperationDatetime{}
		col, with, defv := ops.SoftDeletion()
		Expect(t, col, Equal("DeletedAt"))
		Expect(t, with, Equal([]string{"UpdatedAt"}))
		Expect(t, defv, Equal[driver.Value](sqltime.DatetimeEpoch))
		data, err := json.Marshal(ops)
		Expect(t, err, Succeed())
		Expect(t, strings.Contains(string(data), "deletedAt"), BeFalse())
	})
}

func TestCreationDatetimeMilli(t *testing.T) {
	t.Run("AutoMarked", func(t *testing.T) {
		ops := sqlops.CreationDatetimeMilli{}
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		ops.MarkCreatedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		Expect(t, ops.CreatedAt.Nanosecond()%int(time.Millisecond), Equal(0))
	})

	t.Run("UserMarked", func(t *testing.T) {
		ops := sqlops.CreationDatetimeMilli{}
		ts := sqltime.AsDatetime(time.Now())
		ops.CreatedAt = ts
		ops.MarkCreatedAt()
		Expect(t, ts.Equal(ops.CreatedAt.Unwrap()), BeTrue())
	})
}

func TestCreationModificationDatetimePrecise(t *testing.T) {
	t.Run("AutoMarked", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetimePrecise{}
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		Expect(t, ops.UpdatedAt.IsZero(), BeTrue())

		ops.MarkCreatedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.CreatedAt.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("UserMarked", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetimePrecise{}
		old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkCreatedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("UserMarkedCreatedAtOnly", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetimePrecise{}
		old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
		ops.CreatedAt = old

		ops.MarkCreatedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, old.Equal(ops.UpdatedAt.Unwrap()), BeTrue())
	})

	t.Run("MarkModifiedAtRefreshesExisting", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetimePrecise{}
		old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkModifiedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
	})

	t.Run("MarkModifiedAtOnly", func(t *testing.T) {
		ops := sqlops.CreationModificationDatetimePrecise{}
		ops.MarkModifiedAt()
		Expect(t, ops.CreatedAt.IsZero(), BeTrue())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Nanosecond()%int(time.Millisecond), Equal(0))
	})
}

func TestCreationModificationDeletionDatetimePrecise(t *testing.T) {
	t.Run("MarkDeletedAt", func(t *testing.T) {
		ops := sqlops.OperationDatetimePrecise{}
		Expect(t, ops.DeletedAt.IsZero(), BeTrue())

		ops.MarkDeletedAt()
		Expect(t, ops.DeletedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.IsZero(), BeFalse())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
	})

	t.Run("MarkDeletedAtRefreshesExisting", func(t *testing.T) {
		ops := sqlops.OperationDatetimePrecise{}
		old := sqltime.AsDatetime(time.Now().Add(-time.Hour))
		ops.CreatedAt = old
		ops.UpdatedAt = old

		ops.MarkDeletedAt()
		Expect(t, old.Equal(ops.CreatedAt.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Unwrap().After(old.Unwrap()), BeTrue())
		Expect(t, ops.UpdatedAt.Equal(ops.DeletedAt.Unwrap()), BeTrue())
	})

	t.Run("SoftDeletion", func(t *testing.T) {
		ops := sqlops.OperationDatetimePrecise{}
		col, with, defv := ops.SoftDeletion()
		Expect(t, col, Equal("DeletedAt"))
		Expect(t, with, Equal([]string{"UpdatedAt"}))
		Expect(t, defv, Equal[driver.Value](sqltime.DatetimeEpochPrecision))
		data, err := json.Marshal(ops)
		Expect(t, err, Succeed())
		Expect(t, strings.Contains(string(data), "deletedAt"), BeFalse())
	})
}
