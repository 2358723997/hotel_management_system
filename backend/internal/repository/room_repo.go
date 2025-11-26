package repository

import (
	"hotel-management-system/backend/internal/model"
	"gorm.io/gorm"
)

type RoomRepository interface {
	Create(room *model.Room) error
	FindByID(id string) (*model.Room, error)
	FindByPropertyID(propertyID string) ([]model.Room, error)
	FindByRoomTypeID(roomTypeID string) ([]model.Room, error)
	Update(room *model.Room) error
	UpdateStatus(id string, status model.RoomStatus) error
	Delete(id string) error
}

type roomRepository struct {
	db *gorm.DB
}

func NewRoomRepository(db *gorm.DB) RoomRepository {
	return &roomRepository{db: db}
}

func (r *roomRepository) Create(room *model.Room) error {
	return r.db.Create(room).Error
}

func (r *roomRepository) FindByID(id string) (*model.Room, error) {
	var room model.Room
	if err := r.db.Preload("Property").Preload("RoomType").
		First(&room, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &room, nil
}

func (r *roomRepository) FindByPropertyID(propertyID string) ([]model.Room, error) {
	var rooms []model.Room
	if err := r.db.Preload("RoomType").
		Where("property_id = ?", propertyID).
		Order("floor, room_number").
		Find(&rooms).Error; err != nil {
		return nil, err
	}
	return rooms, nil
}

func (r *roomRepository) FindByRoomTypeID(roomTypeID string) ([]model.Room, error) {
	var rooms []model.Room
	if err := r.db.Where("room_type_id = ?", roomTypeID).
		Order("floor, room_number").
		Find(&rooms).Error; err != nil {
		return nil, err
	}
	return rooms, nil
}

func (r *roomRepository) Update(room *model.Room) error {
	return r.db.Save(room).Error
}

func (r *roomRepository) UpdateStatus(id string, status model.RoomStatus) error {
	return r.db.Model(&model.Room{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *roomRepository) Delete(id string) error {
	return r.db.Delete(&model.Room{}, "id = ?", id).Error
}