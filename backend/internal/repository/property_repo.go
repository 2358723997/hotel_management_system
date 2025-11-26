package repository

import (
	"hotel-management-system/backend/internal/model"
	"gorm.io/gorm"
)

type PropertyRepository interface {
	Create(property *model.Property) error
	FindByID(id string) (*model.Property, error)
	FindAll() ([]model.Property, error)
	Update(property *model.Property) error
	Delete(id string) error
}

type propertyRepository struct {
	db *gorm.DB
}

func NewPropertyRepository(db *gorm.DB) PropertyRepository {
	return &propertyRepository{db: db}
}

func (r *propertyRepository) Create(property *model.Property) error {
	return r.db.Create(property).Error
}

func (r *propertyRepository) FindByID(id string) (*model.Property, error) {
	var property model.Property
	if err := r.db.First(&property, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &property, nil
}

func (r *propertyRepository) FindAll() ([]model.Property, error) {
	var properties []model.Property
	if err := r.db.Order("created_time DESC").Find(&properties).Error; err != nil {
		return nil, err
	}
	return properties, nil
}

func (r *propertyRepository) Update(property *model.Property) error {
	return r.db.Save(property).Error
}

func (r *propertyRepository) Delete(id string) error {
	return r.db.Delete(&model.Property{}, "id = ?", id).Error
}