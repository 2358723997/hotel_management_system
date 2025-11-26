package model

import (
	"time"

	"gorm.io/datatypes"
)

type RoomType struct {
	ID          string         `gorm:"primaryKey;type:char(36)" json:"id"`
	PropertyID  string         `gorm:"type:char(36);not null;index" json:"property_id"`
	Name        string         `gorm:"size:50;not null" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	BedType     string         `gorm:"size:20" json:"bed_type"`
	BedCount    int            `gorm:"default:1" json:"bed_count"`
	MaxGuests   int            `gorm:"default:2" json:"max_guests"`
	Area        float64        `gorm:"type:decimal(10,2)" json:"area"`
	BasePrice   float64        `gorm:"type:decimal(10,2);not null" json:"base_price"`
	Amenities   datatypes.JSON `gorm:"type:json" json:"amenities"`
	CreatedTime time.Time      `gorm:"autoCreateTime" json:"created_time"`

	// 关联关系
	Property Property `gorm:"foreignKey:PropertyID" json:"property,omitempty"`
}

func (RoomType) TableName() string {
	return "room_types"
}