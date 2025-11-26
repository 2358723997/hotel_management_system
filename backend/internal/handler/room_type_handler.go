package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"hotel-management-system/backend/internal/model"
	"hotel-management-system/backend/internal/service"
)

type RoomTypeHandler struct {
	service service.RoomTypeService
}

func NewRoomTypeHandler(service service.RoomTypeService) *RoomTypeHandler {
	return &RoomTypeHandler{service: service}
}

type CreateRoomTypeRequest struct {
	PropertyID  string         `json:"property_id" binding:"required"`
	Name        string         `json:"name" binding:"required"`
	Description string         `json:"description"`
	BedType     string         `json:"bed_type"`
	BedCount    int            `json:"bed_count"`
	MaxGuests   int            `json:"max_guests"`
	Area        float64        `json:"area"`
	BasePrice   float64        `json:"base_price" binding:"required"`
	Amenities   datatypes.JSON `json:"amenities"`
}

type UpdateRoomTypeRequest struct {
	Name        string         `json:"name" binding:"required"`
	Description string         `json:"description"`
	BedType     string         `json:"bed_type"`
	BedCount    int            `json:"bed_count"`
	MaxGuests   int            `json:"max_guests"`
	Area        float64        `json:"area"`
	BasePrice   float64        `json:"base_price" binding:"required"`
	Amenities   datatypes.JSON `json:"amenities"`
}

func (h *RoomTypeHandler) CreateRoomType(c *gin.Context) {
	var req CreateRoomTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"code":    http.StatusBadRequest,
		})
		return
	}

	roomType := &model.RoomType{
		ID:          uuid.New().String(),
		PropertyID:  req.PropertyID,
		Name:        req.Name,
		Description: req.Description,
		BedType:     req.BedType,
		BedCount:    req.BedCount,
		MaxGuests:   req.MaxGuests,
		Area:        req.Area,
		BasePrice:   req.BasePrice,
		Amenities:   req.Amenities,
	}

	if roomType.BedCount == 0 {
		roomType.BedCount = 1
	}

	if roomType.MaxGuests == 0 {
		roomType.MaxGuests = 2
	}

	if err := h.service.CreateRoomType(roomType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create room type: " + err.Error(),
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    roomType,
		"message": "Room type created successfully",
		"code":    http.StatusCreated,
	})
}

func (h *RoomTypeHandler) GetRoomType(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Room type ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	roomType, err := h.service.GetRoomType(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Room type not found",
			"code":    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    roomType,
		"message": "Room type retrieved successfully",
		"code":    http.StatusOK,
	})
}

func (h *RoomTypeHandler) GetRoomTypesByProperty(c *gin.Context) {
	propertyID := c.Param("property_id")
	if propertyID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Property ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	roomTypes, err := h.service.GetRoomTypesByProperty(propertyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve room types",
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    roomTypes,
		"message": "Room types retrieved successfully",
		"code":    http.StatusOK,
	})
}

func (h *RoomTypeHandler) UpdateRoomType(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Room type ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	var req UpdateRoomTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"code":    http.StatusBadRequest,
		})
		return
	}

	roomType := &model.RoomType{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		BedType:     req.BedType,
		BedCount:    req.BedCount,
		MaxGuests:   req.MaxGuests,
		Area:        req.Area,
		BasePrice:   req.BasePrice,
		Amenities:   req.Amenities,
	}

	if err := h.service.UpdateRoomType(roomType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update room type: " + err.Error(),
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    roomType,
		"message": "Room type updated successfully",
		"code":    http.StatusOK,
	})
}

func (h *RoomTypeHandler) DeleteRoomType(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Room type ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	if err := h.service.DeleteRoomType(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to delete room type",
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Room type deleted successfully",
		"code":    http.StatusOK,
	})
}