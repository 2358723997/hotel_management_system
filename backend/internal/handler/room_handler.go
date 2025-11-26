package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"hotel-management-system/backend/internal/model"
	"hotel-management-system/backend/internal/service"
)

type RoomHandler struct {
	service service.RoomService
}

func NewRoomHandler(service service.RoomService) *RoomHandler {
	return &RoomHandler{service: service}
}

type CreateRoomRequest struct {
	PropertyID string             `json:"property_id" binding:"required"`
	RoomTypeID string             `json:"room_type_id" binding:"required"`
	RoomNumber string             `json:"room_number" binding:"required"`
	Floor      string             `json:"floor"`
	Status     model.RoomStatus `json:"status"`
	Images     datatypes.JSON     `json:"images"`
}

type UpdateRoomRequest struct {
	RoomNumber string             `json:"room_number" binding:"required"`
	Floor      string             `json:"floor"`
	Status     model.RoomStatus `json:"status"`
	Images     datatypes.JSON     `json:"images"`
}

type UpdateRoomStatusRequest struct {
	Status model.RoomStatus `json:"status" binding:"required"`
}

func (h *RoomHandler) CreateRoom(c *gin.Context) {
	var req CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"code":    http.StatusBadRequest,
		})
		return
	}

	room := &model.Room{
		ID:         uuid.New().String(),
		PropertyID: req.PropertyID,
		RoomTypeID: req.RoomTypeID,
		RoomNumber: req.RoomNumber,
		Floor:      req.Floor,
		Status:     req.Status,
		Images:     req.Images,
	}

	if room.Status == "" {
		room.Status = model.RoomStatusAvailable
	}

	if err := h.service.CreateRoom(room); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create room: " + err.Error(),
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    room,
		"message": "Room created successfully",
		"code":    http.StatusCreated,
	})
}

func (h *RoomHandler) GetRoom(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Room ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	room, err := h.service.GetRoom(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Room not found",
			"code":    http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    room,
		"message": "Room retrieved successfully",
		"code":    http.StatusOK,
	})
}

func (h *RoomHandler) GetRoomsByProperty(c *gin.Context) {
	propertyID := c.Param("property_id")
	if propertyID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Property ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	rooms, err := h.service.GetRoomsByProperty(propertyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve rooms",
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rooms,
		"message": "Rooms retrieved successfully",
		"code":    http.StatusOK,
	})
}

func (h *RoomHandler) GetRoomsByRoomType(c *gin.Context) {
	roomTypeID := c.Param("room_type_id")
	if roomTypeID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Room type ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	rooms, err := h.service.GetRoomsByRoomType(roomTypeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve rooms",
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rooms,
		"message": "Rooms retrieved successfully",
		"code":    http.StatusOK,
	})
}

func (h *RoomHandler) UpdateRoom(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Room ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	var req UpdateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"code":    http.StatusBadRequest,
		})
		return
	}

	room := &model.Room{
		ID:         id,
		RoomNumber: req.RoomNumber,
		Floor:      req.Floor,
		Status:     req.Status,
		Images:     req.Images,
	}

	if err := h.service.UpdateRoom(room); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update room: " + err.Error(),
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    room,
		"message": "Room updated successfully",
		"code":    http.StatusOK,
	})
}

func (h *RoomHandler) UpdateRoomStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Room ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	var req UpdateRoomStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"code":    http.StatusBadRequest,
		})
		return
	}

	if err := h.service.UpdateRoomStatus(id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update room status: " + err.Error(),
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Room status updated successfully",
		"code":    http.StatusOK,
	})
}

func (h *RoomHandler) DeleteRoom(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Room ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	if err := h.service.DeleteRoom(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to delete room",
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Room deleted successfully",
		"code":    http.StatusOK,
	})
}