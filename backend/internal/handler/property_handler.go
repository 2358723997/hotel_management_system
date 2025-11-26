package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"hotel-management-system/backend/internal/model"
	"hotel-management-system/backend/internal/service"
)

type PropertyHandler struct {
	service service.PropertyService
}

func NewPropertyHandler(service service.PropertyService) *PropertyHandler {
	return &PropertyHandler{service: service}
}

type CreatePropertyRequest struct {
	Name        string                `json:"name" binding:"required"`
	Address     string                `json:"address"`
	Phone       string                `json:"phone"`
	Description string                `json:"description"`
	Status      model.PropertyStatus `json:"status"`
}

type UpdatePropertyRequest struct {
	Name        string                `json:"name" binding:"required"`
	Address     string                `json:"address"`
	Phone       string                `json:"phone"`
	Description string                `json:"description"`
	Status      model.PropertyStatus `json:"status"`
}

func (h *PropertyHandler) CreateProperty(c *gin.Context) {
	var req CreatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"code":    http.StatusBadRequest,
		})
		return
	}

	property := &model.Property{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Address:     req.Address,
		Phone:       req.Phone,
		Description: req.Description,
		Status:      req.Status,
	}

	if property.Status == "" {
		property.Status = model.PropertyStatusActive
	}

	if err := h.service.CreateProperty(property); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create property: " + err.Error(),
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    property,
		"message": "Property created successfully",
		"code":    http.StatusCreated,
	})
}

func (h *PropertyHandler) GetProperty(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Property ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	property, err := h.service.GetProperty(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Property not found",
			"code":    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    property,
		"message": "Property retrieved successfully",
		"code":    http.StatusOK,
	})
}

func (h *PropertyHandler) GetAllProperties(c *gin.Context) {
	properties, err := h.service.GetAllProperties()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve properties",
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    properties,
		"message": "Properties retrieved successfully",
		"code":    http.StatusOK,
	})
}

func (h *PropertyHandler) UpdateProperty(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Property ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	var req UpdatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"code":    http.StatusBadRequest,
		})
		return
	}

	property := &model.Property{
		ID:          id,
		Name:        req.Name,
		Address:     req.Address,
		Phone:       req.Phone,
		Description: req.Description,
		Status:      req.Status,
	}

	if err := h.service.UpdateProperty(property); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update property: " + err.Error(),
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    property,
		"message": "Property updated successfully",
		"code":    http.StatusOK,
	})
}

func (h *PropertyHandler) DeleteProperty(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Property ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	if err := h.service.DeleteProperty(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to delete property",
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Property deleted successfully",
		"code":    http.StatusOK,
	})
}