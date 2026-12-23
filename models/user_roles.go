package models

import (
	"time"
)

const TableNameUserRoles = "user_roles"

const (
	UserRolesColumn_UserId    = "user_id"
	UserRolesColumn_RoleId    = "role_id"
	UserRolesColumn_CreatedAt = "created_at"
	UserRolesColumn_UpdatedAt = "updated_at"
)

type UserRole struct {
	UserId    uint64    `json:"user_id" gorm:"column:user_id;type:bigint unsigned;primaryKey;index:fk_user_roles_user,priority:1;index:i_user,priority:1;default:0;not null;" db:"user_id"`
	RoleId    uint64    `json:"role_id" gorm:"column:role_id;type:bigint unsigned;primaryKey;index:fk_user_roles_role,priority:1;index:i_role,priority:1;default:0;not null;" db:"role_id"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;type:timestamp;autoCreateTime;index:idx_user_roles_created_at,priority:1;default:CURRENT_TIMESTAMP;not null;" sqlca:"readonly" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;type:timestamp;autoUpdateTime;index:idx_user_roles_updated_at,priority:1;default:CURRENT_TIMESTAMP;not null;" sqlca:"readonly" db:"updated_at"`
}

func (do UserRole) DatabaseName() string { return "test" }

func (do UserRole) TableName() string { return TableNameUserRoles }

func (do UserRole) GetUserId() uint64 { return do.UserId }

func (do UserRole) GetRoleId() uint64 { return do.RoleId }

func (do UserRole) GetCreatedAt() time.Time { return do.CreatedAt }

func (do UserRole) GetUpdatedAt() time.Time { return do.UpdatedAt }
