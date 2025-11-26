package model

import (
	"time"

	"gorm.io/datatypes"
)

type RoomStatus string

const (
	RoomStatusAvailable   RoomStatus = "available"
	RoomStatusBooked      RoomStatus = "booked"
	RoomStatusOccupied    RoomStatus = "occupied"
	RoomStatusMaintenance RoomStatus = "maintenance"
)

type Room struct {
	ID          string         `gorm:"primaryKey;type:char(36)" json:"id"`
	PropertyID  string         `gorm:"type:char(36);not null;index" json:"property_id"`
	RoomTypeID  string         `gorm:"type:char(36);not null;index" json:"room_type_id"`
	RoomNumber  string         `gorm:"size:10;not null" json:"room_number"`
	Floor       string         `gorm:"size:10" json:"floor"`
	Status      RoomStatus     `gorm:"type:enum('available','booked','occupied','maintenance');default:'available'" json:"status"`
	Images      datatypes.JSON `gorm:"type:json" json:"images"`
	CreatedTime time.Time      `gorm:"autoCreateTime" json:"created_time"`

	// 关联关系
	Property Property `gorm:"foreignKey:PropertyID" json:"property,omitempty"`
	RoomType RoomType `gorm:"foreignKey:RoomTypeID" json:"room_type,omitempty"`
}

func (Room) TableName() string {
	return "rooms"
}