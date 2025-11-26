package main

import (
	"log"
	"time"

	"hotel-management-system/backend/internal/handler"
	"hotel-management-system/backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 创建Gin路由
	router := gin.Default()

	// 中间件
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggingMiddleware())

	// 初始化模拟处理器
	mockPropertyHandler := handler.NewMockPropertyHandler()

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "OK",
			"message": "Hotel Management System is running",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// API路由组
	api := router.Group("/api")
	{
		// 房源管理路由
		properties := api.Group("/properties")
		{
			properties.GET("", mockPropertyHandler.GetAllProperties)
			properties.POST("", mockPropertyHandler.CreateProperty)
			properties.GET("/:id", mockPropertyHandler.GetProperty)
			properties.PUT("/:id", mockPropertyHandler.UpdateProperty)
			properties.DELETE("/:id", mockPropertyHandler.DeleteProperty)
		}

		// 房型管理路由 (暂时返回空数据)
		roomTypes := api.Group("/room-types")
		{
			roomTypes.GET("", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"success": true,
					"data":    []interface{}{},
					"message": "Room types retrieved successfully",
					"code":    200,
				})
			})
		}

		// 房间管理路由 (暂时返回空数据)
		rooms := api.Group("/rooms")
		{
			rooms.GET("", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"success": true,
					"data":    []interface{}{},
					"message": "Rooms retrieved successfully",
					"code":    200,
				})
			})
		}
	}

	// 启动服务器
	addr := "localhost:8080"
	log.Printf("Server starting on %s", addr)
	log.Printf("Using mock data - no database required")
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}