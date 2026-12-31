package types

import (
	"database/sql/driver"
	"time"

	"github.com/xoctopus/sqlx/pkg/types/sqltime"
)

// CreationTimePrecise holds CreatedAt as a millisecond unix timestamp.
type CreationTimePrecise struct {
	// CreatedAt 创建时间 毫秒时间戳
	CreatedAt sqltime.TimestampMilli `db:"f_created_at,default=0" json:"createdAt"`
}

func (c *CreationTimePrecise) MarkCreatedAt() {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = sqltime.AsTimestampMilli(time.Now().Truncate(time.Millisecond))
	}
}

// CreationModificationTimePrecise adds UpdatedAt to CreationTimePrecise.
type CreationModificationTimePrecise struct {
	CreationTimePrecise
	// UpdatedAt 更新时间 毫秒时间戳
	UpdatedAt sqltime.TimestampMilli `db:"f_updated_at,default=0" json:"updatedAt"`
}

func (cu *CreationModificationTimePrecise) MarkModifiedAt() {
	cu.UpdatedAt = sqltime.AsTimestampMilli(time.Now().Truncate(time.Millisecond))
}

func (cu *CreationModificationTimePrecise) MarkCreatedAt() {
	cu.CreationTimePrecise.MarkCreatedAt()

	if cu.UpdatedAt.IsZero() {
		cu.UpdatedAt = cu.CreatedAt
	}
}

// CreationModificationDeletionTimePrecise adds soft-deletion DeletedAt.
type CreationModificationDeletionTimePrecise struct {
	CreationModificationTimePrecise
	// DeletedAt 删除时间 毫秒时间戳
	DeletedAt sqltime.TimestampMilli `db:"f_deleted_at,default=0" json:"deletedAt,omitzero"`
}

func (cmd CreationModificationDeletionTimePrecise) SoftDeletion() (string, []string, driver.Value) {
	return "DeletedAt", []string{"UpdatedAt"}, int64(0)
}

func (cmd *CreationModificationDeletionTimePrecise) MarkDeletedAt() {
	cmd.MarkModifiedAt()
	cmd.DeletedAt = cmd.UpdatedAt
}

// OperationTimePrecise is an alias of CreationModificationDeletionTimePrecise.
type OperationTimePrecise = CreationModificationDeletionTimePrecise
