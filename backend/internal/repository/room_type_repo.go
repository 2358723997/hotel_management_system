package repository

import (
	"hotel-management-system/backend/internal/model"
	"gorm.io/gorm"
)

type RoomTypeRepository interface {
	Create(roomType *model.RoomType) error
	FindByID(id string) (*model.RoomType, error)
	FindByPropertyID(propertyID string) ([]model.RoomType, error)
	Update(roomType *model.RoomType) error
	Delete(id string) error
}

type roomTypeRepository struct {
	db *gorm.DB
}

func NewRoomTypeRepository(db *gorm.DB) RoomTypeRepository {
	return &roomTypeRepository{db: db}
}

func (r *roomTypeRepository) Create(roomType *model.RoomType) error {
	return r.db.Create(roomType).Error
}

func (r *roomTypeRepository) FindByID(id string) (*model.RoomType, error) {
	var roomType model.RoomType
	if err := r.db.Preload("Property").First(&roomType, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &roomType, nil
}

func (r *roomTypeRepository) FindByPropertyID(propertyID string) ([]model.RoomType, error) {
	var roomTypes []model.RoomType
	if err := r.db.Where("property_id = ?", propertyID).
		Order("created_time DESC").
		Find(&roomTypes).Error; err != nil {
		return nil, err
	}
	return roomTypes, nil
}

func (r *roomTypeRepository) Update(roomType *model.RoomType) error {
	return r.db.Save(roomType).Error
}

func (r *roomTypeRepository) Delete(id string) error {
	return r.db.Delete(&model.RoomType{}, "id = ?", id).Error
}