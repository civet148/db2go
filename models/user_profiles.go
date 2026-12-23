package models

import (
	"time"
)

const TableNameUserProfiles = "user_profiles"

const (
	UserProfilesColumn_Id        = "id"
	UserProfilesColumn_CreatedAt = "created_at"
	UserProfilesColumn_UpdatedAt = "updated_at"
	UserProfilesColumn_UserId    = "user_id"
	UserProfilesColumn_Avatar    = "avatar"
	UserProfilesColumn_Address   = "address"
)

type UserProfile struct {
	Id        uint64    `json:"id" gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement;not null;" db:"id"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;type:timestamp;autoCreateTime;index:idx_user_profiles_created_at,priority:1;default:CURRENT_TIMESTAMP;not null;" sqlca:"readonly" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;type:timestamp;autoUpdateTime;index:idx_user_profiles_updated_at,priority:1;default:CURRENT_TIMESTAMP;not null;" sqlca:"readonly" db:"updated_at"`
	UserId    uint64    `json:"user_id" gorm:"column:user_id;type:bigint unsigned;uniqueIndex:idx_user_profiles_user_id,priority:1;null;" sqlca:"nullable" db:"user_id"`
	Avatar    string    `json:"avatar" gorm:"column:avatar;type:varchar(512);null;" sqlca:"nullable" db:"avatar"`
	Address   string    `json:"address" gorm:"column:address;type:varchar(128);null;" sqlca:"nullable" db:"address"`
}

func (do UserProfile) DatabaseName() string { return "test" }

func (do UserProfile) TableName() string { return TableNameUserProfiles }

func (do UserProfile) GetId() uint64 { return do.Id }

func (do UserProfile) GetCreatedAt() time.Time { return do.CreatedAt }

func (do UserProfile) GetUpdatedAt() time.Time { return do.UpdatedAt }

func (do UserProfile) GetUserId() uint64 { return do.UserId }

func (do UserProfile) GetAvatar() string { return do.Avatar }

func (do UserProfile) GetAddress() string { return do.Address }
