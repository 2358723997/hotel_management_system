package service

import (
	"errors"
	"hotel-management-system/backend/internal/model"
	"hotel-management-system/backend/internal/repository"
)

type PropertyService interface {
	CreateProperty(property *model.Property) error
	GetProperty(id string) (*model.Property, error)
	GetAllProperties() ([]model.Property, error)
	UpdateProperty(property *model.Property) error
	DeleteProperty(id string) error
}

type propertyService struct {
	repo repository.PropertyRepository
}

func NewPropertyService(repo repository.PropertyRepository) PropertyService {
	return &propertyService{repo: repo}
}

func (s *propertyService) CreateProperty(property *model.Property) error {
	if property.Name == "" {
		return errors.New("property name is required")
	}

	return s.repo.Create(property)
}

func (s *propertyService) GetProperty(id string) (*model.Property, error) {
	if id == "" {
		return nil, errors.New("property ID is required")
	}

	return s.repo.FindByID(id)
}

func (s *propertyService) GetAllProperties() ([]model.Property, error) {
	return s.repo.FindAll()
}

func (s *propertyService) UpdateProperty(property *model.Property) error {
	if property.ID == "" {
		return errors.New("property ID is required")
	}

	if property.Name == "" {
		return errors.New("property name is required")
	}

	return s.repo.Update(property)
}

func (s *propertyService) DeleteProperty(id string) error {
	if id == "" {
		return errors.New("property ID is required")
	}

	return s.repo.Delete(id)
}