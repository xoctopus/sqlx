package types

import (
	"database/sql/driver"
	"time"

	"github.com/xoctopus/sqlx/pkg/types/sqltime"
)

// CreationDatetimeMilli holds CreatedAt as a millisecond-precision datetime.
type CreationDatetimeMilli struct {
	// CreatedAt 创建日期时间(毫秒)
	CreatedAt sqltime.Datetime `db:"f_created_at,precision=3,default=CURRENT_TIMESTAMP(3)" json:"createdAt"`
}

func (c *CreationDatetimeMilli) MarkCreatedAt() {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = sqltime.AsDatetime(time.Now().Truncate(time.Millisecond))
	}
}

// CreationModificationDatetimePrecise adds UpdatedAt to CreationDatetimeMilli.
type CreationModificationDatetimePrecise struct {
	CreationDatetimeMilli
	// UpdatedAt 更新日期时间(毫秒)
	UpdatedAt sqltime.Datetime `db:"f_updated_at,precision=3,default=CURRENT_TIMESTAMP(3),onupdate=CURRENT_TIMESTAMP(3)" json:"updatedAt"`
}

func (cu *CreationModificationDatetimePrecise) MarkCreatedAt() {
	cu.CreationDatetimeMilli.MarkCreatedAt()
	if cu.UpdatedAt.IsZero() {
		cu.UpdatedAt = cu.CreatedAt
	}
}

func (cu *CreationModificationDatetimePrecise) MarkModifiedAt() {
	cu.UpdatedAt = sqltime.AsDatetime(time.Now().Truncate(time.Millisecond))
}

// CreationModificationDeletionDatetimePrecise adds soft-deletion DeletedAt.
type CreationModificationDeletionDatetimePrecise struct {
	CreationModificationDatetimePrecise
	// DeletedAt 删除日期时间(毫秒)
	DeletedAt sqltime.Datetime `db:"f_deleted_at,precision=3,default='1970-01-01 00:00:00.000'" json:"deletedAt,omitzero"`
}

func (cud CreationModificationDeletionDatetimePrecise) SoftDeletion() (string, []string, driver.Value) {
	return "DeletedAt", []string{"UpdatedAt"}, sqltime.DatetimeEpochPrecision
}

func (cud *CreationModificationDeletionDatetimePrecise) MarkDeletedAt() {
	cud.MarkModifiedAt()
	cud.DeletedAt = cud.UpdatedAt
}

type (
	// OperationDatetimePrecise is an alias of the full create/modify/delete datetime embed.
	OperationDatetimePrecise = CreationModificationDeletionDatetimePrecise
)
