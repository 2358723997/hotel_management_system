package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"hotel-management/backend/internal/model"
	"hotel-management/backend/internal/repository"
	"hotel-management/backend/internal/service"
)

func setupTestDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 自动迁移表结构
	err = db.AutoMigrate(&model.Property{})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func TestPropertyHandler_CreateProperty(t *testing.T) {
	// 设置测试数据库
	db, err := setupTestDB()
	assert.NoError(t, err)

	// 初始化依赖
	repo := repository.NewPropertyRepository(db)
	service := service.NewPropertyService(repo)
	handler := NewPropertyHandler(service)

	// 创建测试数据
	testProperty := model.Property{
		Name:    "测试酒店",
		Address: "测试地址",
		Phone:   "13800138000",
		Status:  model.PropertyStatusActive,
	}

	// 转换为JSON
	jsonData, err := json.Marshal(testProperty)
	assert.NoError(t, err)

	// 创建HTTP请求
	req, err := http.NewRequest("POST", "/properties", bytes.NewBuffer(jsonData))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 创建Gin上下文
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// 调用处理器
	handler.CreateProperty(c)

	// 验证响应
	assert.Equal(t, http.StatusCreated, w.Code)

	// 解析响应
	var response ApiResponse[model.Property]
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)
	assert.Equal(t, "测试酒店", response.Data.Name)
}

func TestPropertyHandler_GetAllProperties(t *testing.T) {
	// 设置测试数据库
	db, err := setupTestDB()
	assert.NoError(t, err)

	// 初始化依赖
	repo := repository.NewPropertyRepository(db)
	service := service.NewPropertyService(repo)
	handler := NewPropertyHandler(service)

	// 创建测试数据
	testProperties := []model.Property{
		{
			Name:    "酒店A",
			Address: "地址A",
			Phone:   "13800138001",
			Status:  model.PropertyStatusActive,
		},
		{
			Name:    "酒店B",
			Address: "地址B",
			Phone:   "13800138002",
			Status:  model.PropertyStatusActive,
		},
	}

	// 插入测试数据
	for _, prop := range testProperties {
		err := repo.Create(&prop)
		assert.NoError(t, err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("GET", "/properties", nil)
	assert.NoError(t, err)

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 创建Gin上下文
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// 调用处理器
	handler.GetAllProperties(c)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应
	var response ApiResponse[[]model.Property]
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)
	assert.Len(t, response.Data, 2)
}