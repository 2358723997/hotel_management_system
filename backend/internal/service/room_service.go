package service

import (
	"errors"
	"hotel-management-system/backend/internal/model"
	"hotel-management-system/backend/internal/repository"
)

type RoomService interface {
	CreateRoom(room *model.Room) error
	GetRoom(id string) (*model.Room, error)
	GetRoomsByProperty(propertyID string) ([]model.Room, error)
	GetRoomsByRoomType(roomTypeID string) ([]model.Room, error)
	UpdateRoom(room *model.Room) error
	UpdateRoomStatus(id string, status model.RoomStatus) error
	DeleteRoom(id string) error
}

type roomService struct {
	repo repository.RoomRepository
}

func NewRoomService(repo repository.RoomRepository) RoomService {
	return &roomService{repo: repo}
}

func (s *roomService) CreateRoom(room *model.Room) error {
	if room.RoomNumber == "" {
		return errors.New("room number is required")
	}

	if room.PropertyID == "" {
		return errors.New("property ID is required")
	}

	if room.RoomTypeID == "" {
		return errors.New("room type ID is required")
	}

	return s.repo.Create(room)
}

func (s *roomService) GetRoom(id string) (*model.Room, error) {
	if id == "" {
		return nil, errors.New("room ID is required")
	}

	return s.repo.FindByID(id)
}

func (s *roomService) GetRoomsByProperty(propertyID string) ([]model.Room, error) {
	if propertyID == "" {
		return nil, errors.New("property ID is required")
	}

	return s.repo.FindByPropertyID(propertyID)
}

func (s *roomService) GetRoomsByRoomType(roomTypeID string) ([]model.Room, error) {
	if roomTypeID == "" {
		return nil, errors.New("room type ID is required")
	}

	return s.repo.FindByRoomTypeID(roomTypeID)
}

func (s *roomService) UpdateRoom(room *model.Room) error {
	if room.ID == "" {
		return errors.New("room ID is required")
	}

	if room.RoomNumber == "" {
		return errors.New("room number is required")
	}

	return s.repo.Update(room)
}

func (s *roomService) UpdateRoomStatus(id string, status model.RoomStatus) error {
	if id == "" {
		return errors.New("room ID is required")
	}

	if !isValidRoomStatus(status) {
		return errors.New("invalid room status")
	}

	return s.repo.UpdateStatus(id, status)
}

func (s *roomService) DeleteRoom(id string) error {
	if id == "" {
		return errors.New("room ID is required")
	}

	return s.repo.Delete(id)
}

func isValidRoomStatus(status model.RoomStatus) bool {
	switch status {
	case model.RoomStatusAvailable, model.RoomStatusBooked,
		model.RoomStatusOccupied, model.RoomStatusMaintenance:
		return true
	default:
		return false
	}
}