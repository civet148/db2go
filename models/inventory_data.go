package models

import (
	"github.com/civet148/sqlca/v3"
	"time"
)

const TableNameInventoryData = "inventory_data"

const (
	InventoryDataColumn_Id           = "id"
	InventoryDataColumn_CreatedAt    = "created_at"
	InventoryDataColumn_UpdatedAt    = "updated_at"
	InventoryDataColumn_IsFrozen     = "is_frozen"
	InventoryDataColumn_Name         = "name"
	InventoryDataColumn_SerialNo     = "serial_no"
	InventoryDataColumn_Quantity     = "quantity"
	InventoryDataColumn_Price        = "price"
	InventoryDataColumn_Location     = "location"
	InventoryDataColumn_ProductExtra = "product_extra"
	InventoryDataColumn_CreateId     = "create_id"
	InventoryDataColumn_CreateName   = "create_name"
	InventoryDataColumn_UpdateId     = "update_id"
	InventoryDataColumn_UpdateName   = "update_name"
)

type InventoryData struct {
	Id           uint64        `json:"id" gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement;not null;" db:"id"`
	CreatedAt    time.Time     `json:"created_at" gorm:"column:created_at;type:timestamp;autoCreateTime;index:idx_inventory_data_created_at,priority:1;default:CURRENT_TIMESTAMP;not null;" sqlca:"readonly" db:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at" gorm:"column:updated_at;type:timestamp;autoUpdateTime;index:idx_inventory_data_updated_at,priority:1;default:CURRENT_TIMESTAMP;not null;" sqlca:"readonly" db:"updated_at"`
	IsFrozen     int8          `json:"is_frozen" gorm:"column:is_frozen;type:tinyint(1);default:0;null;" sqlca:"nullable" db:"is_frozen"`
	Name         string        `json:"name" gorm:"column:name;type:varchar(255);null;comment:产品：名称；不能为空;" sqlca:"nullable" db:"name"`                                       //产品：名称；不能为空
	SerialNo     string        `json:"serial_no" gorm:"column:serial_no;type:varchar(64);index:i_serial_no,priority:1;null;comment:产品序列号;" sqlca:"nullable" db:"serial_no"` //产品序列号
	Quantity     sqlca.Decimal `json:"quantity" gorm:"column:quantity;type:decimal(16,3);default:0.000;null;" sqlca:"nullable" db:"quantity"`
	Price        sqlca.Decimal `json:"price" gorm:"column:price;type:decimal(16,2);default:0.00;null;" sqlca:"nullable" db:"price"`
	Location     sqlca.Point   `json:"location" gorm:"column:location;type:point;null;" sqlca:"nullable" db:"location"`
	ProductExtra any           `json:"product_extra" gorm:"column:product_extra;type:json;serializer:json;null;" sqlca:"nullable" db:"product_extra"`
	CreateId     uint64        `json:"create_id" gorm:"column:create_id;type:bigint unsigned;default:0;null;" sqlca:"nullable" db:"create_id"`
	CreateName   string        `json:"create_name" gorm:"column:create_name;type:varchar(64);null;" sqlca:"nullable" db:"create_name"`
	UpdateId     uint64        `json:"update_id" gorm:"column:update_id;type:bigint unsigned;default:0;null;" sqlca:"nullable" db:"update_id"`
	UpdateName   string        `json:"update_name" gorm:"column:update_name;type:varchar(64);null;" sqlca:"nullable" db:"update_name"`
}

func (do InventoryData) DatabaseName() string { return "test" }

func (do InventoryData) TableName() string { return TableNameInventoryData }

func (do InventoryData) GetId() uint64 { return do.Id }

func (do InventoryData) GetCreatedAt() time.Time { return do.CreatedAt }

func (do InventoryData) GetUpdatedAt() time.Time { return do.UpdatedAt }

func (do InventoryData) GetIsFrozen() int8 { return do.IsFrozen }

func (do InventoryData) GetName() string { return do.Name }

func (do InventoryData) GetSerialNo() string { return do.SerialNo }

func (do InventoryData) GetQuantity() sqlca.Decimal { return do.Quantity }

func (do InventoryData) GetPrice() sqlca.Decimal { return do.Price }

func (do InventoryData) GetLocation() sqlca.Point { return do.Location }

func (do InventoryData) GetProductExtra() any { return do.ProductExtra }

func (do InventoryData) GetCreateId() uint64 { return do.CreateId }

func (do InventoryData) GetCreateName() string { return do.CreateName }

func (do InventoryData) GetUpdateId() uint64 { return do.UpdateId }

func (do InventoryData) GetUpdateName() string { return do.UpdateName }
