package model

import (
	"time"
)

type PropertyStatus string

const (
	PropertyStatusActive   PropertyStatus = "active"
	PropertyStatusInactive PropertyStatus = "inactive"
)

type Property struct {
	ID          string         `gorm:"primaryKey;type:char(36)" json:"id"`
	Name        string         `gorm:"size:100;not null" json:"name"`
	Address     string         `gorm:"size:200" json:"address"`
	Phone       string         `gorm:"size:20" json:"phone"`
	Description string         `gorm:"type:text" json:"description"`
	Status      PropertyStatus `gorm:"type:enum('active','inactive');default:'active'" json:"status"`
	CreatedTime time.Time      `gorm:"autoCreateTime" json:"created_time"`
	UpdatedTime time.Time      `gorm:"autoUpdateTime" json:"updated_time"`
}

func (Property) TableName() string {
	return "properties"
}