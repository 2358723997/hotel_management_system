package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"hotel-management-system/backend/internal/model"
)

type MockPropertyHandler struct{}

func NewMockPropertyHandler() *MockPropertyHandler {
	return &MockPropertyHandler{}
}

// 模拟数据
var mockProperties = []model.Property{
	{
		ID:          "1",
		Name:        "示例酒店",
		Address:     "北京市朝阳区示例街道123号",
		Phone:       "13800138000",
		Description: "这是一个示例酒店",
		Status:      model.PropertyStatusActive,
		CreatedTime: time.Now(),
		UpdatedTime: time.Now(),
	},
}


func (h *MockPropertyHandler) CreateProperty(c *gin.Context) {
	var req struct {
		Name        string                `json:"name" binding:"required"`
		Address     string                `json:"address"`
		Phone       string                `json:"phone"`
		Description string                `json:"description"`
		Status      model.PropertyStatus `json:"status"`
	}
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
		CreatedTime: time.Now(),
		UpdatedTime: time.Now(),
	}

	if property.Status == "" {
		property.Status = model.PropertyStatusActive
	}

	// 添加到模拟数据
	mockProperties = append(mockProperties, *property)

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    property,
		"message": "Property created successfully",
		"code":    http.StatusCreated,
	})
}

func (h *MockPropertyHandler) GetProperty(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Property ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	for _, property := range mockProperties {
		if property.ID == id {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    property,
				"message": "Property retrieved successfully",
				"code":    http.StatusOK,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"message": "Property not found",
		"code":    http.StatusNotFound,
	})
}

func (h *MockPropertyHandler) GetAllProperties(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    mockProperties,
		"message": "Properties retrieved successfully",
		"code":    http.StatusOK,
	})
}

func (h *MockPropertyHandler) UpdateProperty(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Property ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	var req struct {
		Name        string                `json:"name" binding:"required"`
		Address     string                `json:"address"`
		Phone       string                `json:"phone"`
		Description string                `json:"description"`
		Status      model.PropertyStatus `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request data",
			"code":    http.StatusBadRequest,
		})
		return
	}

	for i, property := range mockProperties {
		if property.ID == id {
			mockProperties[i].Name = req.Name
			mockProperties[i].Address = req.Address
			mockProperties[i].Phone = req.Phone
			mockProperties[i].Description = req.Description
			mockProperties[i].Status = req.Status
			mockProperties[i].UpdatedTime = time.Now()

			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    mockProperties[i],
				"message": "Property updated successfully",
				"code":    http.StatusOK,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"message": "Property not found",
		"code":    http.StatusNotFound,
	})
}

func (h *MockPropertyHandler) DeleteProperty(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Property ID is required",
			"code":    http.StatusBadRequest,
		})
		return
	}

	for i, property := range mockProperties {
		if property.ID == id {
			// 删除元素
			mockProperties = append(mockProperties[:i], mockProperties[i+1:]...)
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"message": "Property deleted successfully",
				"code":    http.StatusOK,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"message": "Property not found",
		"code":    http.StatusNotFound,
	})
}