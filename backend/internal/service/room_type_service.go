package service

import (
	"errors"
	"hotel-management-system/backend/internal/model"
	"hotel-management-system/backend/internal/repository"
)

type RoomTypeService interface {
	CreateRoomType(roomType *model.RoomType) error
	GetRoomType(id string) (*model.RoomType, error)
	GetRoomTypesByProperty(propertyID string) ([]model.RoomType, error)
	UpdateRoomType(roomType *model.RoomType) error
	DeleteRoomType(id string) error
}

type roomTypeService struct {
	repo repository.RoomTypeRepository
}

func NewRoomTypeService(repo repository.RoomTypeRepository) RoomTypeService {
	return &roomTypeService{repo: repo}
}

func (s *roomTypeService) CreateRoomType(roomType *model.RoomType) error {
	if roomType.Name == "" {
		return errors.New("room type name is required")
	}

	if roomType.PropertyID == "" {
		return errors.New("property ID is required")
	}

	if roomType.BasePrice <= 0 {
		return errors.New("base price must be greater than 0")
	}

	return s.repo.Create(roomType)
}

func (s *roomTypeService) GetRoomType(id string) (*model.RoomType, error) {
	if id == "" {
		return nil, errors.New("room type ID is required")
	}

	return s.repo.FindByID(id)
}

func (s *roomTypeService) GetRoomTypesByProperty(propertyID string) ([]model.RoomType, error) {
	if propertyID == "" {
		return nil, errors.New("property ID is required")
	}

	return s.repo.FindByPropertyID(propertyID)
}

func (s *roomTypeService) UpdateRoomType(roomType *model.RoomType) error {
	if roomType.ID == "" {
		return errors.New("room type ID is required")
	}

	if roomType.Name == "" {
		return errors.New("room type name is required")
	}

	if roomType.BasePrice <= 0 {
		return errors.New("base price must be greater than 0")
	}

	return s.repo.Update(roomType)
}

func (s *roomTypeService) DeleteRoomType(id string) error {
	if id == "" {
		return errors.New("room type ID is required")
	}

	return s.repo.Delete(id)
}